package api

import (
	"context"
	"encoding/json"
	"net/http/httptest"
	"strings"
	"testing"

	"vitaleng/internal/domain"
	"vitaleng/internal/orchestrator"
)

type sessionCards struct {
	orchestrator.CardReader
	situations    []domain.Practitioner
	beneficiaries []domain.Beneficiary
	err           error
	onRead        func()
}

func (c *sessionCards) ReadCPS(context.Context) ([]domain.Practitioner, error) {
	return c.situations, nil
}

func (c *sessionCards) ReadVitale(context.Context) ([]domain.Beneficiary, error) {
	if c.onRead != nil {
		c.onRead()
	}
	return c.beneficiaries, c.err
}

func TestSession(t *testing.T) {
	// n° logiques différents des positions
	cards := &sessionCards{
		situations:    []domain.Practitioner{{SituationNum: 3}, {SituationNum: 1}},
		beneficiaries: []domain.Beneficiary{{Rang: 1, FirstName: "ALAIN"}, {Rang: 2, FirstName: "ZOE"}},
	}
	h := NewServer(orchestrator.New(orchestrator.Deps{Cards: cards}), nil, nil).routes()
	call := func(method, path, body, origin string) (int, string) {
		r := httptest.NewRequest(method, "/api/sessions"+path, strings.NewReader(body))
		r.Host = "127.0.0.1:14400"
		if origin != "" {
			r.Header.Set("Origin", origin)
		}
		w := httptest.NewRecorder()
		h.ServeHTTP(w, r)
		return w.Code, w.Body.String()
	}
	open := func() string {
		code, body := call("POST", "", "", "")
		var got sessionResponse
		if err := json.Unmarshal([]byte(body), &got); err != nil || code != 201 || got.ID == "" {
			t.Fatalf("ouverture : %d %s", code, body)
		}
		return "/" + got.ID
	}
	// sélection attendue : prénom et n° de situation, vide et 0 = null
	check := func(step string, code int, body, first string, num int) {
		t.Helper()
		var got struct {
			selectionResponse
			Selection *selectionResponse
		}
		if err := json.Unmarshal([]byte(body), &got); err != nil || code != 200 {
			t.Fatalf("%s : %d %s", step, code, body)
		}
		sel := got.selectionResponse
		if got.Selection != nil {
			sel = *got.Selection
		}
		if (sel.Beneficiary == nil) != (first == "") || sel.Beneficiary != nil && sel.Beneficiary.FirstName != first ||
			(sel.Situation == nil) != (num == 0) || sel.Situation != nil && sel.Situation.SituationNum != num {
			t.Errorf("%s : %s", step, body)
		}
	}
	fails := func(step string, want int, method, path, body string) {
		t.Helper()
		if code, resp := call(method, path, body, ""); code != want || !strings.Contains(resp, `"error"`) {
			t.Errorf("%s : %d %s", step, code, resp)
		}
	}

	id := open()
	fails("cartes non lues", 409, "PUT", id+"/selection", `{"beneficiary":1}`)
	code, body := call("POST", id+"/cards", "", "")
	check("lecture", code, body, "", 0)
	code, body = call("PUT", id+"/selection", `{"beneficiary":2}`, "")
	check("bénéficiaire seul", code, body, "ZOE", 0)
	code, body = call("PUT", id+"/selection", `{"situation":3}`, "")
	check("situation seule", code, body, "ZOE", 3)

	for _, bad := range []string{`{"beneficiary":3}`, `{"beneficiary":0}`, `{"situation":2}`, `{"beneficiary":1,"situation":2}`, `{}`, ``, `{"beneficiary":1,"situaton":1}`} {
		fails(bad, 400, "PUT", id+"/selection", bad)
	}
	code, body = call("PUT", id+"/selection", `{"situation":1}`, "")
	check("choix conservé après les erreurs", code, body, "ZOE", 1)

	// lecture en échec : session inchangée
	cards.err = &domain.CardError{Code: 0xF011, Text: "absente"}
	fails("Vitale absente", 409, "POST", id+"/cards", "")
	code, body = call("PUT", id+"/selection", `{"situation":1}`, "")
	check("après échec de lecture", code, body, "ZOE", 1)
	cards.err = nil

	// autre session indépendante, choix unique fait d'office
	cards.situations, cards.beneficiaries = cards.situations[:1], cards.beneficiaries[:1]
	other := open()
	code, body = call("POST", other+"/cards", "", "")
	check("choix d'office", code, body, "ALAIN", 3)
	code, body = call("PUT", id+"/selection", `{"beneficiary":2}`, "")
	check("première session", code, body, "ZOE", 1)

	if code, _ := call("PUT", id+"/selection", `{"beneficiary":1}`, "https://exemple.fr"); code != 403 {
		t.Errorf("autre site : %d", code)
	}

	// fermeture, y compris pendant une lecture
	cards.onRead = func() { call("DELETE", other, "", "") }
	fails("fermée pendant la lecture", 404, "POST", other+"/cards", "")
	if code, _ := call("DELETE", id, "", ""); code != 204 {
		t.Errorf("fermeture : %d", code)
	}
	fails("déjà fermée", 404, "DELETE", id, "")
	fails("sélection après fermeture", 404, "PUT", id+"/selection", `{"beneficiary":1}`)
	fails("lecture après fermeture", 404, "POST", id+"/cards", "")
}
