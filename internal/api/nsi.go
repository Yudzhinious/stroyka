package api

import (
	"encoding/json"
	"errors"
	"log/slog"
	"net/http"

	"stroycalc/internal/calc/wood"

	"github.com/jackc/pgx/v5"
)

type woodMaterial struct {
	Code   string  `json:"code"`
	Name   string  `json:"name"`
	Ft0k   float64 `json:"ft0k_mpa"`
	GammaM float64 `json:"gamma_m"`
}

type woodKmod struct {
	ServiceClass     int     `json:"service_class"`
	LoadDuration     string  `json:"load_duration"`
	LoadDurationName string  `json:"load_duration_name"`
	Kmod             float64 `json:"kmod"`
}

// decodeJSON ограничивает размер тела запроса и запрещает неизвестные поля.
func decodeJSON(w http.ResponseWriter, r *http.Request, v any) error {
	dec := json.NewDecoder(http.MaxBytesReader(w, r.Body, 1<<20))
	dec.DisallowUnknownFields()
	return dec.Decode(v)
}

// GET /api/nsi/wood — справочники для выпадающих списков
func (s *Server) woodNSI(w http.ResponseWriter, r *http.Request) {
	materials := []woodMaterial{}
	rows, err := s.DB.Query(r.Context(),
		`SELECT code, name, ft0k_mpa::float8, gamma_m::float8
		   FROM wood_materials ORDER BY sort_order`)
	if err != nil {
		slog.Error("nsi materials", "err", err)
		writeJSON(w, 500, map[string]string{"error": "внутренняя ошибка"})
		return
	}
	for rows.Next() {
		var m woodMaterial
		if err := rows.Scan(&m.Code, &m.Name, &m.Ft0k, &m.GammaM); err != nil {
			rows.Close()
			slog.Error("nsi materials scan", "err", err)
			writeJSON(w, 500, map[string]string{"error": "внутренняя ошибка"})
			return
		}
		materials = append(materials, m)
	}
	rows.Close()

	kmods := []woodKmod{}
	rows, err = s.DB.Query(r.Context(),
		`SELECT service_class, load_duration, load_duration_name, kmod::float8
		   FROM wood_kmod ORDER BY service_class, sort_order`)
	if err != nil {
		slog.Error("nsi kmod", "err", err)
		writeJSON(w, 500, map[string]string{"error": "внутренняя ошибка"})
		return
	}
	for rows.Next() {
		var k woodKmod
		if err := rows.Scan(&k.ServiceClass, &k.LoadDuration, &k.LoadDurationName, &k.Kmod); err != nil {
			rows.Close()
			slog.Error("nsi kmod scan", "err", err)
			writeJSON(w, 500, map[string]string{"error": "внутренняя ошибка"})
			return
		}
		kmods = append(kmods, k)
	}
	rows.Close()

	writeJSON(w, 200, map[string]any{"materials": materials, "kmod": kmods})
}

// Запрос от клиента: вместо чисел коэффициентов — коды из справочников.
type woodTensionRequest struct {
	N            float64 `json:"n_kn"`
	B            float64 `json:"b_mm"`
	H            float64 `json:"h_mm"`
	Weakening    float64 `json:"weakening_mm2"`
	Material     string  `json:"material"`
	ServiceClass int     `json:"service_class"`
	LoadDuration string  `json:"load_duration"`
}

// POST /api/calc/wood/tension
func (s *Server) woodTension(w http.ResponseWriter, r *http.Request) {
	var req woodTensionRequest
	if err := decodeJSON(w, r, &req); err != nil {
		writeJSON(w, 400, map[string]string{"error": "некорректный формат данных"})
		return
	}

	// Коэффициенты берём из справочников на сервере
	var ft0k, gammaM, kmod float64
	err := s.DB.QueryRow(r.Context(),
		`SELECT ft0k_mpa::float8, gamma_m::float8 FROM wood_materials WHERE code = $1`,
		req.Material).Scan(&ft0k, &gammaM)
	if errors.Is(err, pgx.ErrNoRows) {
		writeJSON(w, 422, map[string]string{"error": "выбран неизвестный класс древесины"})
		return
	} else if err != nil {
		slog.Error("lookup material", "err", err)
		writeJSON(w, 500, map[string]string{"error": "внутренняя ошибка"})
		return
	}
	err = s.DB.QueryRow(r.Context(),
		`SELECT kmod::float8 FROM wood_kmod WHERE service_class = $1 AND load_duration = $2`,
		req.ServiceClass, req.LoadDuration).Scan(&kmod)
	if errors.Is(err, pgx.ErrNoRows) {
		writeJSON(w, 422, map[string]string{"error": "выбрано неизвестное сочетание класса эксплуатации и длительности нагрузки"})
		return
	} else if err != nil {
		slog.Error("lookup kmod", "err", err)
		writeJSON(w, 500, map[string]string{"error": "внутренняя ошибка"})
		return
	}

	in := wood.TensionInput{
		N: req.N, B: req.B, H: req.H, Weakening: req.Weakening,
		Ft0k: ft0k, Kmod: kmod, GammaM: gammaM,
	}
	res, err := wood.Tension(in) // серверная валидация внутри
	if err != nil {
		writeJSON(w, 422, map[string]string{"error": err.Error()})
		return
	}

	// В историю пишем уже подставленные числа: расчёт можно будет воспроизвести,
	// даже если справочник потом изменится.
	saved := true
	inJSON, _ := json.Marshal(in)
	resJSON, _ := json.Marshal(res)
	_, err = s.DB.Exec(r.Context(),
		`INSERT INTO calculations (calc_type, input, result) VALUES ($1, $2, $3)`,
		"wood.tension", inJSON, resJSON)
	if err != nil {
		slog.Error("save calculation", "err", err)
		saved = false
	}
	writeJSON(w, 200, map[string]any{"result": res, "saved": saved})
}