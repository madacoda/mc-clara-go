package controllers

import (
	"clara/app/models"
	"fmt"

	"github.com/google/uuid"
	"github.com/goravel/framework/contracts/database/orm"
	"github.com/goravel/framework/contracts/http"
	"github.com/goravel/framework/facades"
)

type CourseCategoryController struct {
}

func NewCourseCategoryController() *CourseCategoryController {
	return &CourseCategoryController{}
}

func (r *CourseCategoryController) Index(ctx http.Context) http.Response {
	var categories []models.CourseCategory
	err := facades.Orm().Query().With("Contents").Get(&categories)
	if err != nil {
		return ctx.Response().Json(http.StatusInternalServerError, http.Json{
			"message": "Failed to fetch categories",
		})
	}

	return ctx.Response().Success().Json(http.Json{
		"data": categories,
	})
}

func (r *CourseCategoryController) Store(ctx http.Context) http.Response {
	validator, err := ctx.Request().Validate(map[string]string{
		"name":         "required",
		"description":  "string",
		"order_weight": "integer",
	})

	if err != nil {
		return ctx.Response().Json(http.StatusBadRequest, http.Json{
			"message": err.Error(),
		})
	}
	if validator.Fails() {
		fmt.Printf("DEBUG: Validation Errors: %v\n", validator.Errors().All())
		return ctx.Response().Json(http.StatusBadRequest, http.Json{
			"message": "Validation failed",
			"errors":  validator.Errors().All(),
		})
	}

	name := ctx.Request().Input("name")
	description := ctx.Request().Input("description")
	orderWeight := ctx.Request().InputInt("order_weight", 1)

	var category models.CourseCategory
	err = facades.Orm().Transaction(func(tx orm.Query) error {
		category = models.CourseCategory{
			Uuid:        uuid.New().String(),
			OrderWeight: orderWeight,
		}

		if err := tx.Create(&category); err != nil {
			return err
		}

		contents := []models.CourseCategoryContent{
			{CourseCategoryId: category.ID, Key: "name", Value: name},
		}
		if description != "" {
			contents = append(contents, models.CourseCategoryContent{CourseCategoryId: category.ID, Key: "description", Value: description})
		}

		for _, content := range contents {
			if err := tx.Create(&content); err != nil {
				return err
			}
		}

		return nil
	})

	if err != nil {
		return ctx.Response().Json(http.StatusInternalServerError, http.Json{
			"message": "Failed to create category",
		})
	}

	// Reload with contents
	facades.Orm().Query().With("Contents").Find(&category, category.ID)

	return ctx.Response().Success().Json(http.Json{
		"message": "Category created successfully",
		"data":    category,
	})
}

func (r *CourseCategoryController) Show(ctx http.Context) http.Response {
	id := ctx.Request().Route("id")
	var category models.CourseCategory
	err := facades.Orm().Query().With("Contents").Where("id", id).OrWhere("uuid", id).First(&category)

	if err != nil || category.ID == 0 {
		return ctx.Response().Json(http.StatusNotFound, http.Json{
			"message": "Category not found",
		})
	}

	return ctx.Response().Success().Json(http.Json{
		"data": category,
	})
}

func (r *CourseCategoryController) Update(ctx http.Context) http.Response {
	id := ctx.Request().Route("id")
	var category models.CourseCategory
	err := facades.Orm().Query().Where("id", id).OrWhere("uuid", id).First(&category)

	if err != nil || category.ID == 0 {
		return ctx.Response().Json(http.StatusNotFound, http.Json{
			"message": "Category not found",
		})
	}

	validator, err := ctx.Request().Validate(map[string]string{
		"name":         "string",
		"description":  "string",
		"order_weight": "integer",
	})

	if err != nil {
		return ctx.Response().Json(http.StatusBadRequest, http.Json{
			"message": err.Error(),
		})
	}
	if validator.Fails() {
		return ctx.Response().Json(http.StatusBadRequest, http.Json{
			"message": "Validation failed",
			"errors":  validator.Errors().All(),
		})
	}

	err = facades.Orm().Transaction(func(tx orm.Query) error {
		if ctx.Request().Input("order_weight") != "" {
			category.OrderWeight = ctx.Request().InputInt("order_weight")
			if err := tx.Save(&category); err != nil {
				return err
			}
		}

		if ctx.Request().Input("name") != "" {
			name := ctx.Request().Input("name")
			var content models.CourseCategoryContent
			tx.Where("course_category_id", category.ID).Where("key", "name").First(&content)
			if content.ID > 0 {
				content.Value = name
				tx.Save(&content)
			} else {
				tx.Create(&models.CourseCategoryContent{CourseCategoryId: category.ID, Key: "name", Value: name})
			}
		}

		if ctx.Request().Input("description") != "" {
			description := ctx.Request().Input("description")
			var content models.CourseCategoryContent
			tx.Where("course_category_id", category.ID).Where("key", "description").First(&content)
			if content.ID > 0 {
				content.Value = description
				tx.Save(&content)
			} else {
				tx.Create(&models.CourseCategoryContent{CourseCategoryId: category.ID, Key: "description", Value: description})
			}
		}

		return nil
	})

	if err != nil {
		return ctx.Response().Json(http.StatusInternalServerError, http.Json{
			"message": "Failed to update category",
		})
	}

	// Reload with contents
	facades.Orm().Query().With("Contents").Find(&category, category.ID)

	return ctx.Response().Success().Json(http.Json{
		"message": "Category updated successfully",
		"data":    category,
	})
}

func (r *CourseCategoryController) Destroy(ctx http.Context) http.Response {
	id := ctx.Request().Route("id")
	var category models.CourseCategory
	err := facades.Orm().Query().Where("id", id).OrWhere("uuid", id).First(&category)

	if err != nil || category.ID == 0 {
		return ctx.Response().Json(http.StatusNotFound, http.Json{
			"message": "Category not found",
		})
	}

	if _, err := facades.Orm().Query().Delete(&category); err != nil {
		return ctx.Response().Json(http.StatusInternalServerError, http.Json{
			"message": "Failed to delete category",
		})
	}

	return ctx.Response().Success().Json(http.Json{
		"message": "Category deleted successfully",
	})
}
