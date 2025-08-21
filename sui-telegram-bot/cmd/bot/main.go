package main

import (
	"log"
	"os"
	"os/signal"
	"sui-telegram-bot/internal/bot"
	"sui-telegram-bot/internal/config"
	"syscall"
)

func main() {
	// Load configuration from configs/config.yml
	cfg, err := config.LoadConfig("configs/config.yml")
	if err != nil {
		log.Fatalf("FATAL: Failed to load config: %v", err)
	}

	// Create a new bot instance
	b, err := bot.NewBot(cfg)
	if err != nil {
		log.Fatalf("FATAL: Failed to create bot: %v", err)
	}

	// Start the bot in a separate goroutine
	go func() {
		if err := b.Start(); err != nil {
			log.Fatalf("FATAL: Bot stopped with error: %v", err)
		}
	}()

	log.Println("Bot is now running. Press CTRL-C to exit.")

	// Wait for shutdown signal
	sc := make(chan os.Signal, 1)
	signal.Notify(sc, syscall.SIGINT, syscall.SIGTERM, os.Interrupt)
	<-sc

	log.Println("Shutting down bot...")
	b.Stop()
	log.Println("Bot gracefully stopped.")
}
