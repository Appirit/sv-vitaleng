package api

import (
	"context"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"vitaleng/internal/domain"
	"vitaleng/internal/orchestrator"
)

type fakeVitaleCards struct {
	orchestrator.CardReader
	err error
}

func (f fakeVitaleCards) ReadVitale(context.Context) ([]domain.Beneficiary, error) {
	if f.err != nil {
		return nil, f.err
	}
	return []domain.Beneficiary{{Rang: 1, NirNum: "1750199999999", LastName: "TESTEUR", BirthDate: "1950-19-01",
		AMO: domain.DroitsAMO{Start: time.Date(2014, 1, 2, 0, 0, 0, 0, time.UTC)}}, {Rang: 2}}, nil
}

func (f fakeVitaleCards) ReadVitaleSerialNum(context.Context) (string, error) {
	return "467129354", f.err
}

func TestReadVitaleSerialNum(t *testing.T) {
	for _, tc := range []struct {
		err    error
		origin string
		status int
		want   string
	}{
		{nil, "", 200, `{"serialNum":"467129354"}`},
		{&domain.CardError{Code: 0xF011, Text: "absente"}, "", 409, `"0xF011"`},
		{nil, "https://exemple.fr", 403, ""},
	} {
		r := httptest.NewRequest("POST", "/api/vitale/serial", nil)
		r.Host = "127.0.0.1:14400"
		if tc.origin != "" {
			r.Header.Set("Origin", tc.origin)
		}
		w := httptest.NewRecorder()
		NewServer(orchestrator.New(orchestrator.Deps{Cards: fakeVitaleCards{err: tc.err}}), nil, nil).routes().ServeHTTP(w, r)
		if w.Code != tc.status || !strings.Contains(w.Body.String(), tc.want) {
			t.Errorf("%v : %d %s", tc.err, w.Code, w.Body)
		}
	}
}

func TestReadVitale(t *testing.T) {
	for _, tc := range []struct {
		err    error
		origin string
		status int
		want   string
	}{
		{nil, "", 200, `"nirNum":"1750199999999"`},
		{nil, "", 200, `"droitsAMO":{"start":"2014-01-02"},"couvertures":[]}`}, // ni mutuelle ni AMC
		{nil, "", 200, `"birthDate":"1950-19-01"`},
		{&domain.CardError{Code: 0xF011, Text: "absente"}, "", 409, `"0xF011"`},
		{domain.ErrCardAPINotReady, "", 503, "error"},
		{nil, "https://exemple.fr", 403, ""},
	} {
		r := httptest.NewRequest("POST", "/api/vitale/read", nil)
		r.Host = "127.0.0.1:14400"
		if tc.origin != "" {
			r.Header.Set("Origin", tc.origin)
		}
		w := httptest.NewRecorder()
		NewServer(orchestrator.New(orchestrator.Deps{Cards: fakeVitaleCards{err: tc.err}}), nil, nil).routes().ServeHTTP(w, r)
		if w.Code != tc.status || !strings.Contains(w.Body.String(), tc.want) {
			t.Errorf("%v : %d %s", tc.err, w.Code, w.Body)
		}
	}
}
