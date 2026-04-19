package grpcserver

import (
	"context"
	"errors"
	"time"

	"github.com/kingofhandsomes/nmk-schedule/libs/e"
	"github.com/kingofhandsomes/nmk-schedule/proto"
	"google.golang.org/genproto/googleapis/type/date"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
	"google.golang.org/protobuf/types/known/emptypb"
	"google.golang.org/protobuf/types/known/timestamppb"
)

func returnError(err error) error {
	var code codes.Code

	switch {
	case errors.Is(err, e.ErrNotFoundSchedule):
		return nil
	case errors.Is(err, e.ErrInvalidArguments):
		code = codes.InvalidArgument
	case errors.Is(err, e.ErrNotFound):
		code = codes.NotFound
	default:
		code = codes.Internal
	}

	return status.Error(code, err.Error())
}

func (s *ScheduleServer) GetSchedule(
	ctx context.Context,
	req *pb.GetScheduleRequest,
) (*pb.GetScheduleResponse, error) {
	schedules, err := s.service.SelectSchedules(ctx, protoDateToTime(req.GetDate()), int(req.GetGroupId()))

	if err != nil {
		return &pb.GetScheduleResponse{}, returnError(err)
	}

	var res []*pb.Schedule

	for _, sch := range schedules {
		res = append(res, &pb.Schedule{
			Date:      timeToProtoDate(sch.Date),
			GroupId:   int32(sch.GroupId),
			Number:    int32(sch.Number),
			Subgroup:  int32(sch.Subgroup),
			Subject:   sch.Subject,
			Cabinet:   sch.Cabinet,
			Teacher:   sch.Teacher,
			UpdatedAt: timestamppb.New(sch.UpdatedAt),
		})
	}

	return &pb.GetScheduleResponse{
		Schedules: res,
	}, nil
}

func (s *ScheduleServer) GetGroups(
	_ context.Context,
	_ *emptypb.Empty,
) (*pb.GetGroupsResponse, error) {
	groups, err := s.service.SelectGroups()

	if err != nil {
		return &pb.GetGroupsResponse{}, returnError(err)
	}

	var res []*pb.Group

	for _, g := range groups {
		res = append(res, &pb.Group{
			Id:   int32(g.ID),
			Name: g.Name,
		})
	}

	return &pb.GetGroupsResponse{
		Groups: res,
	}, nil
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
