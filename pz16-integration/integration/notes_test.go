package integration

import (
	"bytes"
	"database/sql"
	"encoding/json"
	"example.com/pz16/internal/db"
	"example.com/pz16/internal/httpapi"
	"example.com/pz16/internal/repo"
	"example.com/pz16/internal/service"
	"fmt"
	_ "github.com/jackc/pgx/v5/stdlib"
	"net/http"
	"net/http/httptest"
	"os"
	"testing"
)

func setup(t *testing.T) (*sql.DB, *httptest.Server) {
	t.Helper()
	dsn := os.Getenv("DB_DSN")
	if dsn == "" {
		t.Skip("set DB_DSN for test database")
	}
	c, e := sql.Open("pgx", dsn)
	if e != nil {
		t.Fatal(e)
	}
	t.Cleanup(func() { c.Close() })
	if e = db.Migrate(c); e != nil {
		t.Fatal(e)
	}
	if _, e = c.Exec("TRUNCATE notes RESTART IDENTITY"); e != nil {
		t.Fatal(e)
	}
	t.Cleanup(func() {
		_, e := c.Exec("TRUNCATE notes RESTART IDENTITY")
		if e != nil {
			t.Error(e)
		}
	})
	s := httptest.NewServer(httpapi.API{Service: service.Service{Repo: repo.Repo{DB: c}}}.Router())
	t.Cleanup(s.Close)
	return c, s
}
func request(t *testing.T, method, url, body string, want int) map[string]any {
	t.Helper()
	r, e := http.NewRequest(method, url, bytes.NewBufferString(body))
	if e != nil {
		t.Fatal(e)
	}
	r.Header.Set("Content-Type", "application/json")
	resp, e := http.DefaultClient.Do(r)
	if e != nil {
		t.Fatal(e)
	}
	defer resp.Body.Close()
	if resp.StatusCode != want {
		t.Fatalf("%s %s: got %d want %d", method, url, resp.StatusCode, want)
	}
	if want == 204 {
		return nil
	}
	if resp.Header.Get("Content-Type") != "application/json" {
		t.Fatal("wrong content type")
	}
	var v map[string]any
	if e = json.NewDecoder(resp.Body).Decode(&v); e != nil {
		t.Fatal(e)
	}
	return v
}
func TestCRUD(t *testing.T) {
	c, s := setup(t)
	v := request(t, "POST", s.URL+"/notes", `{"title":"Hello","content":"World"}`, 201)
	id, ok := v["id"].(float64)
	if !ok || id <= 0 || v["title"] != "Hello" {
		t.Fatalf("bad response: %v", v)
	}
	url := fmt.Sprintf("%s/notes/%.0f", s.URL, id)
	v = request(t, "GET", url, "", 200)
	if v["content"] != "World" {
		t.Fatal(v)
	}
	v = request(t, "PUT", url, `{"title":"Edited","content":"New"}`, 200)
	if v["title"] != "Edited" {
		t.Fatal(v)
	}
	var title string
	if e := c.QueryRow("SELECT title FROM notes WHERE id=$1", int64(id)).Scan(&title); e != nil || title != "Edited" {
		t.Fatalf("db title=%s err=%v", title, e)
	}
	request(t, "DELETE", url, "", 204)
	var count int
	if e := c.QueryRow("SELECT count(*) FROM notes WHERE id=$1", int64(id)).Scan(&count); e != nil || count != 0 {
		t.Fatalf("db count=%d err=%v", count, e)
	}
	request(t, "GET", url, "", 404)
}
func TestNotFound(t *testing.T) { _, s := setup(t); request(t, "GET", s.URL+"/notes/999", "", 404) }
func TestBadInput(t *testing.T) {
	_, s := setup(t)
	request(t, "POST", s.URL+"/notes", `{"title":" "}`, 400)
	request(t, "GET", s.URL+"/notes/abc", "", 400)
	request(t, "POST", s.URL+"/notes", `{`, 400)
}
