# phclone

Инициализация проекта:
```shell
go mod init phclone
 # it will make go.mod file which controls reqs

mkdir internal
cd internal
mkdir database
cd database
touch db.go

go get github.com/mattn/go-sqlite3
go get github.com/jmoiron/sqlx

cd ../..
mkdir cmd
mkdir cmd/server
touch cmd/server/main.go


mkdir migrations

go install github.com/pressly/goose/v3/cmd/goose@latest


goose -dir migrations sqlite3 app.db create init sql

goose -dir migrations sqlite3 app.db up

goose -dir migrations sqlite3 app.db down

goose -dir migrations sqlite3 app.db up

```