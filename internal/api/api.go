package api

import (
	"CardReaderBackend/internal/db"
	handlers2 "CardReaderBackend/internal/handlers"
	mqttclient "CardReaderBackend/internal/mqtt"
	"CardReaderBackend/internal/router"
	services2 "CardReaderBackend/internal/services"
	"log"

	"github.com/gin-gonic/gin"
)

var mqttClient *mqttclient.MQTTClient

func Start() {
	//Init DB
	database := db.InitDB()

	//Init Services
	userService := &services2.UserService{DB: database}
	readingService := &services2.ReadingService{DB: database}
	notificationService := &services2.NotificationService{}

	//Init Handlers
	userHandler := &handlers2.UserHandler{Service: userService}
	readingHandler := &handlers2.ReadingHandler{Service: readingService}

	//Init Routes
	r := gin.Default()
	router.InitRoutes(r, userHandler, readingHandler, notificationService)
	r.Static("/static", "./frontend")
	r.StaticFile("/", "./frontend/index.html")

	//Init MqttClient sinhrono pa mora paralelno
	go func() {
		mqttClient, _ = mqttclient.NewMqttClient(readingService, notificationService)
	}()

	err := r.Run(":8080")
	if err != nil {
		log.Fatal("Error starting server", err)
	}
}
