package service

import (
	"context"
	"encoding/json"
	"fmt"
	"my-go-app/internal/dto"
	"my-go-app/internal/model"
	rabbitmq "my-go-app/internal/rabbitMQ"
	"my-go-app/internal/repository"

	"github.com/google/uuid"
)

type OrderService struct {
	orderRepo  *repository.OrderRepository
	menuRepo   *repository.MenuRepository
	outboxRepo *repository.OutboxRepository
	publisher  *rabbitmq.Publisher
}

func NewOrderService(
	o *repository.OrderRepository,
	m *repository.MenuRepository,
	ob *repository.OutboxRepository,
	p *rabbitmq.Publisher,
) *OrderService {
	return &OrderService{o, m, ob, p}
}

func (s *OrderService) PlaceOrder(ctx context.Context, req dto.CreateOrderRequest) (*model.Order, error) {
	// --- Build line items from menu lookups ---
	var items []model.OrderItem
	var total float64

	for _, r := range req.Items {
		menuItem, err := s.menuRepo.GetByID(ctx, r.MenuItemID)
		if err != nil || menuItem == nil {
			return nil, fmt.Errorf("menu item %s not found", r.MenuItemID)
		}
		if !menuItem.Available || menuItem.Qty < r.Quantity {
			return nil, fmt.Errorf("menu item %s is unavailable or insufficient stock", menuItem.Name)
		}

		subtotal := menuItem.Price * float64(r.Quantity)
		total += subtotal

		items = append(items, model.OrderItem{
			ID:         uuid.New(),
			MenuItemID: menuItem.ID,
			Quantity:   r.Quantity,
			UnitPrice:  menuItem.Price,
			Subtotal:   subtotal,
		})
	}

	order := &model.Order{
		ID:     uuid.New(),
		Status: "PENDING",
		Total:  total,
		Items:  items,
	}

	// --- Open a DB transaction ---
	// In C# this is like: using var tx = await dbContext.Database.BeginTransactionAsync()
	db := s.orderRepo.DB()
	tx, err := db.BeginTx(ctx, nil)
	if err != nil {
		return nil, err
	}

	// defer rollback — if we return early with an error, this cleans up.
	// If we commit first, calling Rollback after a commit is a no-op in pq.
	defer tx.Rollback()

	// Insert order header
	if err := s.orderRepo.Create(ctx, tx, order); err != nil {
		return nil, err
	}

	// Insert order details + decrement stock
	for i := range order.Items {
		order.Items[i].OrderID = order.ID

		if err := s.orderRepo.CreateDetail(ctx, tx, &order.Items[i]); err != nil {
			return nil, err
		}

		newQty := 0
		for _, r := range req.Items {
			if r.MenuItemID == order.Items[i].MenuItemID {
				// fetch current qty and subtract
				menuItem, _ := s.menuRepo.GetByID(ctx, r.MenuItemID)
				newQty = menuItem.Qty - r.Quantity
				break
			}
		}
		if err := s.menuRepo.UpdateQtyAndAvailability(ctx, tx, order.Items[i].MenuItemID, newQty); err != nil {
			return nil, err
		}
	}

	// Write to outbox inside the same transaction — atomic with the order insert
	payload, _ := json.Marshal(map[string]any{
		"orderId": order.ID,
		"total":   order.Total,
		"items":   order.Items,
	})
	if err := s.outboxRepo.AddEvent(ctx, tx, order.ID, "OrderCreated", payload); err != nil {
		return nil, err
	}

	// Commit — like await dbContext.SaveChangesAsync() + tx.CommitAsync()
	if err := tx.Commit(); err != nil {
		return nil, err
	}

	// Publish to RabbitMQ after commit — if this fails, the outbox worker will retry
	_ = s.publisher.Publish("OrderCreated", payload)

	return order, nil
}

func (s *OrderService) GetByID(ctx context.Context, id uuid.UUID) (*model.Order, error) {
	return s.orderRepo.GetByID(ctx, id)
}
