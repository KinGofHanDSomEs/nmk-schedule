package service

import (
	"context"
	"sync"
	"time"

	"github.com/kingofhandsomes/nmk-schedule/libs/logger"
	"github.com/kingofhandsomes/nmk-schedule/libs/models"
)

const (
	hoursToScheduleUpdate = 12
	timeoutSelectGroups   = 10 * time.Second
)

var (
	mu     = sync.Mutex{}
	groups = make(map[int]*models.Group)
)

type ScheduleRepository interface {
	InsertSchedule(ctx context.Context, schedules []*models.Schedule) error
	SelectSchedule(ctx context.Context, date time.Time, groupId int) ([]*models.Schedule, error)
	UpdateSchedule(ctx context.Context, schedules []*models.Schedule) error
	InsertGroups(ctx context.Context, groups []*models.Group) error
}

type ScheduleService struct {
	l    logger.LgInterface
	repo ScheduleRepository
}

func MustNew(l logger.LgInterface, repo ScheduleRepository) *ScheduleService {
	s := &ScheduleService{
		l:    l,
		repo: repo,
	}

	ctx, cancel := context.WithTimeout(context.Background(), timeoutSelectGroups)
	defer cancel()

	if err := s.CreateGroups(ctx); err != nil {
		l.Fatal("")
	}

	return s
}
