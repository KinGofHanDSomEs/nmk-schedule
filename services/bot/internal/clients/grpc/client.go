package grpclient

import (
	"errors"
	"fmt"

	"github.com/kingofhandsomes/nmk-schedule/libs/e"
	"github.com/kingofhandsomes/nmk-schedule/libs/logger"
	pb "github.com/kingofhandsomes/nmk-schedule/proto"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
)

var ErrCreateNewClient = errors.New("can't create grpc new client")

type GRPClient struct {
	l      logger.LgInterface
	conn   *grpc.ClientConn
	client pb.ScheduleServiceClient
}

func MustNew(l logger.LgInterface, host string, port int) *GRPClient {
	conn, err := grpc.NewClient(
		fmt.Sprintf("%s:%d", host, port),
		grpc.WithTransportCredentials(insecure.NewCredentials()),
	)
	if err != nil {
		l.Fatal(e.Wrap("grpClient.MustNew")(ErrCreateNewClient), err)
	}

	return &GRPClient{
		l:      l,
		conn:   conn,
		client: pb.NewScheduleServiceClient(conn),
	}
}

func (c *GRPClient) Close() {
	c.conn.Close()
}
