package rules

import "vitaleng/internal/domain"

// Règle réglementaire unitaire
type Rule interface {
	ID() string       // identifiant stable, ex. "BEN-001"
	Ref() string      // référence réglementaire
	Check(c *Context) // signale violations et consignes via le contexte
}

// Contexte d'évaluation partagé par les règles
type Context struct {
	In  domain.EvaluationInput
	Ref Referential
	res domain.Result
}

// Signale une règle non respectée
func (c *Context) Violate(r Rule, sev domain.Severity, field, msg string) {}

// Émet une consigne de saisie
func (c *Context) Hint(h domain.InputHint) {}
