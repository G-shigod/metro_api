package main

import (
	"fmt"
	"log"
	"os"

	"github.com/G-shigod/metro_api/internal/handlers"
	"github.com/G-shigod/metro_api/internal/routes"
	"github.com/G-shigod/metro_api/internal/telegrambot"
	"github.com/gin-gonic/gin"
)

func init() {
	routes.LoadVariables()
}
func main() {
	fmt.Println("hello world")

	r := gin.Default()
	r.GET("/GetInfo/:name", handlers.RequestInfo)
	telegrambot, err := telegrambot.NewTelegramBot(os.Getenv("BOT_API"), "http://localhost:8080")
	if err != nil {
		log.Fatalf("failed to launch bot: %v", err)
	}
	go telegrambot.Start()

	if err := r.Run(os.Getenv("PORT")); err != nil {
		os.Exit(1)
	}

}
