package controllers

import (
	"bookmanagement/src/database"
	"bookmanagement/src/model"
	"errors"
	"fmt"

	"github.com/gofiber/fiber/v3"
	"gorm.io/gorm"
)

func EfficacyStore(c fiber.Ctx) error {
	type Request struct {
		Type        model.TypeEnum `json:"type" validate:"required"`
		Caption     string         `json:"caption"`
		IsPublished bool           `json:"is_published"`
	}

	var request Request

	if err := c.Bind().Form(&request); err != nil {
		return err
	}

	file, err := c.FormFile("path")
	if err != nil {
		return err
	}

	fmt.Printf("%T\n", c.Locals("userId"))
	fmt.Printf("%v\n", c.Locals("userId"))

	efficacy := model.Efficacy{
		UserID:      c.Locals("userId").(uint),
		Path:        file.Filename,
		Caption:     request.Caption,
		Type:        request.Type,
		IsPublished: request.IsPublished,
	}

	result := database.DB.Create(&efficacy)

	if result.Error != nil {
		return result.Error
	}

	return c.Status(fiber.StatusCreated).JSON(fiber.Map{
		"succec":  "true",
		"message": "اثر سنجی شما با موفقیت ساخته شد",
	})
}

func EfficacyUpdate(c fiber.Ctx) error {

	id := c.Params("efficacy")

	type Request struct {
		Type        model.TypeEnum `json:"type" validate:"required"`
		Path        string         `json:"path"`
		Caption     string         `json:"caption"`
		IsPublished bool           `json:"is_published"`
	}

	var request Request

	if err := c.Bind().Form(&request); err != nil {
		return err
	}

	var efficacy model.Efficacy

	result := database.DB.First(&efficacy, id)
	if result.Error != nil {
		if errors.Is(result.Error, gorm.ErrRecordNotFound) {
			return c.Status(fiber.StatusNotFound).JSON(fiber.Map{
				"success": false,
				"message": "اثر سنجی پیدا نشد",
			})
		}

		return result.Error
	}

	if c.Locals("userId") != efficacy.UserID {
		return c.Status(fiber.StatusForbidden).JSON(fiber.Map{
			"success": false,
			"message": "این اثر سنجی به شما تعلق ندارد",
		})
	}

	result = database.DB.Model(&efficacy).Updates(model.Efficacy{
		Path:        request.Path,
		Caption:     request.Caption,
		Type:        request.Type,
		IsPublished: request.IsPublished,
	})

	if result.Error != nil {
		return result.Error
	}

	return c.Status(fiber.StatusOK).JSON(fiber.Map{
		"succec":  "true",
		"message": "اثر سنجی شما با موفقیت به روز شد",
	})
}

func EfficacyIndex(c fiber.Ctx) error {
	var efficacies []model.Efficacy
	database.DB.Find(&efficacies)

	return c.Status(fiber.StatusOK).JSON(fiber.Map{
		"success":    true,
		"efficacies": efficacies,
	})

}

func EfficacyShow(c fiber.Ctx) error {
	id := c.Params("efficacy")

	var efficacy model.Efficacy

	result := database.DB.First(&efficacy, id)

	if errors.Is(result.Error, gorm.ErrRecordNotFound) {
		return c.Status(fiber.StatusNotFound).JSON(fiber.Map{
			"success": false,
			"message": "اثر سنجی مورد نظر یافت نشد",
		})
	}
	return c.Status(fiber.StatusOK).JSON(fiber.Map{
		"success":  "true",
		"efficacy": efficacy,
	})
}

func EfficacyDelete(c fiber.Ctx) error {
	id := c.Params("efficacy")

	var efficacy model.Efficacy

	result := database.DB.First(&efficacy, id)
	if result.Error != nil {
		if errors.Is(result.Error, gorm.ErrRecordNotFound) {
			return c.Status(fiber.StatusNotFound).JSON(fiber.Map{
				"success": false,
				"message": "اثر سنجی پیدا نشد",
			})
		}

		return result.Error
	}

	if c.Locals("userId") != efficacy.UserID {
		return c.Status(fiber.StatusForbidden).JSON(fiber.Map{
			"success": false,
			"message": "این اثر سنجی به شما تعلق ندارد",
		})
	}

	database.DB.Delete(efficacy, id)

	return c.Status(fiber.StatusOK).JSON(fiber.Map{
		"success": true,
		"message": "اثرسنجی شما باموفقیت حذف گردید",
	})
}
