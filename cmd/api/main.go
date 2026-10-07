package main

import (
	"log"

	"github.com/gin-gonic/gin"
	"github.com/hachahine/go_drive/internal/controller"
	"github.com/hachahine/go_drive/internal/storage"
)

func main() {

	db, err := storage.InitDb()
	if err != nil {
		panic(err)
	}
	log.Print("Conn")

	defer storage.CloseDb(db)


	
	router := gin.Default()

	hc := controller.NewProductController()
	hc.RegisterRoutes(router)

	log.Print("Starting Gin Server")
	router.Run(":8080")
}
