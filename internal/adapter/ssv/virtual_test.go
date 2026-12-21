package ssv

import (
	"errors"
	"os"
	"path/filepath"
	"testing"

	"vitaleng/internal/domain"
)

const section = "[Testssv]\r\nNumerofichiervitale=1\r\nNomfichiervitale1=0115.in\r\n"

func TestWithVirtualVitale(t *testing.T) {
	for _, tc := range []struct{ name, before, want string }{
		{"ajout, octets ANSI conservés", "; \xe9\r\n[SSV]\r\na=1\r\n", "; \xe9\r\n[SSV]\r\na=1\r\n\r\n" + section},
		{"sans fin de ligne", "[SSV]\r\na=1", "[SSV]\r\na=1\r\n\r\n" + section},
		{"remplacement", "[SSV]\r\na=1\r\n\r\n[TESTSSV]\r\nNomfichiervitale1=x.in\r\nautre=2\r\n[STS]\r\nb=1\r\n",
			"[SSV]\r\na=1\r\n\r\n[STS]\r\nb=1\r\n\r\n" + section},
		{"inchangé", "[SSV]\r\na=1\r\n\r\n" + section, "[SSV]\r\na=1\r\n\r\n" + section},
		{"vide", "", section},
	} {
		if got := withVirtualVitale([]byte(tc.before), "0115.in"); string(got) != tc.want {
			t.Errorf("%s : %q", tc.name, got)
		}
	}
}

func TestSetVirtualVitale(t *testing.T) {
	t.Chdir(t.TempDir())
	if err := os.MkdirAll("simu_é/dossier.in", 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile("simu_é/0115.in", nil, 0o644); err != nil {
		t.Fatal(err)
	}
	// leurres : ligne en commentaire, autre section
	before := "[SSV]\r\nRepertoireTravail=x\r\n[Commun]\r\n; RepertoireTravail=y\r\nrepertoiretravail = <local>\\simu_\xe9\r\n"
	if filepath.Separator == '/' {
		before = "[COMMUN]\nRepertoireTravail=<local>/simu_\xe9\n"
	}
	if err := os.WriteFile("sesam.ini", []byte(before), 0o644); err != nil {
		t.Fatal(err)
	}
	r := &Runtime{ini: "sesam.ini"}

	for _, bad := range []string{"", " ", "..", `..\x.in`, "a/b.in", "C:x.in", "x.in\r\n[SSV]", "x.in\n", "é.in"} {
		if err := r.SetVirtualVitale(bad); !errors.Is(err, domain.ErrInvalidVirtualCard) {
			t.Errorf("%q : %v", bad, err)
		}
	}
	for _, missing := range []string{"absente.in", "dossier.in"} {
		if err := r.SetVirtualVitale(missing); !errors.Is(err, domain.ErrVirtualCardNotFound) {
			t.Errorf("%q : %v", missing, err)
		}
	}
	if got, _ := os.ReadFile("sesam.ini"); string(got) != before {
		t.Fatalf("fichier modifié par un nom refusé : %q", got)
	}
	if err := r.SetVirtualVitale("0115.in"); err != nil {
		t.Fatal(err)
	}
	if got, _ := os.ReadFile("sesam.ini"); string(got) != before+"\r\n"+section {
		t.Errorf("contenu : %q", got)
	}

	os.WriteFile("sesam.ini", []byte("[SSV]\r\n"), 0o644)
	if err := r.SetVirtualVitale("0115.in"); err == nil {
		t.Error("erreur attendue : RepertoireTravail absent")
	}
	if err := (&Runtime{ini: "absent.ini"}).SetVirtualVitale("0115.in"); err == nil {
		t.Error("erreur attendue : sesam.ini absent")
	}
}
