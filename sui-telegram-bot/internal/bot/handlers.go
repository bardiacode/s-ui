package bot

import (
	"fmt"
	tgbotapi "github.com/go-telegram-bot-api/telegram-bot-api/v5"
	"log"
)

func (b *Bot) handleCommand(message *tgbotapi.Message) {
	log.Printf("INFO: Received command '%s' from user %s", message.Command(), message.From.UserName)

	switch message.Command() {
	case "start":
		b.handleStartCommand(message)
	default:
		b.sendSimpleMessage(message.Chat.ID, "دستور وارد شده نامعتبر است.")
	}
}

func (b *Bot) handleStartCommand(message *tgbotapi.Message) {
	welcomeText := fmt.Sprintf("سلام %s! به ربات مدیریت پنل S-UI خوش آمدید.", message.From.FirstName)
	msg := tgbotapi.NewMessage(message.Chat.ID, welcomeText)

	// Create a custom keyboard with main menu options
	keyboard := tgbotapi.NewReplyKeyboard(
		tgbotapi.NewKeyboardButtonRow(
			tgbotapi.NewKeyboardButton("سرویس من 👤"),
			tgbotapi.NewKeyboardButton("تمدید سرویس 💳"),
		),
		tgbotapi.NewKeyboardButtonRow(
			tgbotapi.NewKeyboardButton("پشتیبانی 📞"),
			tgbotapi.NewKeyboardButton("راهنما 💡"),
		),
	)
	msg.ReplyMarkup = keyboard

	b.sendMessage(msg)
}

// --- Helper functions to send messages ---

func (b *Bot) sendMessage(msg tgbotapi.Chattable) {
	if _, err := b.api.Send(msg); err != nil {
		log.Printf("WARN: Failed to send message: %v", err)
	}
}

func (b *Bot) sendSimpleMessage(chatID int64, text string) {
	msg := tgbotapi.NewMessage(chatID, text)
	b.sendMessage(msg)
}
