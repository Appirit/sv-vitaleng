package card

import (
	"errors"
	"reflect"
	"strings"
	"testing"

	ssvutils "github.com/Appirit/sv-ssvutils.git"

	"vitaleng/internal/domain"
)

// Réponse de SSV_LireCartePS au format d'une CPS de test, avec une identité fictive
func holderGroup() *ssvutils.SvGroup {
	return ssvutils.NewGroup(1, "0", "8", "99700000001", "1", "22", "TESTEUR", "ALAINE", "T")
}

// Réponse de SSV_IdentifierPorteurCarteCPS
func bearerGroup(idNat string) *ssvutils.SvGroup {
	return ssvutils.NewGroup(3, "22", "TESTEUR", "ALAINE", idNat, "10")
}

func situationGroup(num byte) *ssvutils.SvGroup {
	return ssvutils.NewGroup(2, num, "0", "1", "SA07", "4", "99700000001006", "0", "CABINET EXEMPLE",
		"00100000", "7", "", "0", "1", "01", "24", "01", "0", "0", "", "1", "0")
}

func cpsData(groups ...*ssvutils.SvGroup) []byte {
	l := ssvutils.SvGroupsList(groups)
	return l.ToBinary()
}

func TestDecodeCPS(t *testing.T) {
	second := situationGroup(2)
	second.Champs[1] = []byte("04")
	second.Champs[10], second.Champs[11] = []byte("99700000002"), []byte("2")
	got, err := decodeCPS(cpsData(holderGroup(), situationGroup(1), second))
	if err != nil {
		t.Fatal(err)
	}

	want := domain.Practitioner{
		IdNatType: 8, IdNatNum: "99700000001", IdNatCheck: "1",
		TitleCode: 22, Title: "Madame", LastName: "TESTEUR", FirstName: "ALAINE",
		CPS:          domain.CPSInfo{Type: domain.CardCPS, Category: domain.CardTest, In: true, PinOK: true},
		SituationNum: 1, ModeExercice: domain.ExerciceLiberal, StatutExercice: "1",
		Structure: domain.StructureInfo{
			SecteurActivite: "SA07", IdentType: 4, IdentNum: "99700000001006", IdentCheck: "0",
			CompanyName: "CABINET EXEMPLE",
		},
		IdFactNum: "00100000", IdFactCheck: "7",
		ConventionCode: domain.Conventionne, Convention: "Conventionné",
		SpecialiteCode: 1, Specialite: "Médecine générale",
		ZoneTarifaireCode: 24, ZoneTarifaire: "Zone B - Agglomération +100.000 hab",
		ZoneIKCode: 1, ZoneIK: "Indemnités kilométriques plaine",
		AgrementCodes: []int{0, 0}, Agrements: []string{"Pas d'agrément radio", "Pas d'agrément radio"},
		Agrement1:      "Pas d'agrément radio",
		CanSignFacture: true,
	}
	want2 := want
	want2.SituationNum, want2.ModeExercice = 2, domain.ExerciceRemplacant
	want2.RPNum, want2.RPCheck = "99700000002", "2"
	if !reflect.DeepEqual(got, []domain.Practitioner{want, want2}) {
		t.Errorf("obtenu  %+v\nattendu %+v", got, []domain.Practitioner{want, want2})
	}
}

func TestDecodeCPSErrors(t *testing.T) {
	badZone := situationGroup(1)
	badZone.Champs[15] = []byte("X")
	truncated := situationGroup(1)
	truncated.Champs = truncated.Champs[:5]
	data := cpsData(holderGroup(), situationGroup(1))

	for name, tc := range map[string]struct {
		data []byte
		want string
	}{
		"vide":          {nil, "groupe 1"},
		"tronqué":       {data[:len(data)-1], "corrupted"},
		"zone IK":       {cpsData(holderGroup(), badZone), "champ 2.16"},
		"champs absent": {cpsData(holderGroup(), truncated), "champ 2.14"},
	} {
		if got, err := decodeCPS(tc.data); err == nil || got != nil || !strings.Contains(err.Error(), tc.want) {
			t.Errorf("%s : %v, %v", name, got, err)
		}
	}

	var cardErr *domain.CardError
	if _, err := decodeCPS(cpsData(holderGroup())); !errors.As(err, &cardErr) {
		t.Errorf("sans situation : %v", err)
	}
}
