package api

import (
	"net/http/httptest"
	"strings"
	"testing"

	"vitaleng/internal/orchestrator"
	"vitaleng/internal/pinentry"
)

func TestSetDebugPIN(t *testing.T) {
	for _, tc := range []struct {
		name, body, host, origin string
		status                   int
		want                     string // code obtenu ensuite, vide = aucun
	}{
		{"valide", `{"pin":"2222"}`, "127.0.0.1:14400", "", 204, "2222"},
		{"même origine", `{"pin":"2222"}`, "localhost:14400", "http://localhost:14400", 204, "2222"},
		{"effacement", `{"pin":""}`, "127.0.0.1:14400", "", 204, ""},
		{"trop court : l'ancien code reste", `{"pin":"22"}`, "127.0.0.1:14400", "", 400, "1111"},
		{"nombre", `{"pin":2222}`, "127.0.0.1:14400", "", 400, "1111"},
		{"sans code", `{}`, "127.0.0.1:14400", "", 400, "1111"},
		{"pas du JSON", `2222`, "127.0.0.1:14400", "", 400, "1111"},
		{"trop long", `{"pin":"` + strings.Repeat("2", 300) + `"}`, "127.0.0.1:14400", "", 400, "1111"},
		{"autre site", `{"pin":"2222"}`, "127.0.0.1:14400", "https://exemple.fr", 403, "1111"},
		{"DNS rebinding", `{"pin":"2222"}`, "exemple.fr:14400", "http://exemple.fr:14400", 403, "1111"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			preset := pinentry.NewPreset([]byte("1111"), pinentry.NewPreset([]byte("0000"), nil)) // 0000 : suivant
			r := httptest.NewRequest("POST", "/api/debug/pin", strings.NewReader(tc.body))
			r.Host = tc.host
			if tc.origin != "" {
				r.Header.Set("Origin", tc.origin)
			}
			w := httptest.NewRecorder()
			NewServer(orchestrator.New(orchestrator.Deps{}), preset, nil).routes().ServeHTTP(w, r)
			if w.Code != tc.status || strings.Contains(w.Body.String(), "2222") {
				t.Errorf("%d %s", w.Code, w.Body)
			}
			want := tc.want
			if want == "" {
				want = "0000"
			}
			if pin, err := preset.AskPIN(t.Context(), pinentry.Request{}); string(pin) != want || err != nil {
				t.Errorf("code suivant : %q, %v", pin, err)
			}
		})
	}
}
