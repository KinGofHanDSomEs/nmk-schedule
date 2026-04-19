package grpcserver

import (
	"context"

	"github.com/kingofhandsomes/nmk-schedule/libs/e"
	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

func (s *ScheduleServer) timeoutInterceptor(
	ctx context.Context,
	req any,
	_ *grpc.UnaryServerInfo,
	handler grpc.UnaryHandler,
) (any, error) {
	ctx, cancel := context.WithTimeout(ctx, s.timeout)
	defer cancel()

	ch := make(chan struct {
		resp any
		err  error
	}, 1)

	go func() {
		resp, err := handler(ctx, req)
		ch <- struct {
			resp any
			err  error
		}{resp, err}
	}()

	select {
	case <-ctx.Done():
		s.l.Warn("ScheduleServer.timeoutInterceptor.ctx.Done", e.ErrRequestTimeout)

		return nil, status.Error(codes.DeadlineExceeded, e.ErrRequestTimeout.Error())
	case result := <-ch:
		return result.resp, result.err
	}
}
