package card

import (
	"errors"
	"fmt"
	"strconv"

	ssvutils "github.com/Appirit/sv-ssvutils.git"
	"github.com/Appirit/sv-ssvutils.git/dico"

	"vitaleng/internal/domain"
)

// Groupes renvoyés par SSV_LireCartePS, et par SSV_IdentifierPorteurCarteCPS pour le groupe 3 (PDT-MR-003)
const (
	groupHolder    = 1 // titulaire de la carte PS
	groupSituation = 2 // situation du PS, répété pour chaque situation
	groupBearer    = 3 // porteur de la carte PS
)

// Traduit les groupes de SSV_LireCartePS : une entrée par situation de facturation,
// le titulaire étant recopié dans chacune.
func decodeCPS(data []byte) ([]domain.Practitioner, error) {
	groups, err := ssvutils.Unmarshal(data)
	if err != nil {
		return nil, fmt.Errorf("lecture CPS : %w", err)
	}
	group := groups.GetGroup(groupHolder)
	if group == nil {
		return nil, errors.New("lecture CPS : groupe 1 (titulaire) absent")
	}
	holder, err := decodeHolder(group)
	if err != nil {
		return nil, fmt.Errorf("lecture CPS : %w", err)
	}

	var situations []domain.Practitioner
	for _, g := range *groups {
		if g.Id != groupSituation {
			continue
		}
		p, err := decodeSituation(holder, g)
		if err != nil {
			return nil, fmt.Errorf("lecture CPS : %w", err)
		}
		situations = append(situations, p)
	}
	if len(situations) == 0 {
		return nil, &domain.CardError{Text: "Cette carte ne contient aucune situation de facturation."}
	}
	return situations, nil
}

// Code profession (3.5) du porteur, qui doit être le titulaire déjà lu :
// la carte a pu être changée entre les deux lectures.
func decodeProfession(data []byte, holder domain.Practitioner) (string, error) {
	groups, err := ssvutils.Unmarshal(data)
	if err != nil {
		return "", err
	}
	g := groups.GetGroup(groupBearer)
	if g == nil {
		return "", errors.New("groupe 3 (porteur) absent")
	}
	// 3.4 : n° (1.3) seul sur les cartes lues ; le dictionnaire le décrit précédé du type (1.2)
	if id := g.GetString(4); id != holder.IdNatNum && id != strconv.Itoa(holder.IdNatType)+holder.IdNatNum {
		return "", errors.New("le porteur (3.4) n'est pas le titulaire lu")
	}
	return g.GetString(5), nil
}

func decodeHolder(g *ssvutils.SvGroup) (domain.Practitioner, error) {
	f := fields{g: g}
	p := domain.Practitioner{
		IdNatType:  f.code(2),
		IdNatNum:   g.GetString(3),
		IdNatCheck: g.GetString(4),
		TitleCode:  f.optionalCode(5),
		Title:      label(dico.CodeCivilite, g.GetString(5)),
		LastName:   g.GetString(6),
		FirstName:  g.GetString(7),
		CPS: domain.CPSInfo{
			Type:     domain.PSCardType(f.code(1)),
			Category: domain.PSCardCategory(g.GetString(8)),
			In:       true, // la lecture a réussi : carte présente et code porteur accepté
			PinOK:    true,
		},
		Source: domain.SourceCPS,
	}
	return p, f.err
}

// Complète une copie du titulaire avec une situation
func decodeSituation(p domain.Practitioner, g *ssvutils.SvGroup) (domain.Practitioner, error) {
	f := fields{g: g}
	p.SituationNum = f.binary(1)
	if g.GetString(2) != "" {
		p.ModeExercice = domain.ModeExercice(strconv.Itoa(f.code(2))) // « 00 » et « 0 » : même mode
	}
	p.StatutExercice = g.GetString(3)

	p.Structure = domain.StructureInfo{
		SecteurActivite: g.GetString(4),
		IdentType:       f.optionalCode(5),
		IdentNum:        g.GetString(6),
		IdentCheck:      g.GetString(7),
		CompanyName:     g.GetString(8),
	}

	p.IdFactNum, p.IdFactCheck = g.GetString(9), g.GetString(10)
	// Sans remplaçant, la carte renvoie quand même une clé « 0 »
	if num := g.GetString(11); num != "" {
		p.RPNum, p.RPCheck = num, g.GetString(12)
	}

	p.ConventionCode = domain.ConventionCode(g.GetString(13))
	p.Convention = label(dico.CodeConventionnel, g.GetString(13))
	p.SpecialiteCode = f.code(14)
	p.Specialite = label(dico.CodeSpecialite, g.GetString(14))
	p.ZoneTarifaireCode = f.code(15)
	p.ZoneTarifaire = label(dico.ZoneTarifaire(p.SpecialiteCode), g.GetString(15))
	p.ZoneIKCode = f.code(16)
	p.ZoneIK = label(dico.CodeZoneIK, g.GetString(16))

	for n := 17; n <= 19; n++ {
		if n > 17 && g.GetString(n) == "" {
			continue // agréments 2 et 3 facultatifs
		}
		p.AgrementCodes = append(p.AgrementCodes, f.code(n))
		p.Agrements = append(p.Agrements, label(dico.CodeAgrement, g.GetString(n)))
	}
	p.Agrement1 = p.Agrements[0]

	p.CanSignFacture = g.GetString(20) == "1"
	p.CanSignLot = g.GetString(21) == "1"
	return p, f.err
}

// Libellé du dictionnaire, vide si le code est inconnu
func label(name dico.Name, code string) string {
	l, _ := dico.Default().Label(name, code)
	return l
}

// Lecture des champs numériques d'un groupe ; retient la première erreur.
// Un code illisible n'est pas remplacé par 0, qui est souvent une valeur valide.
type fields struct {
	g   *ssvutils.SvGroup
	err error
}

func (f *fields) fail(n int) int {
	if f.err == nil {
		// sans la valeur, qui peut être une donnée personnelle
		f.err = fmt.Errorf("champ %d.%d absent ou invalide", f.g.Id, n)
	}
	return 0
}

func (f *fields) code(n int) int {
	v, err := strconv.ParseUint(f.g.GetString(n), 10, 16)
	if err != nil {
		return f.fail(n)
	}
	return int(v)
}

// 0 si le champ est absent
func (f *fields) optionalCode(n int) int {
	if f.g.GetString(n) == "" {
		return 0
	}
	return f.code(n)
}

// Champ de type CB sur un octet
func (f *fields) binary(n int) int {
	b := f.g.GetBytes(n)
	if len(b) != 1 {
		return f.fail(n)
	}
	return int(b[0])
}
