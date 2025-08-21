package bot

import (
	"context"
	"log"
	"sui-telegram-bot/internal/config"
	"sui-telegram-bot/internal/sui"
	"time"

	tgbotapi "github.com/go-telegram-bot-api/telegram-bot-api/v5"
)

// Bot struct holds the main components of the bot.
type Bot struct {
	cfg       *config.Config
	api       *tgbotapi.BotAPI
	suiClient *sui.Client
	ctx       context.Context
	cancel    context.CancelFunc
}

// NewBot creates a new Bot instance.
func NewBot(cfg *config.Config) (*Bot, error) {
	// Initialize S-UI client and check connection
	suiClient := sui.NewClient(cfg.SUI.APIHost, cfg.SUI.APIToken)
	if err := suiClient.GetStatus(); err != nil {
		return nil, err
	}
	log.Println("INFO: Successfully connected to S-UI panel.")

	// Initialize Telegram Bot API
	api, err := tgbotapi.NewBotAPI(cfg.Telegram.Token)
	if err != nil {
		return nil, err
	}
	log.Printf("INFO: Authorized on account %s", api.Self.UserName)
	// api.Debug = true

	ctx, cancel := context.WithCancel(context.Background())

	return &Bot{
		cfg:       cfg,
		api:       api,
		suiClient: suiClient,
		ctx:       ctx,
		cancel:    cancel,
	}, nil
}

// Start begins the bot's update loop.
func (b *Bot) Start() error {
	u := tgbotapi.NewUpdate(0)
	u.Timeout = 60
	updates := b.api.GetUpdatesChan(u)

	for {
		select {
		case update := <-updates:
			b.handleUpdate(update)
		case <-b.ctx.Done():
			return nil
		}
	}
}

// Stop gracefully shuts down the bot.
func (b *Bot) Stop() {
	b.cancel()
	// Allow some time for graceful shutdown
	time.Sleep(1 * time.Second)
}

func (b *Bot) handleUpdate(update tgbotapi.Update) {
	if update.Message != nil {
		if update.Message.IsCommand() {
			b.handleCommand(update.Message)
		}
	}
}
