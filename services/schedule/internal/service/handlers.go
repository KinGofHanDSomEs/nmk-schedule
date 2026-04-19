package service

import (
	"context"
	"errors"
	"sort"
	"time"

	"github.com/kingofhandsomes/nmk-schedule/libs/e"
	"github.com/kingofhandsomes/nmk-schedule/libs/models"
)

func (s *ScheduleService) SelectSchedules(ctx context.Context, date time.Time, groupId int) ([]*models.Schedule, error) {
	from := e.Wrap("schedule.service.SelectSchedules")

	schedules, err := s.repo.SelectSchedule(ctx, date, groupId)
	if err != nil {
		if errors.Is(err, e.ErrNotFound) {
			g, ok := groups[groupId]
			if !ok {
				s.l.Error(from(e.AddMessage(e.ErrNotFoundGroupLink, "after repository select schedule")))

				return nil, e.ErrInternal
			}

			schedules, err = getScheduleFromSite(date, groupId, g.LinkNumber)
			if err != nil {
				if errors.Is(err, e.ErrNotFoundSchedule) {
					if err = s.repo.InsertSchedule(ctx, schedules); err != nil {
						return []*models.Schedule{}, err
					}

					return schedules, err
				}

				if errors.Is(err, e.ErrNotFound) {
					return nil, err
				}

				s.l.Error(from(e.AddMessage(e.ErrGetScheduleFromSite, "after repository select schedule")), err)
				return nil, e.ErrInternal
			}

			if err = s.repo.InsertSchedule(ctx, schedules); err != nil {
				return []*models.Schedule{}, err
			}

			s.l.Debug(from(nil), "the schedule has been created and added to the database")

			return schedules, nil
		}

		return nil, err
	}

	if time.Now().Sub(schedules[0].UpdatedAt).Hours() >= hoursToScheduleUpdate {
		g, ok := groups[groupId]
		if !ok {
			s.l.Error(from(e.AddMessage(e.ErrNotFoundGroupLink, "after schedule needs to be updated")))
			return nil, e.ErrInternal
		}

		var schedulesFromSite []*models.Schedule

		schedulesFromSite, err = getScheduleFromSite(date, groupId, g.LinkNumber)
		if err != nil {
			if errors.Is(err, e.ErrNotFoundSchedule) {
				if err = s.repo.InsertSchedule(ctx, schedulesFromSite); err != nil {
					return []*models.Schedule{}, err
				}

				return schedulesFromSite, err
			}

			if errors.Is(err, e.ErrNotFound) {
				return schedules, nil
			}

			s.l.Error(from(e.AddMessage(e.ErrGetScheduleFromSite, "after schedule needs to be updated")), err)
			return nil, e.ErrInternal
		}

		if err = s.repo.UpdateSchedule(ctx, schedules); err != nil {
			return nil, err
		}

		s.l.Debug(from(nil), "the schedule has been updated in the database")

		return schedules, nil
	}

	return schedules, nil
}

func (s *ScheduleService) SelectGroups() ([]*models.Group, error) {
	if len(groups) == 0 {
		s.l.Error(e.Wrap("schedule.service.SelectGroups")(e.ErrNotFoundGroups))
		return nil, e.ErrNotFound
	}

	keys := make([]int, 0, len(groups))

	for id := range groups {
		keys = append(keys, id)
	}

	sort.Ints(keys)

	var gs []*models.Group

	for _, id := range keys {
		gs = append(gs, groups[id])
	}

	return gs, nil
}

func (s *ScheduleService) CreateGroups(ctx context.Context) error {
	if len(groups) == 0 {
		from := e.Wrap("schedule.service.InsertGroups")

		gs, err := getGroupsFromSite()
		if err != nil {
			s.l.Error(from(e.ErrNotFoundGroups), err)

			if errors.Is(err, e.ErrNotFound) {
				return err
			}

			return e.ErrInternal
		}

		mu.Lock()
		defer mu.Unlock()

		for _, g := range gs {
			groups[g.ID] = &models.Group{
				ID:         g.ID,
				Name:       g.Name,
				LinkNumber: g.LinkNumber,
			}
		}

		if err = s.repo.InsertGroups(ctx, gs); err != nil {
			return err
		}
	}

	return nil
}
