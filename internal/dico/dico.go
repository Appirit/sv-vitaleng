// Package dico traduit les codes Sesam-Vitale en libellés.
//
// Les dictionnaires proviennent du chapitre 4 « Valeurs des données » du
// dictionnaire des données du poste de travail (GIE SESAM-Vitale,
// PDT-MR-003 v2.5, FSV 1.40.14). Ils sont précalculés dans un fichier JSON,
// chargé par Load avec un chemin relatif au répertoire courant :
// data/<nom de la table>, par exemple Load(DefaultPath). Les programmes
// d'exemple et les tests se placent dans ./testdata du projet.
//
// Chaque dictionnaire est indexé par la donnée qu'il décrit, sous la forme
// « groupe.champ » du chapitre 3 (par exemple "1820.2"). Une même table sert
// souvent plusieurs champs : le premier porte les valeurs, les autres sont des
// alias ("3431.3" → "1820.2"). Un suffixe « /variante » distingue les tables
// d'un même champ qui dépendent du contexte (zone tarifaire selon la
// spécialité, octet d'un champ composite).
//
// Le package est une feuille : il ne dépend pas de domain, ce qui permet à
// domain, rules et api de l'utiliser.
package dico

import (
	"encoding/json"
	"fmt"
	"io"
	"os"
	"regexp"
	"sort"
	"strings"
)

// DefaultPath est le chemin de la table des dictionnaires, relatif au
// répertoire courant.
const DefaultPath = "data/dicoSv.json"

// Name identifie un dictionnaire par sa clé « groupe.champ[/variante] ».
// Utiliser les constantes de names.go ou Key.
type Name string

// Key renvoie la clé du champ field du groupe group, par exemple
// Key(3431, 3) = "3431.3".
func Key(group, field int) Name { return Name(fmt.Sprintf("%d.%d", group, field)) }

var keyRe = regexp.MustCompile(`^[0-9]+\.[0-9]+(/[a-z0-9_]+)?$`)

