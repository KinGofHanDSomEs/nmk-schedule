package tgbot

import (
	"fmt"
	"strconv"
	"strings"
	"time"

	tgbotapi "github.com/go-telegram-bot-api/telegram-bot-api/v5"
	"github.com/kingofhandsomes/nmk-schedule/libs/e"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

func (t *TelegramBot) processUpdate(u tgbotapi.Update) error {
	var msg tgbotapi.MessageConfig

	switch {
	case u.CallbackQuery != nil:
		var err error

		msg, err = handleCallback(t.bot, t.grpcClient, u)
		if err != nil {
			return err
		}
	case u.Message != nil && u.Message.IsCommand():
		msg = handleCommand(u)
	case u.Message != nil && u.Message.Text != textEmpty:
		msg = handleText(t.grpcClient, u)
	default:
		return nil
	}

	msg.ParseMode = tgbotapi.ModeHTML
	if _, err := t.bot.Send(msg); err != nil {
		return e.WrapErr("can't send message", err)
	}

	return nil
}

func handleCommand(u tgbotapi.Update) tgbotapi.MessageConfig {
	chatID := u.Message.Chat.ID

	switch u.Message.Command() {
	case cmdStart:
		msg := tgbotapi.NewMessage(chatID, textStartCmd)
		msg.ReplyMarkup = createKeyboard([]button{
			{
				text: "Расписание",
				data: "schedule",
			},
		}, 1)

		setState(chatID, &UserState{
			status: stateIdle,
		})

		return msg
	case cmdHelp:
		setState(chatID, &UserState{
			status: stateIdle,
		})

		return tgbotapi.NewMessage(chatID, textHelpCmd)
	case cmdSchedule:
		setState(chatID, &UserState{
			status: stateWaitGroup,
		})

		return tgbotapi.NewMessage(chatID, textWriteGroup)
	}

	return tgbotapi.NewMessage(chatID, textUnknownCmd)
}

func handleText(client GRPClient, u tgbotapi.Update) tgbotapi.MessageConfig {
	chatID := u.Message.Chat.ID
	text := u.Message.Text

	state, ok := userState[chatID]
	if !ok {
		setState(chatID, &UserState{
			status: stateIdle,
		})
	}

	switch state.status {
	case stateWaitGroup:
		var groupID int

		if groupID, ok = groups[text]; ok {
			us := &UserState{
				status:  stateGroupSelected,
				group:   text,
				groupID: groupID,
				date:    time.Now(),
			}

			return createScheduleMessage(client, chatID, us)
		}

		if gs := findGroups(text); len(gs) > 0 {
			msg := tgbotapi.NewMessage(chatID, textChooseGroup)

			var buttons []button

			for _, g := range gs {
				buttons = append(buttons, button{g, g})
			}

			msg.ReplyMarkup = createKeyboard(buttons, 3)

			return msg
		}

		return tgbotapi.NewMessage(chatID, textNotFoundGroups)
	}

	return tgbotapi.NewMessage(chatID, textUnknown)
}

func handleCallback(bot *tgbotapi.BotAPI, client GRPClient, u tgbotapi.Update) (tgbotapi.MessageConfig, error) {
	callback := tgbotapi.NewCallback(u.CallbackQuery.ID, "Подождите")
	if _, err := bot.Request(callback); err != nil {
		return tgbotapi.MessageConfig{}, e.WrapErr("can't request callback", err)
	}

	chatID := u.CallbackQuery.Message.Chat.ID
	data := u.CallbackQuery.Data

	switch data {
	case callbackSchedule:
		setState(chatID, &UserState{
			status: stateWaitGroup,
		})

		return tgbotapi.NewMessage(chatID, textWriteGroup), nil
	case callbackNextDay:
		us := userState[chatID]
		us.date = us.date.AddDate(0, 0, 1)

		setState(chatID, us)

		return createScheduleMessage(client, chatID, us), nil
	case callbackLastDay:
		us := userState[chatID]
		us.date = us.date.AddDate(0, 0, -1)

		setState(chatID, us)

		return createScheduleMessage(client, chatID, us), nil
	case callbackCalendar:
		us := userState[chatID]
		us.status = stateChooseDate

		setState(chatID, us)

		msg := tgbotapi.NewMessage(chatID, textChooseYear)
		msg.ReplyMarkup = createYearKeyboard(us.date.Year())

		return msg, nil
	}

	switch {
	case strings.Contains(data, "year"):
		us := userState[chatID]

		yearStr := strings.Split(data, "_")[1]

		year, err := strconv.Atoi(yearStr)
		if err != nil {
			year = us.date.Year()
		}

		us.ChangeYear(year)

		setState(chatID, us)

		msg := tgbotapi.NewMessage(chatID, textChooseMonth)
		msg.ReplyMarkup = createMonthKeyboard()

		return msg, nil
	case strings.Contains(data, "month"):
		us := userState[chatID]

		monthStr := strings.Split(data, "_")[1]

		month, err := strconv.Atoi(monthStr)
		if err != nil {
			month = int(us.date.Month())
		}

		us.ChangeMonth(month)

		setState(chatID, us)

		msg := tgbotapi.NewMessage(chatID, textChooseDay)
		msg.ReplyMarkup = createDayKeyboard(us.date)

		return msg, nil
	case strings.Contains(data, "day"):
		us := userState[chatID]

		dayStr := strings.Split(data, "_")[1]

		day, err := strconv.Atoi(dayStr)
		if err != nil {
			day = us.date.Day()
		}

		us.ChangeDay(day)

		us.status = stateGroupSelected

		setState(chatID, us)

		msg := createScheduleMessage(client, chatID, us)
		msg.ReplyMarkup = createScheduleKeyboard()

		return msg, nil
	}

	for g, _ := range groups {
		if data == g {
			return createScheduleMessage(client, chatID, &UserState{
				status:  stateGroupSelected,
				group:   data,
				groupID: groups[data],
				date:    time.Now(),
			}), nil
		}
	}

	return tgbotapi.NewMessage(chatID, textUnknownCallback), fmt.Errorf("can't handle callback - %s", data)
}

func createScheduleMessage(client GRPClient, chatID int64, us *UserState) tgbotapi.MessageConfig {
	setState(chatID, us)

	var text string

	ss, err := client.GetSchedule(us.date, us.groupID)
	if err != nil {
		st, ok := status.FromError(err)
		if ok && st.Code() == codes.NotFound {
			msg := tgbotapi.NewMessage(chatID, fmt.Sprintf(patternNotFoundSchedule, us.group, us.Date(), us.Weekday()))
			msg.ReplyMarkup = createScheduleKeyboard()

			return msg
		} else {
			return tgbotapi.NewMessage(chatID, textInternalError)
		}
	}

	if len(ss) == 1 && ss[0].Number == 0 {
		text = fmt.Sprintf(patternNotLessons, us.group, us.Date(), us.Weekday())
	} else {
		text = createSchedule(us.group, ss)
	}

	msg := tgbotapi.NewMessage(chatID, text)
	msg.ReplyMarkup = createScheduleKeyboard()

	return msg
}
