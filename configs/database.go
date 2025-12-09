package configs

import (
    "database/sql"
    "log"

    _ "github.com/lib/pq"
)

var DB *sql.DB

func Connect() {
    var err error

    connStr := "host=localhost port=5432 user=postgres password=postgres dbname=tanamgo sslmode=disable"

    DB, err = sql.Open("postgres", connStr)
    if err != nil {
        log.Fatal("Gagal konek DB:", err)
    }

    if err = DB.Ping(); err != nil {
        log.Fatal("DB tidak bisa di-ping:", err)
    }

    log.Println("Berhasil connect ke PostgreSQL!")
}
