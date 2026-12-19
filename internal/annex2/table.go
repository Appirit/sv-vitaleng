package annex2

import "time"

// Identifiant d'une table de l'annexe II
type TableID string

// Tables utilisées (à compléter selon l'annexe II)
const (
	TableRegimes      TableID = "regimes"
	TableExonerations TableID = "exonerations"
	TableActs         TableID = "acts"
)

// Entrée de table valide sur une période
type Entry struct {
	Code      string
	Label     string
	ValidFrom time.Time
	ValidTo   time.Time         // zéro = sans fin
	Attrs     map[string]string // colonnes propres à la table
}

// Indique si l'entrée s'applique à la date donnée
func (e Entry) ValidAt(d time.Time) bool {
	return !d.Before(e.ValidFrom) && (e.ValidTo.IsZero() || d.Before(e.ValidTo))
}
