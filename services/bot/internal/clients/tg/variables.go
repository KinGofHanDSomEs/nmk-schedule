package tgbot

import (
	"sync"
	"time"
)

var (
	mu        = sync.Mutex{}
	userState = make(map[int64]*UserState)
	groups    = make(map[string]int)

	weekDayTranslator = map[time.Weekday]string{
		time.Monday:    "Пн",
		time.Tuesday:   "Вт",
		time.Wednesday: "Ср",
		time.Thursday:  "Чт",
		time.Friday:    "Пт",
		time.Saturday:  "Сб",
		time.Sunday:    "Вс",
	}
	//monthTranslator = map[time.Month]string{
	//	time.January:   "янв",
	//	time.February:  "фев",
	//	time.March:     "мар",
	//	time.April:     "апр",
	//	time.May:       "май",
	//	time.June:      "июн",
	//	time.July:      "июл",
	//	time.August:    "авг",
	//	time.September: "сен",
	//	time.October:   "окт",
	//	time.November:  "ноя",
	//	time.December:  "дек",
	//}
)

const (
	cmdStart    = "start"
	cmdHelp     = "help"
	cmdSchedule = "schedule"

	textStartCmd   = "Привет, это бот для <b>вывода расписания занятий</b> нефтекамского машиностроительного колледжа! 👋"
	textHelpCmd    = "<b>/start</b> - Начало 🚀\n<b>/schedule</b> - Просмотр расписания 🔍\n"
	textUnknownCmd = "Неизвестная команда! 🙈"

	textWriteGroup     = "<b>Введите группу</b> ✏️"
	textChooseGroup    = "<b>Выберите группу</b> 👥"
	textNotFoundGroups = "Группы <b>не найдены</b>! <b>Введите еще раз</b> 🔎❌"

	textChooseYear  = "<b>Выберите год</b> 📅"
	textChooseMonth = "<b>Выберите месяц</b> 🌒"
	textChooseDay   = "<b>Выберите день</b> ☀️"

	textUnknown         = "Я не понимаю к чему вы написали данный текст? 🤔"
	textUnknownCallback = "Неизвестное событие! ❓"

	textEmpty = ""

	patternNotFoundSchedule = "<b>Расписание не найдено!</b> <i>%s</i> %s %s 📅❌"
	patternNotLessons       = "<b>Занятий нет!</b> <i>%s</i> %s %s 📚"
	patternLesson           = "\n<b>%-4s</b> %-10s <i>%-5s</i> %-10s"
	patternScheduleHeader   = "<b>%s</b> | <b><i>%s</i></b> | <b><i>%s</i></b>"

	textInternalError = "Ошибка внутри сервера! ⚠️🔥"

	stateIdle          = ""
	stateWaitGroup     = "wait_group"
	stateGroupSelected = "group_selected"
	stateChooseDate    = "choose_date"

	callbackSchedule = "schedule"
	callbackNextDay  = "next_day"
	callbackLastDay  = "last_day"
	callbackCalendar = "calendar"
)
