package routes

import (
	"bookmanagement/src/controllers"

	"github.com/gofiber/fiber/v3"
)




func AuthRoute(app *fiber.App) {
	auth := app.Group("/auth")	
	auth.Post("/sendcode", controllers.SendOtp)
	auth.Post("/verify", controllers.VerifyOtp)
}
