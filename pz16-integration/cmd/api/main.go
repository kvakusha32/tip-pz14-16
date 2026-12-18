package main

import (
	"database/sql"
	"example.com/pz16/internal/db"
	"example.com/pz16/internal/httpapi"
	"example.com/pz16/internal/repo"
	"example.com/pz16/internal/service"
	_ "github.com/jackc/pgx/v5/stdlib"
	"log"
	"net/http"
	"os"
)

func main() {
	dsn := os.Getenv("DB_DSN")
	if dsn == "" {
		log.Fatal("set DB_DSN")
	}
	conn, err := sql.Open("pgx", dsn)
	if err != nil {
		log.Fatal(err)
	}
	defer conn.Close()
	if err = db.Migrate(conn); err != nil {
		log.Fatal(err)
	}
	a := httpapi.API{Service: service.Service{Repo: repo.Repo{DB: conn}}}
	log.Println("listening on :8084")
	log.Fatal(http.ListenAndServe(":8084", a.Router()))
}
