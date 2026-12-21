package api

import (
	"errors"
	"net/http/httptest"
	"strings"
	"testing"

	"vitaleng/internal/domain"
	"vitaleng/internal/orchestrator"
)

type fakeVirtual struct {
	name string
	err  error
}

func (f *fakeVirtual) SetVirtualVitale(name string) error {
	f.name = name
	return f.err
}

func TestSetVirtualCard(t *testing.T) {
	for _, tc := range []struct {
		name, body, origin string
		err                error
		status             int
		want               string // nom transmis
	}{
		{"valide", `{"name":"0115.in"}`, "", nil, 204, "0115.in"},
		{"nom refusé", `{"name":"../x"}`, "", domain.ErrInvalidVirtualCard, 400, "../x"},
		{"carte inexistante", `{"name":"x.in"}`, "", domain.ErrVirtualCardNotFound, 404, "x.in"},
		{"écriture impossible", `{"name":"0115.in"}`, "", errors.New("accès refusé"), 500, "0115.in"},
		{"pas du JSON", `0115.in`, "", nil, 400, ""},
		{"autre site", `{"name":"0115.in"}`, "https://exemple.fr", nil, 403, ""},
	} {
		t.Run(tc.name, func(t *testing.T) {
			virtual := &fakeVirtual{err: tc.err}
			r := httptest.NewRequest("POST", "/api/debug/virtuelle", strings.NewReader(tc.body))
			r.Host = "127.0.0.1:14400"
			if tc.origin != "" {
				r.Header.Set("Origin", tc.origin)
			}
			w := httptest.NewRecorder()
			NewServer(orchestrator.New(orchestrator.Deps{}), nil, virtual).routes().ServeHTTP(w, r)
			if w.Code != tc.status || virtual.name != tc.want {
				t.Errorf("%d %s, nom %q", w.Code, w.Body, virtual.name)
			}
		})
	}
}
