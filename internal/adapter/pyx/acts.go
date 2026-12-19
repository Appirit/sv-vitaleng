// Package pyx traduit le format d'échange Pyxvital (internal/pyx/models)
// vers le modèle métier (internal/domain).
package pyx

import (
	"fmt"
	"strings"

	"vitaleng/internal/domain"
	"vitaleng/internal/pyx/models"
)

// codeCCAM : valeur de « cod » indiquant un acte CCAM décrit par les champs ccam*
const codeCCAM = "CCAM"

// maxModifiers : nombre maximal de modificateurs CCAM simultanés
const maxModifiers = 4

// Acts traduit les prestations Pyxvital en actes du domaine.
func Acts(prestations []models.ActesPrestation) ([]domain.Act, error) {
	acts := make([]domain.Act, 0, len(prestations))
	for i, p := range prestations {
		a, err := Act(p)
		if err != nil {
			return nil, fmt.Errorf("prestation %d : %w", i+1, err)
		}
		acts = append(acts, a)
	}
	return acts, nil
}

// Act traduit une prestation Pyxvital en acte du domaine.
func Act(p models.ActesPrestation) (domain.Act, error) {
	a := domain.Act{
		Code:        strings.TrimSpace(p.Code),
		Date:        p.Date.Time,
		Quantity:    p.Quantite,
		Coef:        domain.Coef(p.Coefficient),
		Fee:         domain.Cents(p.MontantHonoraires),
		Exoneration: string(p.Exoneration),

		ActivityPhase: strings.TrimSpace(p.CodeComplCCAM),
		Supplement:    strings.TrimSpace(p.CodeSupplCCAM),
		LPPCode:       strings.TrimSpace(p.CodeAffine),
		UnitPrice:     domain.Cents(p.ValeurLpp),
		Sessions:      p.Denombrement,

		ExpenseQualifier: string(p.QualificatifDepense),
		MultipleAct:      string(p.ActeMultiple),
		AtHome:           p.Domicile.Bool(),
		Night:            p.Nuit.Bool(),
		SundayHoliday:    p.DJF.Bool(),
		Emergency:        p.Urgence.Bool(),
		ALD:              p.ALD.Bool(),
		Teeth:            p.NumeroDents,

		PriorAgreement:     p.DEP.Bool(),
		PriorAgreementCode: string(p.CodeAccordDEP),
		PriorAgreementDate: p.DateDEP.Time,
	}

	ccam := strings.TrimSpace(p.CodeCCAM)
	if strings.EqualFold(a.Code, codeCCAM) || ccam != "" {
		if ccam == "" {
			return domain.Act{}, fmt.Errorf("acte CCAM sans code CCAM")
		}
		a.CCAM, a.Code = true, ccam
	}
	if a.Code == "" {
		return domain.Act{}, fmt.Errorf("code prestation absent")
	}
	if a.Date.IsZero() {
		return domain.Act{}, fmt.Errorf("%s : date d'exécution absente", a.Code)
	}
	if a.Quantity == 0 { // champ omis : quantité par défaut
		a.Quantity = 1
	}
	if a.Coef == 0 { // champ omis : coefficient neutre
		a.Coef = domain.CoefOne
	}

	mods, err := modifiers(p.ModificateursCCAM)
	if err != nil {
		return domain.Act{}, fmt.Errorf("%s : %w", a.Code, err)
	}
	a.Modifiers = mods
	return a, nil
}

// modifiers découpe la zone modificateurs CCAM : un caractère par modificateur,
// séparateurs (espace, virgule, point-virgule) tolérés.
func modifiers(s string) ([]string, error) {
	var mods []string
	for _, r := range s {
		switch r {
		case ' ', ',', ';':
			continue
		}
		mods = append(mods, strings.ToUpper(string(r)))
	}
	if len(mods) > maxModifiers {
		return nil, fmt.Errorf("%d modificateurs CCAM (%d au maximum)", len(mods), maxModifiers)
	}
	return mods, nil
}
