package wood

import "errors"

// Входные данные: центральное растяжение, проверка по нормальным напряжениям.
type TensionInput struct {
	N         float64 `json:"n_kn"`          // растягивающая сила, кН
	B         float64 `json:"b_mm"`          // ширина сечения, мм
	H         float64 `json:"h_mm"`          // высота сечения, мм
	Weakening float64 `json:"weakening_mm2"` // площадь ослаблений, мм²
	Ft0k      float64 `json:"ft0k_mpa"`      // хар. прочность на растяжение вдоль волокон, МПа
	Kmod      float64 `json:"kmod"`          // коэффициент условий работы
	GammaM    float64 `json:"gamma_m"`       // частный коэффициент по материалу
}

type Step struct {
	Name    string  `json:"name"`
	Formula string  `json:"formula"`
	Value   float64 `json:"value"`
	Unit    string  `json:"unit"`
}

type Result struct {
	CH    float64 `json:"ch"`    // коэффициент использования = усилие / сопротивление
	OK    bool    `json:"ok"`    // CH <= 1
	Steps []Step  `json:"steps"` // шаги расчёта (потом пойдут в PDF)
}

func (in TensionInput) Validate() error {
	switch {
	case in.N < 0:
		return errors.New("сила N не может быть отрицательной")
	case in.B <= 0 || in.H <= 0:
		return errors.New("размеры сечения должны быть больше нуля")
	case in.Weakening < 0:
		return errors.New("площадь ослаблений не может быть отрицательной")
	case in.Weakening >= in.B*in.H:
		return errors.New("ослабления не могут превышать площадь сечения")
	case in.Ft0k <= 0 || in.Kmod <= 0 || in.GammaM <= 0:
		return errors.New("Ft0k, kmod и gamma_m должны быть больше нуля")
	}
	return nil
}

// Tension: σ_t,0,d = N / A_net ≤ f_t,0,d = kmod * f_t,0,k / γM
func Tension(in TensionInput) (Result, error) {
	if err := in.Validate(); err != nil {
		return Result{}, err
	}
	aNet := in.B*in.H - in.Weakening
	sigma := in.N * 1000 / aNet
	ft0d := in.Kmod * in.Ft0k / in.GammaM
	ch := sigma / ft0d

	return Result{
		CH: ch,
		OK: ch <= 1.0,
		Steps: []Step{
			{"Площадь нетто", "A_net = b·h − A_ослаб", aNet, "мм²"},
			{"Расчётное напряжение", "σ_t,0,d = N / A_net", sigma, "МПа"},
			{"Расчётное сопротивление", "f_t,0,d = k_mod·f_t,0,k / γ_M", ft0d, "МПа"},
			{"Коэффициент использования", "CH = σ_t,0,d / f_t,0,d", ch, "—"},
		},
	}, nil
}