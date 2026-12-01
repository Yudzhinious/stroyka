package wood

import (
	"math"
	"testing"
)

func TestTensionReference1(t *testing.T) {
	in := TensionInput{N: 100, B: 100, H: 200, Weakening: 0, Ft0k: 14, Kmod: 0.8, GammaM: 1.3}
	r, err := Tension(in)
	if err != nil {
		t.Fatal(err)
	}
	if math.Abs(r.CH-0.580357) > 1e-4 {
		t.Errorf("CH = %v, ожидалось 0.580357", r.CH)
	}
	if !r.OK {
		t.Error("ожидалось OK = true")
	}
}

func TestTensionFails(t *testing.T) {
	in := TensionInput{N: 300, B: 100, H: 200, Ft0k: 14, Kmod: 0.8, GammaM: 1.3}
	r, _ := Tension(in)
	if r.OK {
		t.Errorf("при CH=%v должно быть не OK", r.CH)
	}
}

func TestTensionValidation(t *testing.T) {
	if _, err := Tension(TensionInput{N: 10, B: 0, H: 200, Ft0k: 14, Kmod: 0.8, GammaM: 1.3}); err == nil {
		t.Error("ожидалась ошибка валидации")
	}
}