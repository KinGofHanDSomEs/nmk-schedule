package tgbot

import (
	"sync"

	tgbotapi "github.com/go-telegram-bot-api/telegram-bot-api/v5"
	"github.com/kingofhandsomes/nmk-schedule/libs/logger"
)

func MustNew(l logger.LgInterface, token, level string, grpcClient GRPClient) TelegramBot {
	bot, err := tgbotapi.NewBotAPI(token)
	if err != nil {
		l.Fatal("can't create bot", err)
	}

	if level == "debug" {
		bot.Debug = true
	}

	return TelegramBot{
		l:          l,
		bot:        bot,
		grpcClient: grpcClient,
	}
}

func (t *TelegramBot) MustStart(offset int) {
	gs, err := t.grpcClient.GetGroups()
	if err != nil {
		t.l.Fatal("can't get groups", err)
	}

	mu.Lock()

	for _, g := range gs {
		groups[g.Name] = g.ID
	}

	mu.Unlock()

	u := tgbotapi.NewUpdate(offset)
	u.Timeout = 60
	u.AllowedUpdates = []string{}

	updates := t.bot.GetUpdatesChan(u)

	var wg sync.WaitGroup

	for update := range updates {
		wg.Add(1)

		go func() {
			defer wg.Done()

			if err = t.processUpdate(update); err != nil {
				t.l.Error("can't process update", err, update)
			}
		}()
	}

	wg.Wait()
}

func (t *TelegramBot) Shutdown() {
	t.bot.StopReceivingUpdates()
}
