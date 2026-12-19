// Package dico traduit les codes Sesam-Vitale en libellés.
//
// Les dictionnaires proviennent du chapitre 4 « Valeurs des données » du
// dictionnaire des données du poste de travail (GIE SESAM-Vitale,
// PDT-MR-003 v2.5, FSV 1.40.14). Ils sont précalculés dans un fichier JSON,
// chargé par Load avec un chemin relatif au répertoire courant :
// data/<nom de la table>, par exemple Load(DefaultPath). Les programmes
// d'exemple et les tests se placent dans ./testdata du projet.
//
// Le package est une feuille : il ne dépend pas de domain, ce qui permet à
// domain, rules et api de l'utiliser.
package dico

import (
	"encoding/json"
	"fmt"
	"io"
	"os"
	"sort"
	"strings"
)

// DefaultPath est le chemin de la table des dictionnaires, relatif au
// répertoire courant.
const DefaultPath = "data/dictionnaires.json"

// Name identifie un dictionnaire. Utiliser les constantes de names.go.
type Name string

// Dictionary est une table code → libellé.
type Dictionary struct {
	Name    Name
	Title   string // intitulé de la donnée dans le PDF
	Groups  []int  // groupes FSV qui portent la donnée
	Default string // libellé des codes non listés (« Autres cas »), vide sinon

	values map[string]string // codes tels que publiés
	digits map[string]string // codes numériques sans zéros de tête
}

// Label renvoie le libellé du code. Les codes numériques sont comparés sans
// leurs zéros de tête : "1", "01" et "001" désignent la même valeur, car Pyx
// et les cartes ne cadrent pas les codes de la même façon.
func (d *Dictionary) Label(code string) (string, bool) {
	if d == nil {
		return "", false
	}
	code = strings.TrimSpace(code)
	if l, ok := d.values[code]; ok {
		return l, true
	}
	if isDigits(code) {
		if l, ok := d.digits[trimZeros(code)]; ok {
			return l, true
		}
	}
	if d.Default != "" {
		return d.Default, true
	}
	return "", false
}

// Codes renvoie les codes publiés, triés.
func (d *Dictionary) Codes() []string {
	codes := make([]string, 0, len(d.values))
	for c := range d.values {
		codes = append(codes, c)
	}
	sort.Strings(codes)
	return codes
}

// Store regroupe les dictionnaires d'une version.
type Store struct {
	Version string
	Source  string
	dicts   map[Name]*Dictionary
}

// Get renvoie le dictionnaire nommé, nil s'il n'existe pas.
func (s *Store) Get(name Name) *Dictionary { return s.dicts[name] }

// Label traduit un code dans le dictionnaire nommé.
func (s *Store) Label(name Name, code string) (string, bool) {
	return s.dicts[name].Label(code)
}

// LabelInt traduit un code numérique (champ Pyx de type n).
func (s *Store) LabelInt(name Name, code int) (string, bool) {
	return s.dicts[name].Label(fmt.Sprint(code))
}

// Names renvoie les noms des dictionnaires, triés.
func (s *Store) Names() []Name {
	names := make([]Name, 0, len(s.dicts))
	for n := range s.dicts {
		names = append(names, n)
	}
	sort.Slice(names, func(i, j int) bool { return names[i] < names[j] })
	return names
}

type fileJSON struct {
	Version      string              `json:"version"`
	Source       string              `json:"source"`
	Dictionaries map[string]dictJSON `json:"dictionaries"`
}

type dictJSON struct {
	Title   string            `json:"title"`
	Groups  []int             `json:"groups"`
	Default string            `json:"default"`
	Values  map[string]string `json:"values"`
}

// Parse lit un fichier de dictionnaires au format de data/dictionnaires.json.
func Parse(r io.Reader) (*Store, error) {
	var f fileJSON
	dec := json.NewDecoder(r)
	dec.DisallowUnknownFields()
	if err := dec.Decode(&f); err != nil {
		return nil, fmt.Errorf("dico: %w", err)
	}
	s := &Store{Version: f.Version, Source: f.Source, dicts: make(map[Name]*Dictionary, len(f.Dictionaries))}
	for name, dj := range f.Dictionaries {
		d := &Dictionary{
			Name:    Name(name),
			Title:   dj.Title,
			Groups:  dj.Groups,
			Default: dj.Default,
			values:  dj.Values,
			digits:  map[string]string{},
		}
		for code, label := range dj.Values {
			if !isDigits(code) {
				continue
			}
			k := trimZeros(code)
			if prev, dup := d.digits[k]; dup && prev != label {
				return nil, fmt.Errorf("dico: %s: codes %q ambigus une fois les zéros retirés", name, code)
			}
			d.digits[k] = label
		}
		s.dicts[d.Name] = d
	}
	return s, nil
}

// Load lit la table de dictionnaires path, relatif au répertoire courant
// (data/<nom de la table>).
func Load(path string) (*Store, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, fmt.Errorf("dico: %w", err)
	}
	defer f.Close()
	return Parse(f)
}

func isDigits(s string) bool {
	if s == "" {
		return false
	}
	for _, r := range s {
		if r < '0' || r > '9' {
			return false
		}
	}
	return true
}

func trimZeros(s string) string {
	t := strings.TrimLeft(s, "0")
	if t == "" {
		return "0"
	}
	return t
}
