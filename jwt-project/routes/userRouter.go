package routes

import (
	controller "github.com/0xaliez/learning-go/jwt-project/controllers"
	middleware "github.com/0xaliez/learning-go/jwt-project/middleware"
	"github.com/gin-gonic/gin"
)

func UserRoutes(incomingRoutes *gin.Engine) {
	incomingRoutes.Use(middleware.Authentication())
	incomingRoutes.GET("/users", controller.GetUsers())
	incomingRoutes.GET("/users/:user_id", controller.GetUser())
}
