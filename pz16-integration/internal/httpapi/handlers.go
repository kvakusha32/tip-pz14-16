package httpapi

import (
	"database/sql"
	"encoding/json"
	"errors"
	"example.com/pz16/internal/service"
	"net/http"
	"strconv"
)

type API struct{ Service service.Service }

func reply(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v)
}
func fail(w http.ResponseWriter, err error) {
	status := 500
	if errors.Is(err, sql.ErrNoRows) {
		status = 404
	}
	if errors.Is(err, service.ErrInvalid) {
		status = 400
	}
	reply(w, status, map[string]string{"error": http.StatusText(status)})
}
func (a API) Router() http.Handler {
	m := http.NewServeMux()
	m.HandleFunc("POST /notes", func(w http.ResponseWriter, r *http.Request) {
		var x struct {
			Title   string `json:"title"`
			Content string `json:"content"`
		}
		if json.NewDecoder(r.Body).Decode(&x) != nil {
			reply(w, 400, map[string]string{"error": "bad json"})
			return
		}
		n, e := a.Service.Create(r.Context(), x.Title, x.Content)
		if e != nil {
			fail(w, e)
			return
		}
		reply(w, 201, n)
	})
	m.HandleFunc("GET /notes", func(w http.ResponseWriter, r *http.Request) {
		n, e := a.Service.Repo.List(r.Context())
		if e != nil {
			fail(w, e)
			return
		}
		reply(w, 200, n)
	})
	m.HandleFunc("GET /notes/{id}", func(w http.ResponseWriter, r *http.Request) {
		id, e := strconv.ParseInt(r.PathValue("id"), 10, 64)
		if e != nil || id < 1 {
			reply(w, 400, map[string]string{"error": "invalid id"})
			return
		}
		n, e := a.Service.Repo.Get(r.Context(), id)
		if e != nil {
			fail(w, e)
			return
		}
		reply(w, 200, n)
	})
	m.HandleFunc("PUT /notes/{id}", func(w http.ResponseWriter, r *http.Request) {
		id, e := strconv.ParseInt(r.PathValue("id"), 10, 64)
		if e != nil || id < 1 {
			reply(w, 400, map[string]string{"error": "invalid id"})
			return
		}
		var x struct {
			Title   string `json:"title"`
			Content string `json:"content"`
		}
		if json.NewDecoder(r.Body).Decode(&x) != nil {
			reply(w, 400, map[string]string{"error": "bad json"})
			return
		}
		n, e := a.Service.Update(r.Context(), id, x.Title, x.Content)
		if e != nil {
			fail(w, e)
			return
		}
		reply(w, 200, n)
	})
	m.HandleFunc("DELETE /notes/{id}", func(w http.ResponseWriter, r *http.Request) {
		id, e := strconv.ParseInt(r.PathValue("id"), 10, 64)
		if e != nil || id < 1 {
			reply(w, 400, map[string]string{"error": "invalid id"})
			return
		}
		ok, e := a.Service.Repo.Delete(r.Context(), id)
		if e != nil {
			fail(w, e)
			return
		}
		if !ok {
			reply(w, 404, map[string]string{"error": "not found"})
			return
		}
		w.WriteHeader(204)
	})
	return m
}
