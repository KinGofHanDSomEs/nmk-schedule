package service

import (
	"fmt"
	"net/http"
	"strconv"
	"strings"
	"time"
	"unicode"

	"github.com/PuerkitoBio/goquery"
	"github.com/kingofhandsomes/nmk-schedule/libs/e"
	"github.com/kingofhandsomes/nmk-schedule/libs/models"
)

func getScheduleFromSite(date time.Time, groupId, linkNumber int) ([]*models.Schedule, error) {
	res, err := http.Get(fmt.Sprintf("https://nmknf.ru/html/cg%d.htm", linkNumber))
	if err != nil {
		return nil, err
	}
	defer res.Body.Close()

	if res.StatusCode != 200 {
		return nil, e.ErrStatusCode
	}

	doc, err := goquery.NewDocumentFromReader(res.Body)
	if err != nil {
		return nil, err
	}

	rows := doc.Find(".output-table tbody tr").Slice(3, goquery.ToEnd)

	for i := 0; i < rows.Length(); i += 9 {
		if i >= rows.Length() {
			break
		}

		row := rows.Eq(i)

		textDate := strings.TrimSpace(row.First().Text())
		if len(textDate) < 10 {
			continue
		}

		if date.Format("02.01.2006") == textDate[:10] {
			var schedules []*models.Schedule

			rows.Slice(i, i+8).Each(func(j int, row *goquery.Selection) {
				tds := row.Find("td")

				if j == 0 {
					tds = tds.Slice(2, goquery.ToEnd)
				} else {
					tds = tds.Slice(1, goquery.ToEnd)
				}

				tds.Each(func(q int, td *goquery.Selection) {
					if td.HasClass("nul") {
						return
					}

					schedule := &models.Schedule{
						Date:    date,
						GroupId: groupId,
						Number:  j + 1,
					}

					if tds.Length() != 1 {
						schedule.Subgroup = q + 1
					}

					a := td.Find("a")

					schedule.Subject = a.Eq(0).Text()
					schedule.Cabinet = a.Eq(1).Text()
					schedule.Teacher = a.Eq(2).Text()
					schedule.UpdatedAt = time.Now()

					schedules = append(schedules, schedule)
				})
			})

			if len(schedules) == 0 {
				schedules = append(schedules, &models.Schedule{
					Date:    date,
					GroupId: groupId,
				})

				return schedules, e.ErrNotFoundSchedule
			}

			return schedules, nil
		}
	}

	return nil, e.ErrNotFound
}

func getGroupsFromSite() ([]*models.Group, error) {
	res, err := http.Get("https://nmknf.ru/html/cg.htm")
	if err != nil {
		return nil, err
	}
	defer res.Body.Close()

	if res.StatusCode != 200 {
		return nil, e.ErrStatusCode
	}

	doc, err := goquery.NewDocumentFromReader(res.Body)
	if err != nil {
		return nil, err
	}

	var gs []*models.Group

	doc.Find(".output-table tbody tr").Each(func(i int, tr *goquery.Selection) {
		g := tr.Find("td a")

		if g.Length() == 0 {
			return
		}

		var link string

		href, ok := g.Attr("href")
		if !ok {
			return
		}

		for _, s := range href {
			if unicode.IsDigit(s) {
				link += string(s)
			}
		}

		var linkNumber int

		linkNumber, err = strconv.Atoi(link)
		if err != nil {
			return
		}

		gs = append(gs, &models.Group{
			ID:         i,
			Name:       strings.ToUpper(g.Text()),
			LinkNumber: linkNumber,
		})
	})

	if len(gs) == 0 {
		return nil, e.ErrNotFound
	}

	return gs, nil
}
