package tgbot

import (
	"fmt"
	"sort"
	"strconv"
	"strings"
	"time"

	tgbotapi "github.com/go-telegram-bot-api/telegram-bot-api/v5"
	"github.com/kingofhandsomes/nmk-schedule/libs/models"
)

func createSchedule(group string, ss []*models.Schedule) string {
	res := headerScheduleText(ss[0].Date, group) + "\n"

	res += rowsScheduleText(ss)

	return res + "\n\n" + footerScheduleText(ss[0].UpdatedAt)
}

func headerScheduleText(date time.Time, group string) string {
	return fmt.Sprintf(patternScheduleHeader, group, date.Format("02.01.2006"), weekDayTranslator[date.Weekday()])
}

func rowsScheduleText(ss []*models.Schedule) string {
	var rows string

	for i := 0; i < len(ss); i++ {
		s := ss[i]

		number := strconv.Itoa(s.Number)

		if s.Subgroup != 0 {
			number += fmt.Sprintf(".%d", s.Subgroup)
		}

		rows += fmt.Sprintf(patternLesson, number, s.Subject, s.Cabinet, s.Teacher)
	}

	return rows
}

func footerScheduleText(updated time.Time) string {
	minutes := int(time.Since(updated).Minutes())
	if minutes < 60 {
		text := "минут"

		if minutes < 10 || minutes > 20 {
			switch {
			case minutes%10 == 1:
				text = "минута"
			case minutes%10 >= 2 && minutes%10 <= 4:
				text = "минуты"
			}
		}

		return fmt.Sprintf("Обновлено <b>%d</b> %s назад", minutes, text)
	}

	hours := minutes / 60

	text := "часов"

	if hours < 10 || hours > 20 {
		switch {
		case hours%10 == 1:
			text = "час"
		case hours%10 >= 2 && minutes%10 <= 4:
			text += "часа"
		}
	}

	return fmt.Sprintf("Обновлено <b>%d</b> %s назад ⏱️", hours, text)
}

func findGroups(text string) []string {
	var res []string

	text = strings.ToUpper(strings.TrimSpace(text))

	for g, _ := range groups {
		if strings.Contains(strings.ToUpper(g), text) {
			res = append(res, g)
		}
	}

	sort.Strings(res)

	return res
}

func createKeyboard(buttons []button, line int) tgbotapi.InlineKeyboardMarkup {
	var rows [][]tgbotapi.InlineKeyboardButton

	for i := 0; i < len(buttons); i += line {
		end := i + line
		if end > len(buttons) {
			end = len(buttons)
		}

		var row []tgbotapi.InlineKeyboardButton

		for _, btn := range buttons[i:end] {
			row = append(row, tgbotapi.NewInlineKeyboardButtonData(btn.text, btn.data))
		}

		rows = append(rows, row)
	}

	return tgbotapi.NewInlineKeyboardMarkup(rows...)
}

func createScheduleKeyboard() tgbotapi.InlineKeyboardMarkup {
	return createKeyboard([]button{
		{"⏮️ Предыдущее", "last_day"},
		{"Следующее ⏭️", "next_day"},
		{"Календарь 📅", "calendar"},
	}, 2)
}

func createYearKeyboard(year int) tgbotapi.InlineKeyboardMarkup {
	return createKeyboard([]button{
		{strconv.Itoa(year - 1), fmt.Sprintf("year_%d", year-1)},
		{strconv.Itoa(year), fmt.Sprintf("year_%d", year)},
		{strconv.Itoa(year + 1), fmt.Sprintf("year_%d", year+1)},
	}, 3)
}

func createMonthKeyboard() tgbotapi.InlineKeyboardMarkup {
	var buttons []button

	for i := 1; i <= 12; i++ {
		buttons = append(buttons, button{strconv.Itoa(i), fmt.Sprintf("month_%d", i)})
	}

	return createKeyboard(buttons, 6)
}

func createDayKeyboard(date time.Time) tgbotapi.InlineKeyboardMarkup {
	var buttons []button

	year, month, _ := date.Date()
	daysInMonth := time.Date(year, month+1, 0, 0, 0, 0, 0, date.Location()).Day()

	for day := 1; day <= daysInMonth; day++ {
		buttons = append(buttons, button{strconv.Itoa(day), fmt.Sprintf("day_%d", day)})
	}

	return createKeyboard(buttons, 6)
}

func setState(userID int64, state *UserState) {
	mu.Lock()
	defer mu.Unlock()

	userState[userID] = state
}
