package main

import "github.com/gofiber/fiber/v2"

type Product struct {
	ID    int     `json:"id"`
	Name  string  `json:"name"`
	Price float64 `json:"price"`
}

var products []Product

func main() {
	app := fiber.New()

	app.Post("/products", func(c *fiber.Ctx) error {
		var product Product
		if err := c.BodyParser(&product); err != nil {
			return c.Status(400).SendString(err.Error())
		}
		products = append(products, product)
		return c.Status(201).JSON(product)
	})

	app.Get("/products", func(c *fiber.Ctx) error {
		return c.JSON(products)
	})

	app.Listen(":8082")
}
