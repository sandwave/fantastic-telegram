package api

import (
	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
)

// NewRouter wires all routes.
// Chi is similar to ASP.NET Core minimal APIs — you register routes with method + path + handler.
func NewRouter(menu *MenuHandler, order *OrderHandler) *chi.Mux {
	r := chi.NewRouter()

	// Middleware — like ASP.NET Core app.Use(...) pipeline
	r.Use(middleware.Logger)    // logs every request
	r.Use(middleware.Recoverer) // catches panics, returns 500 (like UseExceptionHandler)

	r.Get("/menu", menu.GetAll)
	r.Get("/menu/item/{id}", menu.GetByID)
	r.Patch("/menu/item/{id}", menu.Update)

	r.Post("/orders", order.Create)
	r.Get("/orders/{id}", order.GetByID)

	return r
}
