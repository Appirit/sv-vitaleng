package api

import (
	"strings"
	"testing"
	"time"

	"vitaleng/internal/domain"
)

func TestSealRoundTrip(t *testing.T) {
	s := newSealer()
	in := domain.Practitioner{LastName: "MARTIN", IdNum: "991234567"}
	tok, err := s.seal(sealPractitioner, in)
	if err != nil {
		t.Fatal(err)
	}
	var out domain.Practitioner
	if err := s.open(sealPractitioner, tok, &out); err != nil {
		t.Fatal(err)
	}
	if out.LastName != in.LastName || out.IdNum != in.IdNum {
		t.Errorf("données altérées : %+v", out)
	}
}

func TestSealRejects(t *testing.T) {
	s := newSealer()
	tok, _ := s.seal(sealBeneficiary, domain.Beneficiary{LastName: "DUPONT"})
	payload, mac, _ := strings.Cut(tok, ".")

	other := newSealer() // autre clé, comme après un redémarrage
	otherTok, _ := other.seal(sealBeneficiary, domain.Beneficiary{LastName: "DUPONT"})

	// charge modifiée : un caractère changé
	flipped := []byte(payload)
	flipped[5] ^= 1

	cases := map[string]struct {
		kind  sealKind
		token string
	}{
		"vide":               {sealBeneficiary, ""},
		"sans signature":     {sealBeneficiary, payload},
		"charge modifiée":    {sealBeneficiary, string(flipped) + "." + mac},
		"autre clé":          {sealBeneficiary, otherTok},
		"mauvaise nature":    {sealPractitioner, tok},
		"signature tronquée": {sealBeneficiary, payload + "." + mac[:10]},
	}
	for name, c := range cases {
		var b domain.Beneficiary
		if err := s.open(c.kind, c.token, &b); err != errSeal {
			t.Errorf("%s : erreur %v, attendue %v", name, err, errSeal)
		}
	}
}

func TestSealExpires(t *testing.T) {
	s := newSealer()
	start := time.Now()
	s.now = func() time.Time { return start }
	tok, _ := s.seal(sealBeneficiary, domain.Beneficiary{})
	s.now = func() time.Time { return start.Add(sealTTL + time.Second) }
	var b domain.Beneficiary
	if err := s.open(sealBeneficiary, tok, &b); err != errSeal {
		t.Errorf("jeton expiré accepté : %v", err)
	}
}
