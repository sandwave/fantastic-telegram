package model

import "github.com/google/uuid"

type Order struct {
	ID     uuid.UUID   `json:"id"`
	Status string      `json:"status"`
	Total  float64     `json:"total"`
	Items  []OrderItem `json:"items,omitempty"` // omitempty = don't serialize if nil/empty (like [JsonIgnore] conditionally in C#)
}

type OrderItem struct {
	ID         uuid.UUID `json:"id"`
	OrderID    uuid.UUID `json:"order_id"`
	MenuItemID uuid.UUID `json:"menu_item_id"`
	Quantity   int       `json:"quantity"`
	UnitPrice  float64   `json:"unit_price"`
	Subtotal   float64   `json:"subtotal"`
}
