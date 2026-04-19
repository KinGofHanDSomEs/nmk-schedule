package repository

import (
	"context"
	"errors"
	"time"

	"github.com/Masterminds/squirrel"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/kingofhandsomes/nmk-schedule/libs/e"
	"github.com/kingofhandsomes/nmk-schedule/libs/models"
	"github.com/redis/go-redis/v9"
)

func (r *ScheduleRepository) InsertSchedule(ctx context.Context, schedules []*models.Schedule) (err error) {
	from := e.Wrap("schedule.repository.CreateSchedule")

	builder := r.builder.Insert("schedule").Columns("date", "group_id", "number", "subgroup", "subject", "cabinet", "teacher", "updated_at")

	for _, schedule := range schedules {
		builder = builder.Values(schedule.Date.Format("2006-01-02"), schedule.GroupId, schedule.Number, schedule.Subgroup, schedule.Subject, schedule.Cabinet, schedule.Teacher, schedule.UpdatedAt)
	}

	query, args, err := builder.ToSql()
	if err != nil {
		r.l.Error(from(e.ErrCreateSqlQuery), err)
		return e.ErrInternal
	}

	tx, err := r.pool.BeginTx(ctx, pgx.TxOptions{})
	if err != nil {
		r.l.Error(from(e.ErrStartTransaction), err)
		return e.ErrInternal
	}
	defer tx.Rollback(ctx)

	res, err := r.pool.Exec(ctx, query, args...)
	if err != nil {
		r.l.Error(from(e.ErrExecutionSql), err)
		return e.ErrInternal
	}

	if res.RowsAffected() == 0 {
		r.l.Error(from(e.ErrRowsAffected))
		return e.ErrInternal
	}

	if err = tx.Commit(ctx); err != nil {
		r.l.Error(from(e.ErrTransactionCommit), err)
		return e.ErrInternal
	}

	if err = setScheduleRedis(ctx, r.redis, schedules[0].Date, schedules[0].GroupId, schedules); err != nil {
		r.l.Error(from(e.ErrSetRedis), err)
		return e.ErrInternal
	}

	return nil
}

func (r *ScheduleRepository) SelectSchedule(ctx context.Context, date time.Time, groupId int) ([]*models.Schedule, error) {
	from := e.Wrap("schedule.repository.SelectSchedule")

	schedules, err := getScheduleRedis(ctx, r.redis, date, groupId)
	if err == nil {
		if err = setScheduleRedis(ctx, r.redis, date, groupId, schedules); err != nil {
			r.l.Error(from(e.AddMessage(e.ErrSetRedis, "after get data from Redis")), err)
			return nil, e.ErrInternal
		}

		r.l.Debug(from(nil), "schedule was received by Redis")

		return schedules, nil
	} else if !errors.Is(err, redis.Nil) {
		r.l.Error(from(e.ErrGetRedis), err)
		return nil, e.ErrInternal
	}

	query, args, err := r.builder.
		Select("date", "group_id", "number", "subgroup", "subject", "cabinet", "teacher", "updated_at").
		From("schedule").
		OrderBy("number ASC", "subgroup ASC").
		Where(squirrel.Eq{
			"date":     date.Format("2006-01-02"),
			"group_id": groupId,
		}).ToSql()

	if err != nil {
		r.l.Error(from(e.ErrCreateSqlQuery), err)
		return nil, e.ErrInternal
	}

	rows, err := r.pool.Query(ctx, query, args...)
	if err != nil {
		r.l.Error(from(e.ErrExecutionSql), err)
		return nil, e.ErrInternal
	}

	for rows.Next() {
		var schedule models.Schedule

		if err = rows.Scan(
			&schedule.Date,
			&schedule.GroupId,
			&schedule.Number,
			&schedule.Subgroup,
			&schedule.Subject,
			&schedule.Cabinet,
			&schedule.Teacher,
			&schedule.UpdatedAt,
		); err != nil {
			r.l.Error(from(e.ErrScanRow), err)
			return nil, e.ErrInternal
		}

		schedules = append(schedules, &schedule)
	}

	if len(schedules) == 0 {
		r.l.Debug(from(e.ErrNotFoundSchedule))

		return nil, e.ErrNotFound
	}

	if err = setScheduleRedis(ctx, r.redis, date, groupId, schedules); err != nil {
		r.l.Error(from(e.ErrSetRedis), err)
		return nil, e.ErrInternal
	}

	r.l.Debug(from(nil), "schedule was received by Database")

	return schedules, nil
}

