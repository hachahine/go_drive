package controller

import (
	"github.com/gin-gonic/gin"
)

type HealthController struct{}

func NewProductController() *HealthController{
	return &HealthController{}
}

func (hc *HealthController) RegisterRoutes(r *gin.Engine){
	routes := r.Group("/health")
	routes.GET("/ping", hc.ping)
}

func (hc *HealthController) ping(c *gin.Context){
	c.JSON(200, gin.H{"message": "pong"})
}