package api

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"vitaleng/internal/domain"
	"vitaleng/internal/orchestrator"
)

// Faux adaptateurs : cartes, ADRi, moteur et facturation

type fakeDeps struct {
	billed domain.EvaluationInput // dernière entrée facturée
}

func (f *fakeDeps) ReadCPS(context.Context) ([]domain.Practitioner, error) {
	return []domain.Practitioner{{LastName: "MARTIN", SituationNum: 1}, {LastName: "MARTIN", SituationNum: 2}}, nil
}

func (f *fakeDeps) ReadVitale(context.Context) ([]domain.Beneficiary, error) {
	return []domain.Beneficiary{{LastName: "DUPONT", Rang: 1}}, nil
}

func (f *fakeDeps) CheckRights(_ context.Context, b domain.Beneficiary, _ time.Time) (domain.Beneficiary, error) {
	b.ADRi.AMO = "OK"
	return b, nil
}

func (f *fakeDeps) Evaluate(in domain.EvaluationInput) domain.Result {
	return domain.Result{Invoice: &domain.Invoice{Total: 2650}}
}

func (f *fakeDeps) Submit(_ context.Context, in domain.EvaluationInput, _ domain.Invoice) (domain.Receipt, error) {
	f.billed = in
	return domain.Receipt{InvoiceNumber: "000001"}, nil
}

func newTestServer() (http.Handler, *fakeDeps) {
	f := &fakeDeps{}
	o := orchestrator.New(orchestrator.Deps{
		Cards: f, Rights: f, Evaluator: f, Biller: f,
		Settings: domain.BillingSettings{Place: "cabinet"},
	})
	return NewServer("", o).routes(), f
}

func post(t *testing.T, h http.Handler, path string, body any, out any) int {
	t.Helper()
	var buf bytes.Buffer
	if body != nil {
		json.NewEncoder(&buf).Encode(body)
	}
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest("POST", path, &buf))
	if out != nil && rec.Code == http.StatusOK {
		if err := json.Unmarshal(rec.Body.Bytes(), out); err != nil {
			t.Fatalf("%s : réponse illisible : %v", path, err)
		}
	}
	return rec.Code
}

// Parcours complet sans état : cartes, ADRi, évaluation, facturation
func TestStatelessFlow(t *testing.T) {
	h, f := newTestServer()

	var cps cpsResponse
	if code := post(t, h, "/api/cps", nil, &cps); code != http.StatusOK || len(cps.Situations) != 2 {
		t.Fatalf("cps : %d, %d situations", code, len(cps.Situations))
	}
	var vit vitaleResponse
	if code := post(t, h, "/api/vitale", nil, &vit); code != http.StatusOK || len(vit.Beneficiaries) != 1 {
		t.Fatalf("vitale : %d", code)
	}
	var rights sealed[domain.Beneficiary]
	if code := post(t, h, "/api/rights", rightsRequest{Beneficiary: vit.Beneficiaries[0].Token}, &rights); code != http.StatusOK || rights.Data.ADRi.AMO != "OK" {
		t.Fatalf("rights : %d", code)
	}

	req := invoiceRequest{
		Practitioner: cps.Situations[1].Token,
		Beneficiary:  rights.Token,
		Date:         "2026-12-20",
		Acts:         []actDTO{{Code: "G", Quantity: 1, CoefX100: 100}},
	}
	var res domain.Result
	if code := post(t, h, "/api/evaluate", req, &res); code != http.StatusOK || res.Invoice == nil {
		t.Fatalf("evaluate : %d", code)
	}
	var receipt domain.Receipt
	if code := post(t, h, "/api/submit", req, &receipt); code != http.StatusOK || receipt.InvoiceNumber != "000001" {
		t.Fatalf("submit : %d", code)
	}

	// les données facturées sont celles des jetons et du poste
	in := f.billed
	if in.Practitioner.SituationNum != 2 || in.Beneficiary.ADRi.AMO != "OK" || in.Settings.Place != "cabinet" {
		t.Errorf("entrée facturée inattendue : %+v", in)
	}
	if len(in.Acts) != 1 || !in.Acts[0].Date.Equal(in.RefDate) {
		t.Errorf("actes inattendus : %+v", in.Acts)
	}
}

// Un jeton de bénéficiaire ne vaut pas pour un praticien, un jeton faux est refusé
func TestSubmitRejectsBadTokens(t *testing.T) {
	h, _ := newTestServer()
	var cps cpsResponse
	post(t, h, "/api/cps", nil, &cps)
	var vit vitaleResponse
	post(t, h, "/api/vitale", nil, &vit)

	cases := map[string]invoiceRequest{
		"praticien absent":   {Beneficiary: vit.Beneficiaries[0].Token},
		"natures inversées":  {Practitioner: vit.Beneficiaries[0].Token, Beneficiary: cps.Situations[0].Token},
		"bénéficiaire forgé": {Practitioner: cps.Situations[0].Token, Beneficiary: "eyJrIjoiYmVuZWYifQ.AAAA"},
	}
	for name, req := range cases {
		if code := post(t, h, "/api/submit", req, nil); code != http.StatusForbidden {
			t.Errorf("%s : statut %d, attendu 403", name, code)
		}
	}

	// un serveur redémarré (autre clé) refuse les jetons de l'ancien
	h2, _ := newTestServer()
	req := invoiceRequest{Practitioner: cps.Situations[0].Token, Beneficiary: vit.Beneficiaries[0].Token}
	if code := post(t, h2, "/api/submit", req, nil); code != http.StatusForbidden {
		t.Errorf("autre serveur : statut %d, attendu 403", code)
	}
}
