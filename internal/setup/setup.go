package setup

import (
	"context"
	"fmt"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"time"
	"yclw/hello/config"
	"yclw/hello/internal/controller"
	"yclw/hello/internal/dao/hello_dao"
	"yclw/hello/internal/router"
	"yclw/hello/internal/service"

	"github.com/gin-gonic/gin"
)

func Run() {
	// init config
	config.Init()

	// init router
	helloController := InitController()

	// init router
	r := gin.Default()
	router.SetupRouter(r, helloController)

	// run
	server := &http.Server{
		Addr:         fmt.Sprintf("%s:%d", config.Conf.Server.Host, config.Conf.Server.Port),
		Handler:      r,
		ReadTimeout:  time.Duration(config.Conf.Server.ReadTimeout) * time.Second,
		WriteTimeout: time.Duration(config.Conf.Server.WriteTimeout) * time.Second,
	}
	go func() {
		if err := server.ListenAndServe(); err != nil {
			slog.Error("listen", "error", err)
		}
	}()

	// wait for signal
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, os.Interrupt)
	<-quit
	slog.Info("shutting down server...")
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	server.Shutdown(ctx)
}

func InitController() *controller.HelloController {
	// dao
	helloDao := hello_dao.NewHelloDao()

	// service
	helloService := service.NewHelloService(helloDao)

	// controller
	helloController := controller.NewHelloController(helloService)

	return helloController
}
