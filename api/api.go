package api

import (
	"CardReaderBackend/db"
	"CardReaderBackend/handlers"
	mqttclient "CardReaderBackend/mqtt"
	"CardReaderBackend/router"
	"CardReaderBackend/services"
	"log"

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
	router.InitRoutes(r, userHandler, readingHandler, notificationService)
	r.Static("/static", "./view")
	r.StaticFile("/", "./view/index.html")

	//Init MqttClient sinhrono pa mora paralelno
	go func() {
		mqttClient := mqttclient.InitMQTT(userService, readingService, notificationService)
		_ = mqttClient
	}()

	//Init Notification sistem

	err := r.Run(":8080")
	if err != nil {
		log.Fatal("Error starting server", err)
	}
}
