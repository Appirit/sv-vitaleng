package api

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"vitaleng/internal/orchestrator"
)

func TestPyxShow(t *testing.T) {
	h := NewServer("", orchestrator.New(orchestrator.Deps{})).routes()
	cases := []struct {
		query  string
		status int
		body   string
	}{
		{"p", http.StatusOK, "p"},
		{"P", http.StatusOK, "P"},
		{"v", http.StatusOK, "v"},
		{"A", http.StatusOK, "A"},
		{"?", http.StatusOK, "?"},
		{"p&x=1", http.StatusOK, "p&x=1"},
		{"pABC;12?=&%20", http.StatusOK, "pABC;12?=&%20"},
		{"V0123456789", http.StatusOK, "V0123456789"},
		{"??detail", http.StatusOK, "??detail"},
		{"z", http.StatusBadRequest, ""},
		{"zp", http.StatusBadRequest, ""},
		{"", http.StatusBadRequest, ""},
	}
	for _, c := range cases {
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, httptest.NewRequest("GET", "/PYXVITALSHOW?"+c.query, nil))
		if rec.Code != c.status {
			t.Errorf("%q : statut %d, attendu %d", c.query, rec.Code, c.status)
		}
		if c.status == http.StatusOK && rec.Body.String() != c.body {
			t.Errorf("%q : réponse %q, attendue %q", c.query, rec.Body.String(), c.body)
		}
	}
}
