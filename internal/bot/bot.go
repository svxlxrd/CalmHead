package bot

import (
	"fmt"
	"log"
	"strconv"
	"strings"

	tgbotapi "github.com/go-telegram-bot-api/telegram-bot-api/v5"
	"calmhead/internal/service"
)

type Bot struct {
	api     *tgbotapi.BotAPI
	service *service.Service
}

func NewBot(api *tgbotapi.BotAPI, svc *service.Service) *Bot {
	return &Bot{
		api:     api,
		service: svc,
	}
}

// Start запускает бесконечный цикл получения обновлений от Telegram
func (b *Bot) Start() {
	log.Printf("Бот успешно авторизован: %s", b.api.Self.UserName)

	u := tgbotapi.NewUpdate(0)
	u.Timeout = 60

	updates := b.api.GetUpdatesChan(u)

	for update := range updates {
		if update.Message == nil {
			continue
		}

		if update.Message.IsCommand() {
			b.handleCommand(update.Message)
		}
	}
}

func (b *Bot) handleCommand(msg *tgbotapi.Message) {
	chatID := msg.Chat.ID
	var replyText string

	switch msg.Command() {
	case "start":
		replyText = "Привет! Я твой персональный ToDo бот. Используй `/help`, чтобы увидеть список команд."

	case "help":

		replyText = "📋 *Доступные команды:*\n\n" +
			"/add `<название>` - Добавить новую задачу\n" +
			"/list - Показать список ваших задач\n" +
			"/done `<id>` - Отметить задачу как выполненную\n" +
			"/delete `<id>` - Удалить задачу из списка"

	case "add":
		args := msg.CommandArguments()

		task, err := b.service.AddTask(chatID, args)
		if err != nil {
			replyText = fmt.Sprintf("⚠️ Ошибка: %s", err.Error())
		} else {
			replyText = fmt.Sprintf("✅ Задача №%d *\"%s\"* успешно добавлена!", task.ID, task.Text)
		}

	case "list":
		tasks := b.service.ListTasks(chatID)
		if len(tasks) == 0 {
			replyText = "Ваш список задач пуст. Отличная работа! 🥳"
		} else {
			var sb strings.Builder
			sb.WriteString("📋 *Ваш список задач:*\n\n")
			for _, t := range tasks {
				status := "❌"
				if t.Done {
					status = "✅" // Если выполнена — ставим галочку
				}
				sb.WriteString(fmt.Sprintf("%s *[%d]* %s\n", status, t.ID, t.Text))
			}
			replyText = sb.String()
		}

	case "done":
		args := msg.CommandArguments()
		id, err := strconv.Atoi(strings.TrimSpace(args))
		if err != nil {
			replyText = "Пожалуйста, укажите корректный числовой ID после команды. Пример: `/done 1`"
		} else {
			err := b.service.CompleteTask(chatID, id)
			if err != nil {
				replyText = fmt.Sprintf("⚠️ Ошибка: %s", err.Error())
			} else {
				replyText = fmt.Sprintf("🎉 Задача №%d отмечена как выполненная!", id)
			}
		}

	case "delete":
		args := msg.CommandArguments()
		id, err := strconv.Atoi(strings.TrimSpace(args))
		if err != nil {
			replyText = "Пожалуйста, укажите корректный числовой ID после команды. Пример: `/delete 1`"
		} else {
			err := b.service.DeleteTask(chatID, id)
			if err != nil {
				replyText = fmt.Sprintf("⚠️ Ошибка: %s", err.Error())
			} else {
				replyText = fmt.Sprintf("🗑️ Задача №%d успешно удалена.", id)
			}
		}
	default:
		replyText = "Я не знаю такой команды. Наберите `/help` для списка доступных команд."
	}

	// Формируем ответное сообщение
	reply := tgbotapi.NewMessage(chatID, replyText)
	reply.ParseMode = tgbotapi.ModeMarkdown

	if _, err := b.api.Send(reply); err != nil {
		log.Printf("Ошибка при отправке сообщения в чат %d: %v", chatID, err)
	}
}