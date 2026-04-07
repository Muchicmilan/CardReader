package handlers

import (
	"CardReaderBackend/internal/services"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
)

type ReadingHandler struct {
	Service *services.ReadingService
}

func (rh *ReadingHandler) CreateReading(c *gin.Context) {
	var req struct {
		Keycode   string `json:"keycode"`
		Mac       string `json:"mac"`
		Succeeded bool   `json:"succeeded"`
	}

	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	err := rh.Service.CreateReadings(req.Keycode, req.Mac, req.Succeeded)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"reading": req})
}

func (rh *ReadingHandler) GetReadings(c *gin.Context) {
	limitStr := c.DefaultQuery("limit", "20")
	offsetStr := c.DefaultQuery("offset", "0")

	limit, _ := strconv.Atoi(limitStr)
	offset, _ := strconv.Atoi(offsetStr)

	readings, err := rh.Service.GetReadings(limit, offset)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"readings": readings})
}
