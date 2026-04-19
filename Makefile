# start services

bot:
	go run services/bot/cmd/main.go --config .env

schedule:


# docker compose commands

up:
	docker compose up -d --build

down:
	docker compose down

restart: down up

start:
	docker compose start

stop:
	docker compose stop


# database migrate

migrate:
	cd ./services/schedule && go run cmd/migrate/main.go --config=../../.env

migrate-down:
	cd ./services/schedule && go run cmd/migrate/main.go --command=down --config=../../.env

migrate-version:
	cd ./services/schedule && go run cmd/migrate/main.go --command=version --config=../../.env


# generate protobuf

proto:
	 cd proto && protoc -I . --go_out . --go_opt=paths=source_relative --go-grpc_out . --go-grpc_opt=paths=source_relative schedule.proto