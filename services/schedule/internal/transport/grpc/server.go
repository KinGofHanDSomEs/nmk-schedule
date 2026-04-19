package grpcserver

import (
	"context"
	"errors"
	"fmt"
	"net"
	"time"

	"github.com/kingofhandsomes/nmk-schedule/libs/e"
	"github.com/kingofhandsomes/nmk-schedule/libs/logger"
	"github.com/kingofhandsomes/nmk-schedule/libs/models"
	"github.com/kingofhandsomes/nmk-schedule/proto"
	"google.golang.org/grpc"
)

type ScheduleService interface {
	SelectSchedules(ctx context.Context, date time.Time, groupId int) ([]*models.Schedule, error)
	SelectGroups() ([]*models.Group, error)
}

type ScheduleServer struct {
	pb.UnimplementedScheduleServiceServer

	l       logger.LgInterface
	service ScheduleService
	timeout time.Duration
	server  *grpc.Server
}

func New(
	l logger.LgInterface,
	service ScheduleService,
	timeout time.Duration,
) *ScheduleServer {
	return &ScheduleServer{
		l:       l,
		service: service,
		timeout: timeout,
	}
}

func (s *ScheduleServer) MustStart(port int) {
	from := e.Wrap("schedule.grpcServer.MustStart")

	serv := grpc.NewServer(
		grpc.ChainUnaryInterceptor(
			s.timeoutInterceptor,
		),
	)

	pb.RegisterScheduleServiceServer(serv, s)

	lc := net.ListenConfig{}
	lis, err := lc.Listen(context.Background(), "tcp", fmt.Sprintf(":%d", port))
	if err != nil {
		s.l.Fatal(from(e.ErrListenGrpcServer), err)
	}

	s.server = serv
	if err = s.server.Serve(lis); err != nil && !errors.Is(err, grpc.ErrServerStopped) {
		s.l.Fatal(from(e.ErrServeGrpcServer), err)
	}
}

func (s *ScheduleServer) GracefulStop() {
	s.server.GracefulStop()
}

func (s *ScheduleServer) Stop() {
	s.server.Stop()
}
