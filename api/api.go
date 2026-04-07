package api

import (
	"CardReaderBackend/db"
	"CardReaderBackend/handlers"
	mqttclient "CardReaderBackend/mqtt"
	"CardReaderBackend/router"
	"CardReaderBackend/services"
	"io"
	"log"
	"time"

	"github.com/gin-gonic/gin"
)

func InitApi() {
	//Init DB
	database := db.InitDB()

	//Init Services
	userService := &services.UserService{DB: database}
	readingService := &services.ReadingService{DB: database}
	notificationService := &services.NotificationService{}

	//Init Handlers
	userHandler := &handlers.UserHandler{Service: userService}
	readingHandler := &handlers.ReadingHandler{Service: readingService}

	//Init Routes
	r := gin.Default()
	router.InitRoutes(r, userHandler, readingHandler)
	r.Static("/static", "./view")
	r.StaticFile("/", "./view/index.html")

	//Init MqttClient sinhrono pa mora paralelno
	go func() {
		mqttClient := mqttclient.InitMQTT(userService, readingService, notificationService)
		_ = mqttClient
	}()

	//Init Notification sistem
	r.GET("/api/events", func(c *gin.Context) {
		ch := notificationService.Register()
		defer notificationService.Unregister(ch)

		c.Header("Content-Type", "text/event-stream")
		c.Header("Cache-Control", "no-cache")
		c.Header("Connection", "keep-alive")
		c.Header("Transfer-Encoding", "chunked")
		c.Header("X-Accel-Buffering", "no")

		c.Stream(func(w io.Writer) bool {
			select {
			case <-ch:
				c.SSEvent("message", "refresh")
				return true
			case <-time.After(20 * time.Second):
				c.SSEvent("ping", "keep-alive")
				return true
			case <-c.Request.Context().Done():
				notificationService.Unregister(ch)
				return false
			}
		})
	})
	err := r.Run(":8080")
	if err != nil {
		log.Fatal("Error starting server", err)
	}
}
