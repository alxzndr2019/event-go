include .env
export

migrate-up:
	migrate -database "$(DATABASE_URL)?sslmode=disable" -path db/migrations up

migrate-down:
	migrate -database "$(DATABASE_URL)?sslmode=disable" -path db/migrations down 1

migrate-create:
	migrate create -ext sql -dir db/migrations -seq $(name)