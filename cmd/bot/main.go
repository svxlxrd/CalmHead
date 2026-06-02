package main

import (
	"log"
	"os"

	tgbotapi "github.com/go-telegram-bot-api/telegram-bot-api/v5"

	"calmhead/internal/bot"
	"calmhead/internal/service"
	"calmhead/internal/storage"

	"github.com/joho/godotenv"
)

func main() {
	err := godotenv.Load()
	if err != nil {
		log.Println(".env not found")
	}

	token := os.Getenv("BOT_TOKEN")
	if token == "" {
		log.Fatal("BOT_TOKEN is not set")
	}

	// Telegram API создаётся ТОЛЬКО здесь
	api, err := tgbotapi.NewBotAPI(token)
	if err != nil {
		log.Fatal(err)
	}

	// storage
	store := storage.NewStorage()

	// service
	taskService := service.NewService(store)

	// bot layer
	bot := bot.NewBot(api, taskService)

	// run
	bot.Start()
}
