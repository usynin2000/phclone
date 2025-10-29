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

# Write db connection in db.go

cd ../..
mkdir cmd
mkdir cmd/server
touch cmd/server/main.go

# Write db setup in main.go


mkdir migrations

go install github.com/pressly/goose/v3/cmd/goose@latest


goose -dir migrations sqlite3 app.db create init sql

# Fill migration init file with sql Create table commands

goose -dir migrations sqlite3 app.db up

goose -dir migrations sqlite3 app.db down

goose -dir migrations sqlite3 app.db up
```


```shell
# Check app.db, add data by usings sqlite
sqlite> .tables
sqlite> SELECT * FROM products;

sqlite> INSERT INTO products (name, tagline, description, url) VALUES ('Apple', 'Smartphones', 'Think different', 'https://apple.com');

sqlite> SELECT * FROM products;

2|Apple|Smartphones|Think different|https://apple.com|0|2025-10-29 16:03:02
```