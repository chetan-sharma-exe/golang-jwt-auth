package routes

import (
	controller "github.com/chetan-sharma-exe/golang-jwt-auth/controllers"
	"github.com/chetan-sharma-exe/golang-jwt-auth/middleware"
	"github.com/gin-gonic/gin"
)

func UserRoutes(incomingRoutes *gin.Engine) {
	incomingRoutes.Use(middleware.Authenticate())
	incomingRoutes.GET("/users", controller.GetUsers())
	incomingRoutes.GET("/users/:user_id", controller.GetUser())
}