// Dictionary est une table code → libellé.
type Dictionary struct {
	Name    Name   // clé du champ qui porte les valeurs
	Title   string // intitulé de la donnée dans le PDF
	Aliases []Name // autres champs qui partagent cette table, triés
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

// Store regroupe les dictionnaires de la section pdtData (Version et Source
// sont ceux de cette section) et la description des groupes (pdtGroups).
type Store struct {
	Version string
	Source  string
	dicts   map[Name]*Dictionary // clés principales et alias
	titles  map[Name]string      // intitulés propres aux alias
	errSsv  map[string]string    // code retour SSV (4 chiffres hexa) → diagnostic

	// Section pdtGroups : description des groupes et de leurs champs.
	GroupsVersion string
	GroupsSource  string
	groups        map[int]*Group
}

// Get renvoie le dictionnaire nommé, nil s'il n'existe pas. Pour un alias,
// c'est le dictionnaire du champ qui porte les valeurs.
func (s *Store) Get(name Name) *Dictionary { return s.dicts[name] }

// Title renvoie l'intitulé du champ name : celui de l'alias s'il en a un,
// sinon celui du dictionnaire.
func (s *Store) Title(name Name) string {
	if t, ok := s.titles[name]; ok {
		return t
	}
	if d := s.dicts[name]; d != nil {
		return d.Title
	}
	return ""
}

// Label traduit un code dans le dictionnaire nommé.
func (s *Store) Label(name Name, code string) (string, bool) {
	return s.dicts[name].Label(code)
}

// LabelInt traduit un code numérique (champ Pyx de type n).
func (s *Store) LabelInt(name Name, code int) (string, bool) {
	return s.dicts[name].Label(fmt.Sprint(code))
}

// Names renvoie les clés des dictionnaires (hors alias), triées.
func (s *Store) Names() []Name {
	names := make([]Name, 0, len(s.dicts))
	for n, d := range s.dicts {
		if d.Name == n {
			names = append(names, n)
		}
	}
	sortNames(names)
	return names
}

func sortNames(names []Name) {
	sort.Slice(names, func(i, j int) bool { return names[i] < names[j] })
}

// fileJSON regroupe les sections du fichier, une par document source.
// Ajouter une section : ajouter son champ ici.
type fileJSON struct {
	PdtData   *sectionJSON       `json:"pdtData"`   // PDT-MR-003, chapitre 4
	PdtGroups *groupsSectionJSON `json:"pdtGroups"` // PDT-MR-003, chapitre 3
}

// sectionJSON est la table des champs d'un document source.
type sectionJSON struct {
	Version string              `json:"version"`
	Source  string              `json:"source"`
	ErrSsv  map[string]string   `json:"errSsv"` // SSV-MP-010, annexe A.2
	Champs  map[string]dictJSON `json:"champs"`
}

// errSsvRe valide un code retour SSV : 4 chiffres hexadécimaux majuscules.
// Une plage de codes (« de E001 à E0FF ») est publiée sous son premier code.
var errSsvRe = regexp.MustCompile(`^[0-9A-F]{4}$`)

// ErrSsv renvoie le diagnostic du code retour des Services SESAM-Vitale
// (annexe A.2 du manuel SSV-MP-010). Le code est
// accepté en hexadécimal, avec ou sans préfixe 0x, quelle que soit la casse
// ("C300", "0xc300").
func (s *Store) ErrSsv(code string) (string, bool) {
	c := strings.ToUpper(strings.TrimSpace(code))
	c = strings.TrimPrefix(c, "0X")
	text, ok := s.errSsv[c]
	return text, ok
}

// ErrSsvCode renvoie le diagnostic d'un code retour numérique, tel que les
// fonctions SSV le renvoient (par exemple 0xC300).
func (s *Store) ErrSsvCode(code uint16) (string, bool) {
	return s.ErrSsv(fmt.Sprintf("%04X", code))
}

// dictJSON est soit une table (values), soit un alias vers une table.
type dictJSON struct {
	Title   string            `json:"title"`
	Alias   string            `json:"alias"`
	Default string            `json:"default"`
	Values  map[string]string `json:"values"`
}

// Parse lit un fichier de dictionnaires et de groupes au format de data/dicoSv.json.
func Parse(r io.Reader) (*Store, error) {
	var f fileJSON
	dec := json.NewDecoder(r)
	dec.DisallowUnknownFields()
	if err := dec.Decode(&f); err != nil {
		return nil, fmt.Errorf("dico: %w", err)
	}
	sec := f.PdtData
	if sec == nil {
		return nil, fmt.Errorf("dico: section pdtData absente")
	}
	s := &Store{
		Version: sec.Version,
		Source:  sec.Source,
		dicts:   make(map[Name]*Dictionary, len(sec.Champs)),
		titles:  map[Name]string{},
		errSsv:  make(map[string]string, len(sec.ErrSsv)),
	}
	for code, text := range sec.ErrSsv {
		if !errSsvRe.MatchString(code) {
			return nil, fmt.Errorf("dico: errSsv %q : attendu 4 chiffres hexadécimaux majuscules", code)
		}
		if strings.TrimSpace(text) == "" {
			return nil, fmt.Errorf("dico: errSsv %s : texte vide", code)
		}
		s.errSsv[code] = text
	}
	// Tables d'abord, alias ensuite.
	for key, dj := range sec.Champs {
		if !keyRe.MatchString(key) {
			return nil, fmt.Errorf("dico: clé %q : attendu groupe.champ[/variante]", key)
		}
		if dj.Alias != "" {
			if len(dj.Values) > 0 || dj.Default != "" {
				return nil, fmt.Errorf("dico: %s : un alias ne porte pas de valeurs", key)
			}
			continue
		}
		if len(dj.Values) == 0 {
			return nil, fmt.Errorf("dico: %s : ni valeurs ni alias", key)
		}
		d := &Dictionary{
			Name:    Name(key),
			Title:   dj.Title,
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
				return nil, fmt.Errorf("dico: %s: codes %q ambigus une fois les zéros retirés", key, code)
			}
			d.digits[k] = label
		}
		s.dicts[d.Name] = d
	}
	for key, dj := range sec.Champs {
		if dj.Alias == "" {
			continue
		}
		d, ok := s.dicts[Name(dj.Alias)]
		if !ok || d.Name != Name(dj.Alias) {
			return nil, fmt.Errorf("dico: %s : alias vers %q, qui n'est pas une table", key, dj.Alias)
		}
		s.dicts[Name(key)] = d
		d.Aliases = append(d.Aliases, Name(key))
		if dj.Title != "" {
			s.titles[Name(key)] = dj.Title
		}
	}
	for n, d := range s.dicts {
		if d.Name == n {
			sortNames(d.Aliases)
		}
	}

	gs := f.PdtGroups
	if gs == nil {
		return nil, fmt.Errorf("dico: section pdtGroups absente")
	}
	groups, err := parseGroups(gs)
	if err != nil {
		return nil, err
	}
	s.GroupsVersion, s.GroupsSource, s.groups = gs.Version, gs.Source, groups

	// Chaque dictionnaire doit décrire un champ connu.
	for n := range s.dicts {
		if g, fl := fieldKey(n); s.Field(g, fl) == nil {
			return nil, fmt.Errorf("dico: %s : champ absent de pdtGroups", n)
		}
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
