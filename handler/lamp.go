package handler

import (
	"lamp-api/model"
	"lamp-api/service"
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

type LampHandler struct {
	service *service.LampService
}

func NewLampHandler(s *service.LampService) *LampHandler {
	return &LampHandler{service: s}
}

func (h *LampHandler) AddLamp(c *gin.Context) {
	var lamp model.Lamp
	if err := c.ShouldBindJSON(&lamp); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	lamp.ID = uuid.New().String()
	if err := h.service.Add(&lamp); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusCreated, lamp)
}

func (h *LampHandler) GetLamp(c *gin.Context) {
	id := c.Param("id")
	lamp, err := h.service.GetById(id)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "灯具不存在"})
		return
	}
	c.JSON(http.StatusOK, lamp)
}

func (h *LampHandler) GetAllLamps(c *gin.Context) {
	lamps, err := h.service.List()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, lamps)
}

func (h *LampHandler) UpdateLamp(c *gin.Context) {
	id := c.Param("id")
	var lamp model.Lamp
	if err := c.ShouldBindJSON(&lamp); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	if err := h.service.Update(id, &lamp); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"message": "更新成功"})
}

func (h *LampHandler) DeleteLamp(c *gin.Context) {
	id := c.Param("id")
	if err := h.service.Delete(id); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"message": "删除成功"})
}
