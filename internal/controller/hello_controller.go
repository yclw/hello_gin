package controller

import (
	"net/http"
	"yclw/hello/internal/dto"
	"yclw/hello/internal/service"

	"github.com/gin-gonic/gin"
)

type HelloController struct {
	helloService *service.HelloService
}

func NewHelloController(helloService *service.HelloService) *HelloController {
	return &HelloController{helloService: helloService}
}

func (c *HelloController) Demo(ctx *gin.Context) {
	// 处理请求

	// 调用服务

	// 返回响应

}

func (c *HelloController) Hello(ctx *gin.Context) {
	// 处理请求
	var request dto.HelloRequest
	if request.Name = ctx.Query("name"); request.Name == "" {
		ctx.JSON(http.StatusBadRequest, dto.BadRequest("name is required"))
		return
	}

	// 调用服务
	hello := c.helloService.Hello(request.Name)

	// 返回响应
	response := dto.HelloResponse{Hello: hello}
	ctx.JSON(http.StatusOK, dto.Success(response))
}
