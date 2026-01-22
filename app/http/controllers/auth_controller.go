package controllers

import (
	"fmt"

	"github.com/goravel/framework/contracts/http"
	"github.com/goravel/framework/facades"
	"github.com/goravel/framework/validation"

	"clara/app/models"
)

type AuthController struct {
}

func NewAuthController() *AuthController {
	return &AuthController{}
}

func (r *AuthController) Register(ctx http.Context) http.Response {
	// var input := ctx.Request().All()

	validator, err := ctx.Request().Validate(
		map[string]string{
			"name":                  "required|string|max_len:255",
			"email":                 "required|email|max_len:255",
			"password":              "required|string|min_len:6|max_len:32|strong_password",
			"password_confirmation": "required|string|eq_field:password",
		},
		validation.Messages(map[string]string{
			"email.required": "We need to know your email address!",
			"password.regex": "Password must contain at least one uppercase letter, one lowercase letter, and one number",
		}),
	)

	if err != nil {
		return ctx.Response().Json(http.StatusBadRequest, http.Json{
			"message": err.Error(),
		})
	}
	if validator.Fails() {
		return ctx.Response().Json(http.StatusBadRequest, http.Json{
			"message": validator.Errors().All(),
		})
	}

	var userDB models.User
	if err := facades.Orm().Query().Where("email", ctx.Request().Input("email")).First(&userDB); err == nil && userDB.ID > 0 {
		return ctx.Response().Json(http.StatusBadRequest, http.Json{
			"message": map[string]string{"email": "Email already exists"},
		})
	}

	hash, err := facades.Hash().Make(ctx.Request().Input("password"))
	if err != nil {
		fmt.Println("DEBUG ERROR: Failed to hash password:", err)
		return ctx.Response().Json(http.StatusInternalServerError, http.Json{
			"message": "Failed to hash password",
		})
	}

	user := models.User{
		Name:     ctx.Request().Input("name"),
		Email:    ctx.Request().Input("email"),
		Password: hash,
	}

	if err := facades.Orm().Query().Create(&user); err != nil {
		return ctx.Response().Json(http.StatusInternalServerError, http.Json{
			"message": "Failed to create user",
		})
	}

	token, err := facades.Auth(ctx).Login(&user)
	if err != nil {
		return ctx.Response().Json(http.StatusInternalServerError, http.Json{
			"message": "Failed to login",
		})
	}

	return ctx.Response().Success().Json(struct {
		Message string `json:"message"`
		Data    struct {
			models.User
			AccessToken string `json:"access_token"`
		} `json:"data"`
	}{
		Message: "User registered successfully",
		Data: struct {
			models.User
			AccessToken string `json:"access_token"`
		}{
			User:        user,
			AccessToken: token,
		},
	})
}

func (r *AuthController) Login(ctx http.Context) http.Response {
	validator, err := ctx.Request().Validate(
		map[string]string{
			"email":    "required|email|max_len:255",
			"password": "required|string|min_len:6|max_len:32|strong_password",
		},
		validation.Messages(map[string]string{
			"email.required": "We need to know your email address!",
			"password.regex": "Password must contain at least one uppercase letter, one lowercase letter, and one number",
		}),
	)

	if err != nil {
		return ctx.Response().Json(http.StatusBadRequest, http.Json{
			"message": err.Error(),
		})
	}
	if validator.Fails() {
		return ctx.Response().Json(http.StatusBadRequest, validator.Errors().All())
	}

	var user models.User
	err = facades.Orm().Query().Where("email", ctx.Request().Input("email")).First(&user)
	if err != nil {
		return ctx.Response().Json(http.StatusUnauthorized, http.Json{
			"message": "Invalid credentials",
		})
	}

	if !facades.Hash().Check(ctx.Request().Input("password"), user.Password) {
		return ctx.Response().Json(http.StatusUnauthorized, http.Json{
			"message": "Invalid credentials",
		})
	}

	token, err := facades.Auth(ctx).Login(&user)

	return ctx.Response().Success().Json(struct {
		Message string `json:"message"`
		Data    struct {
			models.User
			AccessToken string `json:"access_token"`
		} `json:"data"`
	}{
		Message: "Login successfully",
		Data: struct {
			models.User
			AccessToken string `json:"access_token"`
		}{
			User:        user,
			AccessToken: token,
		},
	})
}

func (r *AuthController) Me(ctx http.Context) http.Response {
	var user models.User
	if err := facades.Auth(ctx).User(&user); err != nil {
		fmt.Printf("Auth User Error: %v\n", err)
		return ctx.Response().Json(http.StatusUnauthorized, http.Json{
			"message": fmt.Sprintf("Unauthorized: %v", err),
		})
	}

	return ctx.Response().Success().Json(struct {
		Message string `json:"message"`
		Data    struct {
			models.User
		} `json:"data"`
	}{
		Message: "User retrieved successfully",
		Data: struct {
			models.User
		}{
			User: user,
		},
	})
}
