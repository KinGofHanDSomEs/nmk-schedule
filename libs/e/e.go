package e

import (
	"errors"
	"fmt"
)

var ( // errors for grpc
	ErrInvalidArguments = errors.New("invalid arguments")
	ErrNotFound         = errors.New("not found")
	ErrNotFoundSchedule = errors.New("schedule not found")
	ErrInternal         = errors.New("error inside the server")
)

var ( // errors for logs
	ErrCreateSqlQuery      = errors.New("can't create SQL query")
	ErrStartTransaction    = errors.New("can't start transaction")
	ErrExecutionSql        = errors.New("can't execution SQL query")
	ErrRowsAffected        = errors.New("zero affected rows after SQL execution")
	ErrTransactionCommit   = errors.New("transaction capture error")
	ErrSetRedis            = errors.New("error set data in Redis")
	ErrGetRedis            = errors.New("error get data from Redis")
	ErrScanRow             = errors.New("error during row scanning")
	ErrNotFoundGroups      = errors.New("groups not found")
	ErrNotFoundGroupLink   = errors.New("group link number not found")
	ErrGetScheduleFromSite = errors.New("get schedule from site error")
	ErrStatusCode          = errors.New("invalid status code (not 200)")
	ErrSelectGroups        = errors.New("can't select groups")
	ErrListenGrpcServer    = errors.New("can't listen grpc server")
	ErrServeGrpcServer     = errors.New("can't serve grpc server")
	ErrRequestTimeout      = errors.New("request timeout")

	ErrRequestCallback = errors.New("can't request callback")
	ErrSendMessage     = errors.New("can't send message")
	ErrGetUserState    = errors.New("couldn't turn the status into a string")
)

func Wrap(from string) func(error) string {
	return func(err error) string {
		if err == nil {
			return from
		}

		return fmt.Sprintf("%s: %s", from, err)
	}
}

func AddMessage(err error, msg string) error {
	if err == nil {
		return fmt.Errorf(msg)
	}

	return fmt.Errorf("%s: %s", err, msg)
}

func WrapErr(msg string, err error) error {
	return fmt.Errorf("%s: %w", msg, err)
}

func WrapIfErr(msg string, err error) error {
	if err == nil {
		return nil
	}

	return WrapErr(msg, err)
}
