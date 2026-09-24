package routes

import (
	"bookmanagement/src/controllers"
	"bookmanagement/src/middleware"

	"github.com/gofiber/fiber/v3"
)


func EfficacyRoute(app *fiber.App){
	auth := app.Group("/efficacy")	
	auth.Post("/create", middleware.AuthMiddleware, controllers.EfficacyStore)

}