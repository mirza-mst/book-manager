package controllers

import (
	"bookmanagement/src/database"
	"bookmanagement/src/model"
	"bookmanagement/src/services"
	"fmt"
	"time"

	"github.com/gofiber/fiber/v3"
)

func SendOtp(c fiber.Ctx) error {

	type Request struct {
		Phone string `json:"phone"`
	}

	var request Request

	if err := c.Bind().All(&request); err != nil {
		return err
	}

	code := services.SendOtp(request.Phone)

	otp := model.Otp{
		Phone:     request.Phone,
		Code:      &code,
		ExpiresAt: time.Now().Add(2 * time.Minute),
		Used: false,
	}


	fmt.Println(otp.ExpiresAt)
	fmt.Println(otp)

	database.DB = database.DB.Debug()


	result := database.DB.Create(&otp)

	if result.Error != nil {
		return result.Error

	}
	return c.Status(fiber.StatusAccepted).JSON(fiber.Map{"message": "otp sent"})

}

func VerifyOtp(c fiber.Ctx) error {

	type Request struct {
		Code string `json:"code"`
	}

	var request Request

	if err := c.Bind().All(&request); err != nil {
		return err
	}

	var otp model.Otp

	result := database.DB.
	Where("code = ?" ,  request.Code).
	Where("used = ?", 0).
	Where("expires_at > ?" , time.Now()).
	First(&otp)

	if result.Error != nil {
		return result.Error
	}

	database.DB.Model(&otp).Updates(model.Otp{
		Used: true,
	})

	user := model.User{
		Phone: &otp.Phone ,
	}

	result = database.DB.Create(&user)

	return c.Status(fiber.StatusCreated).JSON(fiber.Map{"message": "welcome dear user"})
}