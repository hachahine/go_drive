package main

import(
	"log"
	"github.com/gin-gonic/gin"
	"github.com/hachahine/go_drive/internal/controller"
)

func main(){
	
	router := gin.Default()

	hc := controller.NewProductController()
	hc.RegisterRoutes(router)

	log.Print("Starting Gin Server")
	router.Run(":8080")
}