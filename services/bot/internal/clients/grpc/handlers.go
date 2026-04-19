package grpclient

import (
	"context"
	"time"

	"github.com/kingofhandsomes/nmk-schedule/libs/e"
	"github.com/kingofhandsomes/nmk-schedule/libs/models"
	pb "github.com/kingofhandsomes/nmk-schedule/proto"
	"google.golang.org/genproto/googleapis/type/date"
	"google.golang.org/protobuf/types/known/emptypb"
)

func (c *GRPClient) GetSchedule(date time.Time, groupId int) ([]*models.Schedule, error) {
	from := e.Wrap("grpClient.GetSchedule")

	res, err := c.client.GetSchedule(context.Background(), &pb.GetScheduleRequest{
		Date:    timeToProtoDate(date),
		GroupId: int32(groupId),
	})
	if err != nil {
		c.l.Error(from(e.ErrNotFoundSchedule), err)
		return nil, err
	}

	var schedules []*models.Schedule

	for _, s := range res.Schedules {
		schedules = append(schedules, &models.Schedule{
			ID:        s.Id,
			Date:      protoDateToTime(s.Date),
			GroupId:   int(s.GroupId),
			Number:    int(s.Number),
			Subgroup:  int(s.Subgroup),
			Subject:   s.Subject,
			Cabinet:   s.Cabinet,
			Teacher:   s.Teacher,
			UpdatedAt: s.UpdatedAt.AsTime(),
		})
	}

	return schedules, nil
}

func (c *GRPClient) GetGroups() ([]*models.Group, error) {
	from := e.Wrap("grpClient.GetGroups")

	res, err := c.client.GetGroups(context.Background(), &emptypb.Empty{})
	if err != nil {
		c.l.Error(from(e.ErrNotFoundGroups), err)
		return nil, err
	}

	var groups []*models.Group

	for _, g := range res.Groups {
		groups = append(groups, &models.Group{
			ID:   int(g.Id),
			Name: g.Name,
		})
	}

	return groups, nil
}

func protoDateToTime(date *date.Date) time.Time {
	return time.Date(int(date.Year), time.Month(int(date.Month)), int(date.Day), 0, 0, 0, 0, time.Local)
}

func timeToProtoDate(t time.Time) *date.Date {
	y, m, d := t.Date()

	return &date.Date{
		Year:  int32(y),
		Month: int32(m),
		Day:   int32(d),
	}
}
