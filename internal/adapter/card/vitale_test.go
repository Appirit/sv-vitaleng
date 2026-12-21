package card

import (
	"errors"
	"reflect"
	"slices"
	"strings"
	"testing"
	"time"

	ssvutils "github.com/Appirit/sv-ssvutils.git"

	"github.com/Appirit/sv-apissv9.git/pkg/apicr"

	"vitaleng/internal/adapter/initflag"
	"vitaleng/internal/adapter/ssv"
	"vitaleng/internal/domain"
)

const noDate = "000000000000"

func insuredGroup() *ssvutils.SvGroup {
	return ssvutils.NewGroup(101, "T", "00000000000123456789", "203212310000", "0", "", "", "A",
		"1750199999999", "46", "01", "349", "9881", "10", "")
}

func beneficiaryGroup(first, birth, qualite string) *ssvutils.SvGroup {
	return ssvutils.NewGroup(104, "TESTEUR", "", first, "", "", "1 RUE DU TEST", "", "34000 MONTPELLIER",
		"", "00", noDate, birth, "1", qualite, "0", noDate, noDate, "")
}

func TestDecodeVitale(t *testing.T) {
	child := beneficiaryGroup("ZOE", "201019010000", "6") // date lunaire
	child.Champs[8], child.Champs[9], child.Champs[10] = []byte("2100199999999"), []byte("71"), []byte("202006070000")
	child.Champs[14], child.Champs[15], child.Champs[17] = []byte("10"), []byte("202401010000"), []byte("0")
	got, err := decodeVitale(cpsData(
		insuredGroup(), ssvutils.NewGroup(102, "0", noDate, noDate),
		beneficiaryGroup("ALAIN", "197501010000", "0"),
		ssvutils.NewGroup(106, "", "", "0", "0100"),
		child,
		ssvutils.NewGroup(105, "201401010000", "203212310000"),
		ssvutils.NewGroup(106, "", "201012310000", "0", "0100"),
		ssvutils.NewGroup(106, "201101010000", "", "1", "0102"),
		ssvutils.NewGroup(107, "88888888", "OOOOOONN", "62", "", "", "R"),
		ssvutils.NewGroup(108, "202401010000", "202412310000"),
		ssvutils.NewGroup(108, "202501010000", ""),
		ssvutils.NewGroup(109, "31800000", "", "23019629", "33", "202201010000", "202512310000", "IP", "001", "DRE.RSS.FR", "8", "7", "x"),
		ssvutils.NewGroup(111, "ignoré"),
	))
	if err != nil {
		t.Fatal(err)
	}
	day := func(y int, m time.Month, d int) time.Time { return time.Date(y, m, d, 0, 0, 0, 0, time.UTC) }
	adult := domain.Beneficiary{
		Rang: 1, Porteur: domain.PorteurAssure, NirNum: "1750199999999", NirCheck: "46", VitaleIn: true,
		Vitale: domain.VitaleInfo{Type: domain.VitaleTest, SerialNum: "123456789", End: day(2032, 12, 31),
			RegimeCode: "01", Regime: got[0].Vitale.Regime, Caisse: "349", Centre: "9881",
			GestionCode: "10", Gestion: "Régime général"},
		LastName: "TESTEUR", FirstName: "ALAIN", BirthDate: "1975-01-01", RangGemellaire: "1",
		Address: []string{"1 RUE DU TEST", "34000 MONTPELLIER"}, Qualite: "Assuré",
		Couvertures: []domain.CouvertureAMO{{Code: "0100", ALDCode: "0"}},
	}
	zoe := adult
	zoe.Rang, zoe.FirstName, zoe.BirthDate, zoe.QualiteCode, zoe.Qualite = 2, "ZOE", "2010-19-01", 6, "Enfant"
	zoe.NirIndividuelNum, zoe.NirIndividuelCheck, zoe.NirIndividuelDate = "2100199999999", "71", day(2020, 6, 7)
	zoe.ServiceAMO = domain.ServiceAMO{Code: domain.ServSortantCMU, Start: day(2024, 1, 1)}
	zoe.MT = true
	zoe.AMO = domain.DroitsAMO{Start: day(2014, 1, 1), End: day(2032, 12, 31)}
	zoe.Couvertures = []domain.CouvertureAMO{
		{Code: "0100", ALDCode: "0", End: day(2010, 12, 31)}, {Code: "0102", ALDCode: "1", Start: day(2011, 1, 1)}}
	zoe.Mutuelle = &domain.ContratMutuelle{ID: "88888888", Garanties: "OOOOOONN", Traitement: "62", AiguillageSTS: domain.STSA8,
		Periods: []domain.Period{{Start: day(2024, 1, 1), End: day(2024, 12, 31)}, {Start: day(2025, 1, 1)}}}
	zoe.AMC = domain.DroitsAMC{AMCID: "31800000", Adherent: "23019629", TraitementAMC: "33", Start: day(2022, 1, 1), End: day(2025, 12, 31),
		Routing: "IP", HostID: "001", Domain: "DRE.RSS.FR", AiguillageSTS: domain.STSCETIP, ServicesType: "7", Services: "x"}
	if want := []domain.Beneficiary{adult, zoe}; !reflect.DeepEqual(got, want) || got[0].Vitale.Regime == "" {
		t.Errorf("obtenu  %+v\nattendu %+v", got, want)
	}
}

