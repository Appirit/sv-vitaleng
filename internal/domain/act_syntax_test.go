package domain

import (
	"strings"
	"testing"
	"time"
)

func eqCents(p *Cents, want Cents) bool { return p != nil && *p == want }

func TestParseActSyntax(t *testing.T) {
	a, err := ParseActSyntax(`2 3 ami 4,5 = 50.1 [pu=3.15 br=12 amc=0 f="x ""y"" [z]"]`)
	if err != nil {
		t.Fatal(err)
	}
	if a.Sessions != 2 || a.Quantity != 3 || a.Code != "AMI" || a.Coef != 450 || !eqCents(a.Fee, 5010) {
		t.Errorf("partie positionnelle : %+v", a)
	}
	if !eqCents(a.UnitPrice, 315) || !eqCents(a.Base, 1200) || !eqCents(a.AMC, 0) ||
		a.AMCFormula != `x "y" [z]` {
		t.Errorf("bloc étendu : %+v", a)
	}
}

func TestParseActSyntaxDefaults(t *testing.T) {
	tests := []struct {
		in       string
		sessions int
		qty      int
		coef     Coef
	}{
		{"C", 1, 1, CoefOne},
		{"  AMI 4 ", 1, 1, 400},
		{"3 AMI", 3, 1, CoefOne},
		{"2 3 AMI 1.5", 2, 3, 150},
	}
	for _, tt := range tests {
		a, err := ParseActSyntax(tt.in)
		if err != nil {
			t.Errorf("%q : %v", tt.in, err)
			continue
		}
		if a.Sessions != tt.sessions || a.Quantity != tt.qty || a.Coef != tt.coef ||
			a.Fee != nil || a.UnitPrice != nil || a.Base != nil || a.AMC != nil {
			t.Errorf("%q : %+v", tt.in, a)
		}
	}
}

func TestParseActSyntaxZeroFee(t *testing.T) {
	a, err := ParseActSyntax("C = 0")
	if err != nil || !eqCents(a.Fee, 0) {
		t.Errorf("honoraire forcé à 0 : %+v, %v", a, err)
	}
}

func TestParseActSyntaxErrors(t *testing.T) {
	tests := []struct{ in, want string }{
		{"", "code acte manquant"},
		{"2 3", "code acte manquant"},
		{"1 2 3 AMI", "trop d'éléments"},
		{"AMI 4 5", "trop d'éléments"},
		{"0 AMI", "entier invalide"},
		{"AMI 0", "coefficient invalide"},
		{"AMI 1.234", "coefficient invalide"},
		{"AMI -1", "coefficient invalide"},
		{"AMI = 12.345", "honoraire"},
		{"AMI = +5", "honoraire"},
		{"AMI = 1 000", "honoraire"},
		{"AMI [pu=1", "crochet fermant"},
		{"AMI pu=1]", "crochet ouvrant"},
		{"AMI [pu=1] x", "texte inattendu"},
		{"AMI [pu]", "'=' attendu"},
		{"AMI [xx=1]", "clé inconnue"},
		{"AMI [pu=1 pu=2]", "clé en double"},
		{`AMI [f="abc]`, "guillemet fermant"},
		{"AMI [br=]", "br"},
	}
	for _, tt := range tests {
		_, err := ParseActSyntax(tt.in)
		if err == nil || !strings.Contains(err.Error(), tt.want) {
			t.Errorf("%q : erreur %v, attendu %q", tt.in, err, tt.want)
		}
	}
}

func TestActSyntaxAct(t *testing.T) {
	d := time.Date(2026, 12, 19, 0, 0, 0, 0, time.UTC)
	s, err := ParseActSyntax("2 3 AMI 4 = 50 [pu=3.15]")
	if err != nil {
		t.Fatal(err)
	}
	a := s.Act(d)
	if a.Code != "AMI" || !a.Date.Equal(d) || a.Sessions != 2 || a.Quantity != 3 ||
		a.Coef != 400 || a.Fee != 5000 || a.UnitPrice != 315 {
		t.Errorf("%+v", a)
	}
}
