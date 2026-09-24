package src

import (
	"bookmanagement/src/database"
	"bookmanagement/src/routes"
	"log"

	"github.com/gofiber/fiber/v3"
	"github.com/joho/godotenv"
)


func SetupApp() *fiber.App {
    log.Println("SETUP START")

    godotenv.Load()
    log.Println("ENV DONE")

    app := fiber.New()
    log.Println("FIBER DONE")

    routes.AuthRoute(app)
    routes.EfficacyRoute(app)
    log.Println("ROUTES DONE")

    database.Connect()
    log.Println("DATABASE DONE")

    database.Migrate()
    log.Println("MIGRATION DONE")


    return app
}