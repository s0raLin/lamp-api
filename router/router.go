package router

import (
	"lamp-api/handler"
	"lamp-api/service"

	"github.com/gin-gonic/gin"
)

func SetupRouter() *gin.Engine {
	r := gin.Default()

	lampService := service.NewLampService()
	lampHandler := handler.NewLampHandler(lampService)

	api := r.Group("/api/v1")
	{
		lamps := api.Group("/lamps")
		{
			lamps.POST("", lampHandler.AddLamp)
			lamps.GET("", lampHandler.GetAllLamps)
			lamps.GET("/:id", lampHandler.GetLamp)
			lamps.PUT("/:id", lampHandler.UpdateLamp)
			lamps.DELETE("/:id", lampHandler.DeleteLamp)
		}
	}
	return r
}
