package domain

import (
	"fmt"
	"strconv"
	"strings"
	"time"
	"unicode"
	"unicode/utf8"
)

// ActSyntax : une ligne de saisie NGAP, telle que lue par ParseActSyntax.
// Les valeurs forcées sont nil quand elles ne sont pas saisies (= calculées).
type ActSyntax struct {
	Sessions int    // dénombrement
	Quantity int    // quantité
	Code     string // code NGAP
	Coef     Coef   // coefficient x100
	Fee      *Cents // honoraire global forcé

	// syntaxe étendue (agrément), entre crochets
	UnitPrice  *Cents // pu : prix unitaire
	Base       *Cents // br : base de remboursement
	AMC        *Cents // amc : part AMC
	AMCFormula string // f : formule de calcul de la part AMC
}

// ParseActSyntax analyse une ligne de saisie NGAP :
//
//	[dénombrement [quantité]] CODE [coefficient] [= honoraire] [[clé=valeur ...]]
//
// Exemple : `2 3 AMI 4,5 = 50.10 [pu=3.15 br=12 amc=0 f="a ""b"""]`.
// Clés du bloc étendu : pu, br, amc (montants) et f (texte ; guillemets
// doublés pour les échapper). Montants et coefficient : 2 décimales au plus,
// point ou virgule ; aucun float.
func ParseActSyntax(s string) (ActSyntax, error) {
	a := ActSyntax{Sessions: 1, Quantity: 1, Coef: CoefOne}

	// bloc étendu entre crochets, forcément en fin de ligne
	if i := strings.IndexByte(s, '['); i >= 0 {
		j := strings.LastIndexByte(s, ']')
		if j < i {
			return ActSyntax{}, fmt.Errorf("crochet fermant manquant")
		}
		if rest := strings.TrimSpace(s[j+1:]); rest != "" {
			return ActSyntax{}, fmt.Errorf("texte inattendu après le bloc étendu : %q", rest)
		}
		if err := a.parseExt(s[i+1 : j]); err != nil {
			return ActSyntax{}, err
		}
		s = s[:i]
	} else if strings.IndexByte(s, ']') >= 0 {
		return ActSyntax{}, fmt.Errorf("crochet ouvrant manquant")
	}

	// honoraire forcé
	if head, fee, ok := strings.Cut(s, "="); ok {
		c, err := parseCents(strings.TrimSpace(fee))
		if err != nil {
			return ActSyntax{}, fmt.Errorf("honoraire : %w", err)
		}
		a.Fee, s = &c, head
	}

	// partie positionnelle : nombres, code, coefficient
	f := strings.Fields(s)
	ci := -1
	for i, t := range f {
		if r, _ := utf8.DecodeRuneInString(t); unicode.IsLetter(r) {
			ci = i
			break
		}
	}
	if ci < 0 {
		return ActSyntax{}, fmt.Errorf("code acte manquant")
	}
	if ci > 2 || len(f)-ci > 2 {
		return ActSyntax{}, fmt.Errorf("trop d'éléments")
	}
	a.Code = strings.ToUpper(f[ci])

	nums := make([]int, ci)
	for i := range nums {
		n, err := strconv.Atoi(f[i])
		if err != nil || n <= 0 {
			return ActSyntax{}, fmt.Errorf("entier invalide : %q", f[i])
		}
		nums[i] = n
	}
	switch ci {
	case 1: // un seul nombre = dénombrement
		a.Sessions = nums[0]
	case 2:
		a.Sessions, a.Quantity = nums[0], nums[1]
	}

	if ci+1 < len(f) {
		k, err := parseX100(f[ci+1])
		if err != nil || k == 0 {
			return ActSyntax{}, fmt.Errorf("coefficient invalide : %q", f[ci+1])
		}
		a.Coef = Coef(k)
	}
	return a, nil
}

// Act construit l'acte du domaine à la date donnée. Base, AMC et AMCFormula
// n'ont pas d'équivalent dans Act : l'appelant les exploite depuis ActSyntax.
func (a ActSyntax) Act(date time.Time) Act {
	act := Act{
		Code:     a.Code,
		Date:     date,
		Quantity: a.Quantity,
		Coef:     a.Coef,
		Sessions: a.Sessions,
	}
	if a.Fee != nil {
		act.Fee = *a.Fee
	}
	if a.UnitPrice != nil {
		act.UnitPrice = *a.UnitPrice
	}
	return act
}

// parseExt lit les paires clé=valeur du bloc étendu, valeurs éventuellement
// entre guillemets.
func (a *ActSyntax) parseExt(s string) error {
	seen := map[string]bool{}
	r := []rune(s)
	for i := 0; ; {
		for i < len(r) && unicode.IsSpace(r[i]) {
			i++
		}
		if i >= len(r) {
			return nil
		}
		// clé
		k := i
		for i < len(r) && r[i] != '=' && !unicode.IsSpace(r[i]) {
			i++
		}
		if i >= len(r) || r[i] != '=' {
			return fmt.Errorf("'=' attendu après %q", string(r[k:i]))
		}
		key := strings.ToLower(string(r[k:i]))
		if seen[key] {
			return fmt.Errorf("clé en double : %q", key)
		}
		seen[key] = true
		i++
		// valeur
		var val strings.Builder
		if i < len(r) && r[i] == '"' {
			for i++; ; i++ {
				if i >= len(r) {
					return fmt.Errorf("guillemet fermant manquant")
				}
				if r[i] == '"' {
					if i+1 < len(r) && r[i+1] == '"' { // "" = guillemet échappé
						val.WriteRune('"')
						i++
						continue
					}
					i++
					break
				}
				val.WriteRune(r[i])
			}
		} else {
			for ; i < len(r) && !unicode.IsSpace(r[i]); i++ {
				val.WriteRune(r[i])
			}
		}
		v := val.String()

		var dst **Cents
		switch key {
		case "f":
			a.AMCFormula = v
			continue
		case "pu":
			dst = &a.UnitPrice
		case "br":
			dst = &a.Base
		case "amc":
			dst = &a.AMC
		default:
			return fmt.Errorf("clé inconnue : %q", key)
		}
		c, err := parseCents(v)
		if err != nil {
			return fmt.Errorf("%s : %w", key, err)
		}
		*dst = &c
	}
}

// parseCents convertit "50,10", "50.1" ou "50" en centimes.
func parseCents(s string) (Cents, error) {
	n, err := parseX100(s)
	return Cents(n), err
}

// parseX100 convertit "50,10", "50.1" ou "50" en valeur x100 (5010),
// sans passer par float. Chiffres uniquement : ni signe, ni séparateur de milliers.
func parseX100(s string) (int64, error) {
	ent, dec, _ := strings.Cut(strings.ReplaceAll(s, ",", "."), ".")
	if ent == "" || len(dec) > 2 || !allDigits(ent) || !allDigits(dec) {
		return 0, fmt.Errorf("montant invalide : %q", s)
	}
	dec += "00"[:2-len(dec)]
	n, err := strconv.ParseInt(ent+dec, 10, 64)
	if err != nil {
		return 0, fmt.Errorf("montant invalide : %q", s)
	}
	return n, nil
}

func allDigits(s string) bool {
	for i := 0; i < len(s); i++ {
		if s[i] < '0' || s[i] > '9' {
			return false
		}
	}
	return true
}
