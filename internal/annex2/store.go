package annex2

import "time"

// Référentiel en mémoire, lecture seule après chargement
type Store struct {
	version string
	tables  map[TableID][]Entry
}

// Recherche un code valide à une date
func (s *Store) Lookup(t TableID, code string, at time.Time) (Entry, bool) {
	return Entry{}, false
}

// Liste les entrées d'une table valides à une date
func (s *Store) List(t TableID, at time.Time) []Entry {
	return nil
}

// Version des référentiels, tracée dans chaque facture
func (s *Store) Version() string {
	return s.version
}
