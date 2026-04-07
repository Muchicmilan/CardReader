package handlers

import (
	"CardReaderBackend/internal/services"
	"net/http"

	"github.com/gin-gonic/gin"
)

type UserHandler struct {
	Service services.UserServiceInterface
}

func (uh *UserHandler) CreateUser(c *gin.Context) {
	var req struct {
		Keycode string `json:"keycode"`
		Name    string `json:"name"`
	}

	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	err := uh.Service.CreateUser(req.Keycode, req.Name)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusCreated, gin.H{"user": req.Name})
}

func (uh *UserHandler) GetUsers(c *gin.Context) {
	users, err := uh.Service.GetUsers()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"users": users})
}

func (uh *UserHandler) DeactivateUser(c *gin.Context) {
	keycode := c.Param("keycode")

	err := uh.Service.DeactivateUser(keycode)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"message": "User deactivated"})
}

func (uh *UserHandler) DeleteUser(c *gin.Context) {
	keycode := c.Param("keycode")
	err := uh.Service.DeleteUser(keycode)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"message": "User deleted"})
}

func (uh *UserHandler) ActivateUser(c *gin.Context) {
	keycode := c.Param("keycode")
	err := uh.Service.ActivateUser(keycode)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"message": "User activated"})
}
