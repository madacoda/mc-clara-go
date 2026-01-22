package routes

import (
	"github.com/goravel/framework/contracts/route"
	"github.com/goravel/framework/facades"

	"clara/app/http/controllers"
	"clara/app/http/middleware"
)

func Api() {
	userController := controllers.NewUserController()
	authController := controllers.NewAuthController()

	facades.Route().Get("/users/{id}", userController.Show)

	facades.Route().Prefix("auth").Group(func(router route.Router) {
		router.Post("register", authController.Register)
		router.Post("login", authController.Login)

		router.Middleware(middleware.Auth()).
			Get("me", authController.Me)
	})

	courseCategoryController := controllers.NewCourseCategoryController()
	facades.Route().Prefix("course").Group(func(router route.Router) {
		router.Get("/category", courseCategoryController.Index)
		router.Post("/category", courseCategoryController.Store)
		router.Get("/category/{id}", courseCategoryController.Show)
		router.Put("/category/{id}", courseCategoryController.Update)
		router.Delete("/category/{id}", courseCategoryController.Destroy)
	})
}
