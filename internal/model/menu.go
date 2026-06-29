package model

import "github.com/google/uuid"

// In Go, structs are like C# POCOs/DTOs — no classes, just data + methods attached separately.
// Exported fields (capital letter) = public. Unexported (lowercase) = private to the package.

type MenuItem struct {
	ID          uuid.UUID `json:"id"`
	Category    string    `json:"category"`
	Name        string    `json:"name"` // was missing in your original
	Description string    `json:"description"`
	Price       float64   `json:"price"`
	Qty         int       `json:"qty"`
	Available   bool      `json:"available"`
}

type UpdateMenuRequest struct {
	Qty       int  `json:"qty"`
	Available bool `json:"available"`
}
