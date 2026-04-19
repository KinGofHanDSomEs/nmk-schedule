package tgbot

import (
	"time"

	tgbotapi "github.com/go-telegram-bot-api/telegram-bot-api/v5"
	"github.com/kingofhandsomes/nmk-schedule/libs/logger"
	"github.com/kingofhandsomes/nmk-schedule/libs/models"
)

type GRPClient interface {
	GetSchedule(date time.Time, groupId int) ([]*models.Schedule, error)
	GetGroups() ([]*models.Group, error)
}

type TelegramBot struct {
	l          logger.LgInterface
	bot        *tgbotapi.BotAPI
	grpcClient GRPClient
}

type button struct {
	text string
	data string
}

type UserState struct {
	status  string
	group   string
	groupID int
	date    time.Time
}

func (us *UserState) Date() string {
	return us.date.Format("02.01.2006")
}

func (us *UserState) Weekday() string {
	return weekDayTranslator[us.date.Weekday()]
}

func (us *UserState) ChangeYear(year int) {
	us.date = time.Date(year, us.date.Month(), us.date.Day(), 0, 0, 0, 0, time.Local)
}

func (us *UserState) ChangeMonth(month int) {
	us.date = time.Date(us.date.Year(), time.Month(month), us.date.Day(), 0, 0, 0, 0, time.Local)
}

func (us *UserState) ChangeDay(day int) {
	us.date = time.Date(us.date.Year(), us.date.Month(), day, 0, 0, 0, 0, time.Local)
}
