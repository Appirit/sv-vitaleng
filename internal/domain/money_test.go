package domain

import "testing"

func TestMulCoef(t *testing.T) {
	tests := []struct {
		name string
		c    Cents
		k    Coef
		want Cents
	}{
		{"coef neutre", 2650, CoefOne, 2650},
		{"exact", 2000, 150, 3000},
		{"moitié vers le haut", 1001, 150, 1502},    // 1501,5 -> 1502
		{"moitié, petit montant", 333, 150, 500},    // 499,5 -> 500
		{"au-dessus de la moitié", 1003, 133, 1334}, // 1333,99 -> 1334
		{"sous la moitié", 1001, 133, 1331},         // 1331,33 -> 1331
		{"négatif, moitié", -333, 150, -500},        // -499,5 -> -500
		{"zéro", 0, 250, 0},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := tt.c.MulCoef(tt.k); got != tt.want {
				t.Errorf("%v x %v = %v, attendu %v", tt.c, tt.k, got, tt.want)
			}
		})
	}
}

func TestTimes(t *testing.T) {
	if got := Cents(2650).Times(3); got != 7950 {
		t.Errorf("got %v, attendu 79,50", got)
	}
}

func TestString(t *testing.T) {
	tests := []struct {
		v    interface{ String() string }
		want string
	}{
		{Cents(1234), "12,34"},
		{Cents(5), "0,05"},
		{Cents(0), "0,00"},
		{Cents(-1234), "-12,34"},
		{Cents(-5), "-0,05"},
		{Coef(150), "1,50"},
		{CoefOne, "1,00"},
	}
	for _, tt := range tests {
		if got := tt.v.String(); got != tt.want {
			t.Errorf("String() = %q, attendu %q", got, tt.want)
		}
	}
}
