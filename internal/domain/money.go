package domain

import "fmt"

// Cents : montant en centimes d'euro (12,34 € -> 1234). Jamais de float.
type Cents int64

// Coef : coefficient multiplié par 100 (1,5 -> 150).
type Coef int64

// CoefOne : coefficient neutre (1,00).
const CoefOne Coef = 100

// MulCoef multiplie un montant par un coefficient, arrondi au centime le plus proche.
func (c Cents) MulCoef(k Coef) Cents {
	return Cents(divRound(int64(c)*int64(k), 100))
}

// Times multiplie un montant par une quantité (calcul exact, sans arrondi).
func (c Cents) Times(q int) Cents {
	return c * Cents(q)
}

// String affiche le montant au format français : "12,34".
func (c Cents) String() string {
	return formatX100(int64(c))
}

// String affiche le coefficient au format français : "1,50".
func (k Coef) String() string {
	return formatX100(int64(k))
}

func formatX100(v int64) string {
	sign := ""
	if v < 0 {
		v, sign = -v, "-"
	}
	return fmt.Sprintf("%s%d,%02d", sign, v/100, v%100)
}

// divRound divise n par d (d > 0) en arrondissant la moitié à l'opposé de zéro.
// Règle d'arrondi unique du calcul : à valider avec le cahier des charges SESAM-Vitale.
func divRound(n, d int64) int64 {
	if n < 0 {
		return -((-n + d/2) / d)
	}
	return (n + d/2) / d
}
