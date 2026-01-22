package middleware

import (
	"strings"

	"github.com/goravel/framework/contracts/http"
	"github.com/goravel/framework/facades"
)

func Auth() http.Middleware {
	return func(ctx http.Context) {
		authHeader := ctx.Request().Header("Authorization", "")
		if authHeader == "" {
			ctx.Request().AbortWithStatusJson(http.StatusUnauthorized, http.Json{
				"message": "Missing token",
			})
			return
		}

		token := strings.TrimPrefix(authHeader, "Bearer ")

		_, err := facades.Auth(ctx).Parse(token)
		if err != nil || !facades.Auth(ctx).Check() {
			ctx.Request().AbortWithStatusJson(http.StatusUnauthorized, http.Json{
				"message": "Unauthorized",
			})
			return
		}

		ctx.Request().Next()
	}
}
