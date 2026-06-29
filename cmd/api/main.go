package main

import (
	"log"
	"net/http"

	"my-go-app/internal/api"
	"my-go-app/internal/db"
	rabbitmq "my-go-app/internal/rabbitMQ"
	"my-go-app/internal/repository"
	"my-go-app/internal/service"
)

// main() is Go's entry point — like Program.cs in C#.
// There's no DI container here by default; we wire dependencies manually.
// This is called "Poor Man's DI" and is idiomatic in Go for small/medium services.
// For larger projects you can use google/wire or uber/fx for DI.

func main() {
	const (
		dbConn    = "postgres://postgres:pwd@localhost:5432/postgres?sslmode=disable"
		rabbitURL = "amqp://guest:guest@localhost:5672/"
		queue     = "orders"
	)

	// --- Infrastructure ---
	database := db.NewPostgres(dbConn)
	defer database.Close()

	publisher, err := rabbitmq.NewPublisher(rabbitURL, queue)
	if err != nil {
		log.Fatalf("failed to connect to RabbitMQ: %v", err)
	}
	defer publisher.Close()

	consumer, err := rabbitmq.NewConsumer(rabbitURL, queue)
	if err != nil {
		log.Fatalf("failed to create consumer: %v", err)
	}
	defer consumer.Close()

	// --- Repositories ---
	menuRepo := repository.NewMenuRepo(database)
	orderRepo := repository.NewOrderRepo(database)
	outboxRepo := repository.NewOutboxRepo(database)

	// --- Services ---
	menuSvc := service.NewMenuService(menuRepo)
	orderSvc := service.NewOrderService(orderRepo, menuRepo, outboxRepo, publisher)

	// --- Handlers ---
	menuHandler := api.NewMenuHandler(menuSvc)
	orderHandler := api.NewOrderHandler(orderSvc)

	// --- Router ---
	router := api.NewRouter(menuHandler, orderHandler)

	// Start the consumer in a goroutine so it runs concurrently with the HTTP server.
	// Think of it as fire-and-forget Task.Run in C#, but backed by a real OS thread scheduler.
	go func() {
		if err := consumer.Start(); err != nil {
			log.Printf("[Consumer] error: %v", err)
		}
	}()

	// --- HTTP Server ---
	log.Println("Server running on :8080")
	if err := http.ListenAndServe(":8080", router); err != nil {
		log.Fatal(err)
	}
}
