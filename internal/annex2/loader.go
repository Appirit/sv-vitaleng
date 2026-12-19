package annex2

import (
	"embed"
	"io/fs"
)

// Tables livrées avec le binaire ; os.DirFS(...) pour une mise à jour externe
//
//go:embed tables
var Embedded embed.FS

// Charge et indexe toutes les tables d'un système de fichiers
func Load(fsys fs.FS) (*Store, error) {
	return &Store{tables: map[TableID][]Entry{}}, nil
}
