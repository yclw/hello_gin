package router

import (
	"yclw/hello/internal/controller"

	"github.com/gin-gonic/gin"
)

func SetupRouter(router *gin.Engine, helloController *controller.HelloController) {
	router.GET("/hello", helloController.Hello)
}
