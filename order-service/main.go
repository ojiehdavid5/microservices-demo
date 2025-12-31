package main

import (
	// "encoding/json"
	"net/http"

	"github.com/gofiber/fiber/v2"
)

type Order struct {
	UserID    int `json:"userId"`
	ProductID int `json:"productId"`
}

var orders []Order

func main() {
	app := fiber.New()

	app.Post("/orders", func(c *fiber.Ctx) error {
		var order Order
		if err := c.BodyParser(&order); err != nil {
			return c.Status(400).SendString(err.Error())
		}

		// Call User Service
		_, err := http.Get("http://localhost:8081/users")
		if err != nil {
			return c.Status(500).SendString("User service unavailable")
		}

		// Call Product Service
		_, err = http.Get("http://localhost:8082/products")
		if err != nil {
			return c.Status(500).SendString("Product service unavailable")
		}

		orders = append(orders, order)
		return c.Status(201).JSON(order)
	})

	app.Get("/orders", func(c *fiber.Ctx) error {
		return c.JSON(orders)
	})

	app.Listen(":8083")
}