func (r *ScheduleRepository) UpdateSchedule(ctx context.Context, schedules []*models.Schedule) error {
	from := e.Wrap("schedule.repository.UpdateSchedule")

	tx, err := r.pool.BeginTx(ctx, pgx.TxOptions{})
	if err != nil {
		r.l.Error(from(e.ErrStartTransaction), err)
		return e.ErrInternal
	}
	defer tx.Rollback(ctx)

	query, args, err := r.builder.Delete("schedule").
		Where(squirrel.Eq{
			"date":     schedules[0].Date.Format("2006-01-02"),
			"group_id": schedules[0].GroupId,
		}).ToSql()

	if err != nil {
		r.l.Error(from(e.AddMessage(e.ErrCreateSqlQuery, "to delete a schedule")), err)
		return e.ErrInternal
	}

	_, err = tx.Exec(ctx, query, args...)
	if err != nil {
		r.l.Error(from(e.AddMessage(e.ErrExecutionSql, "to delete a schedule")), err)
		return e.ErrInternal
	}

	builder := r.builder.Insert("schedule").Columns("date", "group_id", "number", "subgroup", "subject", "cabinet", "teacher", "updated_at")

	for _, schedule := range schedules {
		builder = builder.Values(schedule.Date.Format("2006-01-02"), schedule.GroupId, schedule.Number, schedule.Subgroup, schedule.Subject, schedule.Cabinet, schedule.Teacher, schedule.UpdatedAt)
	}

	query, args, err = builder.ToSql()
	if err != nil {
		r.l.Error(from(e.AddMessage(e.ErrCreateSqlQuery, "to insert a schedule")), err)
		return e.ErrInternal
	}

	res, err := r.pool.Exec(ctx, query, args...)
	if err != nil {
		r.l.Error(from(e.AddMessage(e.ErrExecutionSql, "to insert a schedule")), err)
		return e.ErrInternal
	}

	if res.RowsAffected() == 0 {
		r.l.Warn(from(e.ErrRowsAffected))
		return e.ErrInternal
	}

	if err = tx.Commit(ctx); err != nil {
		r.l.Error(from(e.ErrTransactionCommit), err)
		return e.ErrInternal
	}

	if err = setScheduleRedis(ctx, r.redis, schedules[0].Date, schedules[0].GroupId, schedules); err != nil {
		r.l.Error(from(e.ErrSetRedis), err)
		return e.ErrInternal
	}

	return nil
}

func (r *ScheduleRepository) InsertGroups(ctx context.Context, groups []*models.Group) error {
	from := e.Wrap("schedule.repository.InsertGroups")

	builder := r.builder.Insert("groups").Columns("name")

	for _, g := range groups {
		builder = builder.Values(g.Name)
	}

	query, args, err := builder.ToSql()
	if err != nil {
		r.l.Error(from(e.ErrCreateSqlQuery), err)
		return e.ErrInternal
	}

	tx, err := r.pool.BeginTx(ctx, pgx.TxOptions{})
	if err != nil {
		r.l.Error(from(e.ErrStartTransaction), err)
		return e.ErrInternal
	}
	defer tx.Rollback(ctx)

	res, err := r.pool.Exec(ctx, query, args...)
	if err != nil {
		var pgErr *pgconn.PgError

		if errors.As(err, &pgErr) && pgErr.Code == "23505" {
			return nil
		}

		r.l.Error(from(e.ErrExecutionSql), err)
		return e.ErrInternal
	}

	if res.RowsAffected() == 0 {
		r.l.Error(from(e.ErrRowsAffected))
		return e.ErrInternal
	}

	if err = tx.Commit(ctx); err != nil {
		r.l.Error(from(e.ErrTransactionCommit), err)
		return e.ErrInternal
	}

	return nil
}
