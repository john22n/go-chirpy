set dotenv-load

migrate-up:
    goose up

migrate-down:
    goose down

psql:
    psql $GOOSE_DBSTRING

gen:
    sqlc generate
