package rules

import "vitaleng/internal/domain"

// Version du moteur, tracée dans chaque facture
const Version = "0.0.0"

// Moteur de règles : fonction pure, ni I/O ni horloge
type Engine struct {
	ref   Referential
	price Pricer
	rules []Rule
}

func NewEngine(ref Referential, p Pricer, rs ...Rule) *Engine {
	return &Engine{ref: ref, price: p, rules: rs}
}

// Évalue une saisie : violations, consignes, et facture si rien de bloquant
func (e *Engine) Evaluate(in domain.EvaluationInput) domain.Result {
	return domain.Result{}
}
