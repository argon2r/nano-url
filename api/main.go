package main

import (
	"fmt"
	"log"
	"os"

	"github.com/argon2r/nano-url/routes"
	"github.com/gofiber/fiber/v2"
	"github.com/gofiber/fiber/v2/middleware/logger"
	"github.com/joho/godotenv"
)

func setupRoutes(app *fiber.App) {
	app.Get("/:url", routes.ResolveURL)    //// ResolveURL function will be in resolve.go file in routes package
	app.Post("/api/v1", routes.ShortenURL) // ShortenURL function will be in shorten.go file in routes package
}

func main() {

	err := godotenv.Load()
	if err != nil {
		fmt.Println(err)
	}

	app := fiber.New() // it creates a new fiber web server instance
	// app is now the web application object

	app.Use(logger.New())
	// it adds the logging middleware to the app

	setupRoutes(app)

	log.Fatal(app.Listen(os.Getenv("APP_PORT")))
	// it starts the server and makes it listen on the port specified on our environment variable
}
