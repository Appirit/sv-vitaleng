package card

import (
	"errors"
	"fmt"
	"strings"
	"time"

	ssvutils "github.com/Appirit/sv-ssvutils.git"
	"github.com/Appirit/sv-ssvutils.git/dico"

	"vitaleng/internal/domain"
)

// Groupes renvoyés par SSV_LireDroitsVitale (PDT-MR-003)
const (
	groupInsured           = 101 // assuré et carte
	groupBeneficiary       = 104 // bénéficiaire ; les groupes suivants s'y rapportent
	groupAMOPeriod         = 105 // période de droits AMO
	groupCoverage          = 106 // période de code couverture, répété
	groupMutuelle          = 107 // mutuelle
	groupMutuellePeriod    = 108 // période de droits mutuelle, répété
	groupComplementaireAMC = 109 // complémentaire
)

// Traduit les groupes de SSV_LireDroitsVitale : une entrée par bénéficiaire,
// les données de l'assuré et de la carte étant recopiées dans chacune.
func decodeVitale(data []byte) ([]domain.Beneficiary, error) {
	groups, err := ssvutils.Unmarshal(data)
	if err != nil {
		return nil, fmt.Errorf("lecture Vitale : %w", err)
	}
	group := groups.GetGroup(groupInsured)
	if group == nil {
		return nil, errors.New("lecture Vitale : groupe 101 (assuré) absent")
	}
	insured, err := decodeInsured(group)
	if err != nil {
		return nil, fmt.Errorf("lecture Vitale : %w", err)
	}

	var list []domain.Beneficiary
	for _, sub := range groups.GroupByDelimiter(groupBeneficiary) {
		b := insured
		b.Rang = len(list) + 1
		for _, g := range sub {
			if err := decodeBeneficiaryGroup(&b, g); err != nil {
				return nil, fmt.Errorf("lecture Vitale : bénéficiaire %d : %w", b.Rang, err)
			}
		}
		list = append(list, b)
	}
	if len(list) == 0 {
		return nil, &domain.CardError{Text: "Cette carte ne contient aucun bénéficiaire."}
	}
	return list, nil
}

func decodeInsured(g *ssvutils.SvGroup) (domain.Beneficiary, error) {
	f := fields{g: g}
	b := domain.Beneficiary{
		Porteur:  domain.Porteur(g.GetString(7)),
		NirNum:   g.GetString(8),
		NirCheck: g.GetString(9),
		VitaleIn: true,
		Vitale: domain.VitaleInfo{
			Type:        domain.VitaleCardType(g.GetString(1)),
			SerialNum:   strings.TrimLeft(g.GetString(2), "0"),
			End:         f.date(3),
			RegimeCode:  g.GetString(10),
			Regime:      label(dico.CodeRegime, g.GetString(10)),
			Caisse:      g.GetString(11),
			Centre:      g.GetString(12),
			GestionCode: g.GetString(13),
			Gestion:     label(dico.CodeGestion, g.GetString(13)),
		},
		Source: domain.SourceVitaleCard,
	}
	return b, f.err
}

// Complète le bénéficiaire avec un de ses groupes ; les autres groupes sont ignorés
func decodeBeneficiaryGroup(b *domain.Beneficiary, g *ssvutils.SvGroup) error {
	f := fields{g: g}
	switch g.Id {
	case groupBeneficiary:
		b.LastName, b.BirthName, b.FirstName = g.GetString(1), g.GetString(2), g.GetString(3)
		for n := 4; n <= 8; n++ {
			if line := g.GetString(n); line != "" {
				b.Address = append(b.Address, line)
			}
		}
		// Sans NIR certifié, la carte renvoie quand même une clé « 00 »
		if num := g.GetString(9); num != "" {
			b.NirIndividuelNum, b.NirIndividuelCheck, b.NirIndividuelDate = num, g.GetString(10), f.date(11)
		}
		if b.BirthDate = g.GetDateString(12); b.BirthDate == "" { // texte : peut être lunaire
			f.fail(12)
		}
		b.RangGemellaire = g.GetString(13)
		b.QualiteCode = f.code(14)
		b.Qualite = label(dico.Qualite, g.GetString(14))
		b.ServiceAMO = domain.ServiceAMO{
			Code:  domain.ServiceAMOCode(f.optionalCode(15)),
			Start: f.date(16),
			End:   f.date(17),
		}
		b.MT = strings.HasPrefix(g.GetString(18), "0") // 104.18/1 : 0 déclaré
	case groupAMOPeriod:
		b.AMO.Start, b.AMO.End = f.date(1), f.date(2)
	case groupCoverage:
		b.Couvertures = append(b.Couvertures, domain.CouvertureAMO{
			Code:    g.GetString(4),
			ALDCode: g.GetString(3),
			Start:   f.date(1),
			End:     f.date(2),
		})
	case groupMutuelle:
		b.Mutuelle = &domain.ContratMutuelle{
			ID:            g.GetString(1),
			Garanties:     g.GetString(2),
			Traitement:    g.GetString(3),
			ServicesType:  g.GetString(4),
			Services:      g.GetString(5),
			AiguillageSTS: domain.AiguillageSTS(g.GetString(6)),
		}
	case groupMutuellePeriod:
		if b.Mutuelle == nil {
			return errors.New("groupe 108 sans groupe 107")
		}
		b.Mutuelle.Periods = append(b.Mutuelle.Periods, domain.Period{Start: f.date(1), End: f.date(2)})
	case groupComplementaireAMC:
		b.AMC = domain.DroitsAMC{
			AMCID:         g.GetString(1),
			NumComplEDI:   g.GetString(2),
			Adherent:      g.GetString(3),
			TraitementAMC: g.GetString(4),
			Start:         f.date(5),
			End:           f.date(6),
			Routing:       g.GetString(7),
			HostID:        g.GetString(8),
			Domain:        g.GetString(9),
			AiguillageSTS: domain.AiguillageSTS(g.GetString(10)),
			ServicesType:  g.GetString(11),
			Services:      g.GetString(12),
		}
	}
	return f.err
}

// Date AAAAMMJJhhmm ; zéro si elle est vide ou remplie de zéros
func (f *fields) date(n int) time.Time {
	s := f.g.GetString(n)
	if strings.Trim(s, "0") == "" {
		return time.Time{}
	}
	d, err := time.Parse("200601021504", s)
	if err != nil {
		f.fail(n)
	}
	return d
}
