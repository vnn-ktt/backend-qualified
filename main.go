package main

import (
	"log"
	"time"

	"gopkg.in/telebot.v3"
)

func main() {
	pref := telebot.Settings{
		Token:  "BOT_TOKEN",
		Poller: &telebot.LongPoller{Timeout: 10 * time.Second},
	}

	bot, err := telebot.NewBot(pref)
	if err != nil {
		log.Fatal(err)
		return
	}

	bot.Handle("/start", func(c telebot.Context) error {
		return c.Send("Привет! 👋 Я твой Golang ТГ-Бот.")
	})

	bot.Handle(telebot.OnText, func(c telebot.Context) error {
		return c.Send("Ты сказал: " + c.Text())
	})

	log.Println("✅ Бот запущен")
	bot.Start()
}
