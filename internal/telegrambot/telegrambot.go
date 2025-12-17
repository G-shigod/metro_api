package telegrambot

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
	"strings"

	"github.com/G-shigod/metro_api/internal/models"
	tgbotapi "github.com/go-telegram-bot-api/telegram-bot-api/v5"
)

type TelegrambotApi struct {
	Bot    *tgbotapi.BotAPI
	ApiURL string
}

func NewTelegramBot(token, url string) (*TelegrambotApi, error) {
	bot, err := tgbotapi.NewBotAPI(token)
	if err != nil {
		return nil, fmt.Errorf("failed to create bot: %v", err)
	}
	return &TelegrambotApi{
		Bot:    bot,
		ApiURL: url,
	}, nil
}

func (tb *TelegrambotApi) Start() {
	u := tgbotapi.NewUpdate(0)
	u.Timeout = 60

	updates := tb.Bot.GetUpdatesChan(u)

	for update := range updates {
		if update.Message == nil || !update.Message.IsCommand() {
			continue
		}

		msg := tgbotapi.NewMessage(update.Message.Chat.ID, "")
		command := update.Message.Command()
		args := strings.TrimSpace(update.Message.CommandArguments())

		switch command {
		case "station":
			if args == "" {
				msg.Text = "Пожалуйста укажите станцию (например: /station Абая)"
				tb.Bot.Send(msg)
				continue
			}

			station := url.PathEscape(args)

			resp, err := http.Get(tb.ApiURL + "/GetInfo/" + station)
			if err != nil {
				msg.Text = "failed to connect to API"
				tb.Bot.Send(msg)
				continue
			}
			defer resp.Body.Close()

			response := models.Response{}
			if err := json.NewDecoder(resp.Body).Decode(&response); err != nil {
				msg.Text = "Ошибка обработки ответа"
				tb.Bot.Send(msg)
				continue
			}
			msg.Text = fmt.Sprintf(
				"🚉 *%s*\n\n➡️ *В сторону Б. Момышулы:* %s\n⬅️ *В сторону Райымбек батыра:* %s",
				response.Station,
				response.ToBaurzhan,
				response.ToRayimbek,
			)
			msg.ParseMode = "Markdown"
			tb.Bot.Send(msg)

		case "help":
			msg.Text = `Используйте названия по умолчанию для команды /station: 
			
			Райымбек батыра
			Жибек Жолы
			Алмалы
			Абая
			Байконыр
			Театр имени М. Ауэзова
			Алатау
			Сайран
			Москва
			Сарыарка
			Б.Момышулы`
			tb.Bot.Send(msg)

		default:
			msg.Text = `Неизвестная команда. Используйте /station <название станции>
			Воспользуйтесь командой /help чтобы узнать названия станции по умолчанию`
			tb.Bot.Send(msg)
		}
	}
}
