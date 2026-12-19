package dico

import (
	"bytes"
	"encoding/json"
	"fmt"
	"regexp"
	"sort"
	"strconv"
	"strings"
)

// Description des groupes : chapitre 3 « Description des groupes » du
// PDT-MR-003, section pdtGroups du fichier JSON.
//
// Format d'un champ : "n": ["intitulé", "min max type renseignement"], par
// exemple "1": ["Type de carte Vitale", "1 1 CA O"]. max vaut "~" pour une
// taille non bornée ; renseignement vaut O (obligatoire) ou F (facultatif).
//
// Les champs répétés N fois ont une clé « a+bn » : le n-ième exemplaire
// (n ≥ 1) occupe le champ a + b×n. Par exemple, au groupe 61, "2+4n" désigne
// les champs 6, 10, 14… N est donné par un autre champ du groupe.

// Types de champ (PDF §2.1).
const (
	TypeCA = "CA" // chaîne alphanumérique
	TypeCE = "CE" // chaîne de caractères étendus
	TypeCN = "CN" // chaîne numérique
	TypeCD = "CD" // date AAAAMMJJHHMN
	TypeCB = "CB" // binaire
)

// Unbounded est la taille maximale d'un champ non borné ("~").
const Unbounded = -1

// Field décrit un champ d'un groupe.
type Field struct {
	Key      string // numéro du champ, ou motif « a+bn » d'un champ répété
	Title    string
	Min, Max int // tailles ; Max vaut Unbounded si non borné
	Type     string
	Required bool
}

// Group décrit un groupe et ses champs.
type Group struct {
	Number int
	Title  string
	fields map[string]*Field
	repeat []repeated // champs « a+bn »
	keys   []string   // ordre de publication
}

type repeated struct {
	a, b  int
	field *Field
}

// Field renvoie la description du champ n, y compris pour un exemplaire d'un
// champ répété ; nil si le champ n'existe pas.
func (g *Group) Field(n int) *Field {
	if g == nil {
		return nil
	}
	if f, ok := g.fields[strconv.Itoa(n)]; ok {
		return f
	}
	for _, r := range g.repeat {
		if n > r.a && (n-r.a)%r.b == 0 {
			return r.field
		}
	}
	return nil
}

// Fields renvoie les champs dans l'ordre du PDF.
func (g *Group) Fields() []*Field {
	out := make([]*Field, 0, len(g.keys))
	for _, k := range g.keys {
		out = append(out, g.fields[k])
	}
	return out
}

// Group renvoie la description du groupe number, nil s'il n'existe pas.
func (s *Store) Group(number int) *Group { return s.groups[number] }

// Field renvoie la description du champ field du groupe group, nil si l'un
// ou l'autre n'existe pas.
func (s *Store) Field(group, field int) *Field { return s.groups[group].Field(field) }

// GroupNumbers renvoie les numéros des groupes, triés.
func (s *Store) GroupNumbers() []int {
	nums := make([]int, 0, len(s.groups))
	for n := range s.groups {
		nums = append(nums, n)
	}
	sort.Ints(nums)
	return nums
}

// groupsSectionJSON est la section pdtGroups.
type groupsSectionJSON struct {
	Version string               `json:"version"`
	Source  string               `json:"source"`
	Groups  map[string]groupJSON `json:"groups"`
}

type groupJSON struct {
	Title  string        `json:"title"`
	Fields orderedFields `json:"fields"`
}

var (
	formatRe = regexp.MustCompile(`^([0-9]+) ([0-9]+|~) (CA|CE|CN|CD|CB) ([OF])$`)
	repeatRe = regexp.MustCompile(`^([0-9]+)\+([0-9]*)n$`)
)

func parseGroups(sec *groupsSectionJSON) (map[int]*Group, error) {
	groups := make(map[int]*Group, len(sec.Groups))
	for num, gj := range sec.Groups {
		n, err := strconv.Atoi(num)
		if err != nil || n <= 0 {
			return nil, fmt.Errorf("dico: groupe %q : numéro invalide", num)
		}
		g := &Group{Number: n, Title: gj.Title, fields: map[string]*Field{}}
		for _, kv := range gj.Fields {
			f, err := parseField(kv.key, kv.value)
			if err != nil {
				return nil, fmt.Errorf("dico: groupe %d : %w", n, err)
			}
			if _, dup := g.fields[kv.key]; dup {
				return nil, fmt.Errorf("dico: groupe %d : champ %q en double", n, kv.key)
			}
			g.fields[kv.key] = f
			g.keys = append(g.keys, kv.key)
			if m := repeatRe.FindStringSubmatch(kv.key); m != nil {
				a, _ := strconv.Atoi(m[1])
				b := 1
				if m[2] != "" {
					b, _ = strconv.Atoi(m[2])
				}
				g.repeat = append(g.repeat, repeated{a: a, b: b, field: f})
			}
		}
		if len(g.keys) == 0 {
			return nil, fmt.Errorf("dico: groupe %d sans champ", n)
		}
		groups[n] = g
	}
	return groups, nil
}

func parseField(key string, v []string) (*Field, error) {
	if !repeatRe.MatchString(key) {
		if n, err := strconv.Atoi(key); err != nil || n <= 0 {
			return nil, fmt.Errorf("champ %q : attendu un numéro ou a+bn", key)
		}
	}
	if len(v) != 2 {
		return nil, fmt.Errorf("champ %s : attendu [intitulé, format]", key)
	}
	m := formatRe.FindStringSubmatch(v[1])
	if m == nil {
		return nil, fmt.Errorf("champ %s : format %q, attendu « min max type O|F »", key, v[1])
	}
	f := &Field{Key: key, Title: v[0], Type: m[3], Required: m[4] == "O"}
	f.Min, _ = strconv.Atoi(m[1])
	f.Max = Unbounded
	if m[2] != "~" {
		f.Max, _ = strconv.Atoi(m[2])
		if f.Max < f.Min {
			return nil, fmt.Errorf("champ %s : max < min", key)
		}
	}
	if f.Type == TypeCD && (f.Min != 12 || f.Max != 12) {
		return nil, fmt.Errorf("champ %s : un champ CD fait 12 caractères", key)
	}
	return f, nil
}

// fieldKey extrait groupe et champ d'une clé « groupe.champ[/variante] ».
func fieldKey(name Name) (group, field int) {
	k, _, _ := strings.Cut(string(name), "/")
	g, f, _ := strings.Cut(k, ".")
	group, _ = strconv.Atoi(g)
	field, _ = strconv.Atoi(f)
	return group, field
}

// orderedFields lit l'objet "fields" en conservant l'ordre des clés, qui est
// celui du PDF (encoding/json ne le garde pas pour une map).
type orderedFields []struct {
	key   string
	value []string
}

func (o *orderedFields) UnmarshalJSON(b []byte) error {
	dec := json.NewDecoder(bytes.NewReader(b))
	if t, err := dec.Token(); err != nil || t != json.Delim('{') {
		return fmt.Errorf("fields : objet attendu")
	}
	for dec.More() {
		t, err := dec.Token()
		if err != nil {
			return err
		}
		var v []string
		if err := dec.Decode(&v); err != nil {
			return fmt.Errorf("champ %v : %w", t, err)
		}
		*o = append(*o, struct {
			key   string
			value []string
		}{t.(string), v})
	}
	return nil
}