func TestDecodeVitaleErrors(t *testing.T) {
	b := beneficiaryGroup("ZOE", "201001010000", "6")
	for name, tc := range map[string]struct {
		data []byte
		want string
	}{
		"vide":              {nil, "groupe 101"},
		"tronqué":           {cpsData(insuredGroup(), b)[:60], ""},
		"sans bénéficiaire": {cpsData(insuredGroup()), "aucun bénéficiaire"},
		"naissance absente": {cpsData(insuredGroup(), beneficiaryGroup("ZOE", "", "6")), "104.12"},
		"date invalide":     {cpsData(insuredGroup(), b, ssvutils.NewGroup(105, "20101010000", "")), "105.1"},
		"108 sans 107":      {cpsData(insuredGroup(), b, ssvutils.NewGroup(108, "", "")), "sans groupe 107"},
	} {
		got, err := decodeVitale(tc.data)
		if err == nil || got != nil || !strings.Contains(err.Error(), tc.want) {
			t.Errorf("%s : %v, %v", name, got, err)
		}
	}
}

// Le code porteur suit les mêmes règles que pour la CPS (voir TestReadCPS)
func TestReadVitale(t *testing.T) {
	sv := &ssv.Runtime{Flag: initflag.Start(ssv.ErrNotReady, func() error { return nil })}
	sv.Wait(t.Context())
	r := New(sv, &fakePrompter{codes: []string{"1111"}})
	var presented []string
	r.lireVitale = func(pin []byte) ([]byte, apicr.SsvCR) {
		presented = append(presented, string(pin))
		if pin == nil {
			return nil, crPINRequired
		}
		return cpsData(insuredGroup(), beneficiaryGroup("ZOE", "201001010000", "6")), 0
	}
	got, err := r.ReadVitale(t.Context())
	if err != nil || len(got) != 1 || !slices.Equal(presented, []string{"", "1111"}) {
		t.Fatalf("%v, %v, %q", got, err, presented)
	}

	r.lireVitale = func([]byte) ([]byte, apicr.SsvCR) { return nil, 0xF011 }
	var cardErr *domain.CardError
	if _, err := r.ReadVitale(t.Context()); !errors.As(err, &cardErr) || cardErr.Code != 0xF011 {
		t.Fatal(err)
	}
	if _, err := New(ssv.Idle(ssv.Options{}), nil).ReadVitale(t.Context()); !errors.Is(err, domain.ErrCardAPINotReady) {
		t.Fatal(err)
	}
}

func TestReadVitaleSerialNum(t *testing.T) {
	sv := &ssv.Runtime{Flag: initflag.Start(ssv.ErrNotReady, func() error { return nil })}
	sv.Wait(t.Context())
	r := New(sv, nil)
	r.pinMu.Lock() // saisie du code porteur en cours : ne doit pas bloquer
	r.numSerieVitale = func() (string, apicr.SsvCR) { return "00000000000467129354", 0 }
	if num, err := r.ReadVitaleSerialNum(t.Context()); num != "467129354" || err != nil {
		t.Errorf("%q, %v", num, err)
	}
	r.numSerieVitale = func() (string, apicr.SsvCR) { return "", 0xF011 }
	var cardErr *domain.CardError
	if _, err := r.ReadVitaleSerialNum(t.Context()); !errors.As(err, &cardErr) || cardErr.Code != 0xF011 {
		t.Error(err)
	}
	if _, err := New(ssv.Idle(ssv.Options{}), nil).ReadVitaleSerialNum(t.Context()); !errors.Is(err, domain.ErrCardAPINotReady) {
		t.Error(err)
	}
}
