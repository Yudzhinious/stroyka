package api

import (
	"context"
	"encoding/json"
	"log/slog"
	"net/http"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
	"github.com/jackc/pgx/v5/pgxpool"
)

type Server struct {
	DB *pgxpool.Pool
}

func (s *Server) Routes() http.Handler {
	r := chi.NewRouter()
	r.Use(middleware.Logger, middleware.Recoverer)

	r.Get("/health", s.health)
	r.Get("/api/nsi/wood", s.woodNSI)
	r.Post("/api/calc/wood/tension", s.woodTension)
	r.Get("/api/history", s.history)
	r.Handle("/*", http.FileServer(http.Dir("web")))
	return r
}

func writeJSON(w http.ResponseWriter, code int, v any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(code)
	json.NewEncoder(w).Encode(v)
}

func (s *Server) health(w http.ResponseWriter, r *http.Request) {
	ctx, cancel := context.WithTimeout(r.Context(), 2*time.Second)
	defer cancel()
	if err := s.DB.Ping(ctx); err != nil {
		slog.Error("db ping", "err", err)
		writeJSON(w, 503, map[string]string{"status": "db unavailable"})
		return
	}
	writeJSON(w, 200, map[string]string{"status": "ok"})
}

func (s *Server) history(w http.ResponseWriter, r *http.Request) {
	rows, err := s.DB.Query(r.Context(),
		`SELECT id, calc_type, input, result, created_at
		   FROM calculations ORDER BY id DESC LIMIT 20`)
	if err != nil {
		slog.Error("history query", "err", err)
		writeJSON(w, 500, map[string]string{"error": "внутренняя ошибка"})
		return
	}
	defer rows.Close()

	type item struct {
		ID        int64           `json:"id"`
		CalcType  string          `json:"calc_type"`
		Input     json.RawMessage `json:"input"`
		Result    json.RawMessage `json:"result"`
		CreatedAt time.Time       `json:"created_at"`
	}
	out := []item{}
	for rows.Next() {
		var it item
		if err := rows.Scan(&it.ID, &it.CalcType, &it.Input, &it.Result, &it.CreatedAt); err != nil {
			slog.Error("history scan", "err", err)
			writeJSON(w, 500, map[string]string{"error": "внутренняя ошибка"})
			return
		}
		out = append(out, it)
	}
	writeJSON(w, 200, out)
}