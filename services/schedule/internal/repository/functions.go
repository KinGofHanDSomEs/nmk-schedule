package repository

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"time"

	"github.com/kingofhandsomes/nmk-schedule/libs/e"
	"github.com/kingofhandsomes/nmk-schedule/libs/models"
	"github.com/redis/go-redis/v9"
)

func getScheduleRedis(ctx context.Context, rds *redis.Client, date time.Time, groupId int) ([]*models.Schedule, error) {
	res, err := rds.Get(ctx, fmt.Sprintf("%s %d", date.Format("2006-01-02"), groupId)).Result()
	if err == nil {
		var schedules []*models.Schedule

		if err = json.Unmarshal([]byte(res), &schedules); err != nil {
			return nil, e.ErrInternal
		}

		return schedules, nil
	} else if !errors.Is(err, redis.Nil) {
		return nil, e.ErrInternal
	}

	return nil, redis.Nil
}

func setScheduleRedis(ctx context.Context, rds *redis.Client, date time.Time, groupId int, schedules []*models.Schedule) error {
	schedulesJson, err := json.Marshal(schedules)
	if err != nil {
		return err
	}

	if err = rds.Set(ctx, fmt.Sprintf("%s %d", date.Format("2006-01-02"), groupId), schedulesJson, redisScheduleExpiration).Err(); err != nil {
		return err
	}

	return nil
}
