package main

import (
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	_ "github.com/jackc/pgx/v5/stdlib"
	"log"
	"net/http"
	"os"
	"strconv"
	"strings"
	"time"
)

func main() {
	dsn := os.Getenv("DATABASE_URL")
	if dsn == "" {
		log.Fatal("set DATABASE_URL")
	}
	db, e := sql.Open("pgx", dsn)
	if e != nil {
		log.Fatal(e)
	}
	defer db.Close()
	max := 20
	if v, e := strconv.Atoi(os.Getenv("MAX_OPEN_CONNS")); e == nil && v > 0 {
		max = v
	}
	db.SetMaxOpenConns(max)
	idle := 10
	if idle > max {
		idle = max
	}
	db.SetMaxIdleConns(idle)
	db.SetConnMaxLifetime(30 * time.Minute)
	db.SetConnMaxIdleTime(5 * time.Minute)
	if e = db.Ping(); e != nil {
		log.Fatal(e)
	}
	// Prepared statement и транзакция: проверочный INSERT фиксируется одной транзакцией.
	tx, e := db.BeginTx(context.Background(), &sql.TxOptions{Isolation: sql.LevelReadCommitted})
	if e != nil {
		log.Fatal(e)
	}
	stmt, e := tx.Prepare("INSERT INTO notes(title,content,created_at) VALUES($1,$2,'2023-01-01 00:00:00+00') RETURNING id")
	if e != nil {
		log.Fatal(e)
	}
	var id int64
	if e = stmt.QueryRow("prepared example", "transaction example").Scan(&id); e != nil {
		tx.Rollback()
		log.Fatal(e)
	}
	stmt.Close()
	if e = tx.Commit(); e != nil {
		log.Fatal(e)
	}
	http.HandleFunc("/notes", func(w http.ResponseWriter, r *http.Request) {
		q := `SELECT id,title,content,created_at FROM notes ORDER BY created_at DESC,id DESC OFFSET 80000 LIMIT 20`
		if r.URL.Query().Get("mode") == "keyset" {
			q = `SELECT id,title,content,created_at FROM notes WHERE (created_at,id) < (TIMESTAMPTZ '2024-01-01 05:33:21+00',20001) ORDER BY created_at DESC,id DESC LIMIT 20`
		}
		rows, e := db.QueryContext(r.Context(), q)
		if e != nil {
			http.Error(w, e.Error(), 500)
			return
		}
		defer rows.Close()
		out := []map[string]any{}
		for rows.Next() {
			var id int64
			var title, content string
			var created time.Time
			if e = rows.Scan(&id, &title, &content, &created); e != nil {
				http.Error(w, e.Error(), 500)
				return
			}
			out = append(out, map[string]any{"id": id, "title": title, "content": content, "created_at": created})
		}
		if e = rows.Err(); e != nil {
			http.Error(w, e.Error(), 500)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(out)
	})
	http.HandleFunc("/lookup", func(w http.ResponseWriter, r *http.Request) {
		ids := []int64{1, 2, 3, 4, 5, 6, 7, 8, 9, 10}
		out := []string{}
		if r.URL.Query().Get("mode") == "batch" {
			rows, e := db.QueryContext(r.Context(), "SELECT title FROM notes WHERE id = ANY($1)", ids)
			if e != nil {
				http.Error(w, e.Error(), 500)
				return
			}
			defer rows.Close()
			for rows.Next() {
				var t string
				if e = rows.Scan(&t); e != nil {
					http.Error(w, e.Error(), 500)
					return
				}
				out = append(out, t)
			}
			if e = rows.Err(); e != nil {
				http.Error(w, e.Error(), 500)
				return
			}
		} else {
			for _, id := range ids {
				var t string
				if e := db.QueryRowContext(r.Context(), "SELECT title FROM notes WHERE id=$1", id).Scan(&t); e != nil {
					http.Error(w, e.Error(), 500)
					return
				}
				out = append(out, t)
			}
		}
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(out)
	})
	http.HandleFunc("/pool", func(w http.ResponseWriter, r *http.Request) { json.NewEncoder(w).Encode(db.Stats()) })
	addr := os.Getenv("APP_ADDR")
	if strings.TrimSpace(addr) == "" {
		addr = ":8085"
	}
	fmt.Println("listening on", addr, "max connections", max)
	log.Fatal(http.ListenAndServe(addr, nil))
}
