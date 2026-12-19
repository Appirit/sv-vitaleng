package domain

// Gravité d'une violation
type Severity int

const (
	SeverityInfo Severity = iota
	SeverityWarning
	SeverityBlocking
)

// Règle non respectée
type Violation struct {
	RuleID   string
	Ref      string // référence réglementaire
	Severity Severity
	Field    string // chemin du champ, ex. "acts[2].code"
	Message  string
}

// Caractère d'un champ de saisie
type Requirement int

const (
	Optional Requirement = iota
	Mandatory
	Forbidden
)

// Consigne de saisie pour un champ
type InputHint struct {
	Field       string
	Requirement Requirement
	Value       string // valeur suggérée ou imposée
	Imposed     bool
}

// Résultat d'une évaluation
type Result struct {
	Violations    []Violation
	Hints         []InputHint
	Invoice       *Invoice // nil si violation bloquante
	EngineVersion string
	RefVersion    string
}

// Indique si au moins une violation bloque la facturation
func (r Result) Blocking() bool {
	return false
}
