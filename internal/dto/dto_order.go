package dto

import "github.com/google/uuid"

// DTOs live here — keeps your API contract decoupled from your domain model.
// Same pattern as C# ViewModels or request/response DTOs.

type OrderItemRequest struct {
	MenuItemID uuid.UUID `json:"menu_item_id"`
	Quantity   int       `json:"quantity"`
}

type CreateOrderRequest struct {
	Items []OrderItemRequest `json:"items"`
}

type OrderResponse struct {
	ID     uuid.UUID           `json:"id"`
	Status string              `json:"status"`
	Total  float64             `json:"total"`
	Items  []OrderItemResponse `json:"items"`
}

type OrderItemResponse struct {
	MenuItemID uuid.UUID `json:"menu_item_id"`
	Quantity   int       `json:"quantity"`
	UnitPrice  float64   `json:"unit_price"`
	Subtotal   float64   `json:"subtotal"`
}
