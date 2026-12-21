package api

import (
	"context"
	"encoding/json"
	"errors"
	"net/http/httptest"
	"strings"
	"testing"

	"vitaleng/internal/domain"
	"vitaleng/internal/orchestrator"
)

type fakeCards struct {
	orchestrator.CardReader
	err error
}

func (f fakeCards) ReadCPS(context.Context) ([]domain.Practitioner, error) {
	if f.err != nil {
		return nil, f.err
	}
	return []domain.Practitioner{{SituationNum: 1, LastName: "TESTEUR"}, {SituationNum: 2, LastName: "TESTEUR"}}, nil
}

func TestReadCPS(t *testing.T) {
	for _, tc := range []struct {
		err    error
		status int
		code   string
	}{
		{nil, 200, ""},
		{&domain.CardError{Code: 0xF001, Text: "absente"}, 409, "0xF001"},
		{errors.Join(domain.ErrCardAPINotReady, errors.New("DLL")), 503, ""},
		{errors.New("autre"), 500, ""},
	} {
		w := httptest.NewRecorder()
		s := NewServer(orchestrator.New(orchestrator.Deps{Cards: fakeCards{err: tc.err}}), nil, nil)
		s.routes().ServeHTTP(w, httptest.NewRequest("POST", "/api/cps/read", nil))

		var got struct {
			cpsResponse
			errorResponse
		}
		if err := json.Unmarshal(w.Body.Bytes(), &got); err != nil {
			t.Fatal(err)
		}
		if w.Code != tc.status || got.Code != tc.code || (got.Error == "") != (tc.err == nil) {
			t.Errorf("%v : %d %s", tc.err, w.Code, w.Body)
		}
		if tc.err == nil && (len(got.Situations) != 2 || got.Situations[0].SituationNum != 1 || got.Holder.LastName != "TESTEUR") {
			t.Errorf("situations : %s", w.Body)
		}
	}
}

// Le type 0 (cabinet ADELI) est transmis, mais omis sans n° de structure
func TestSituationStructureIdType(t *testing.T) {
	for num, want := range map[string]bool{"": false, "12345678": true} {
		p := domain.Practitioner{Structure: domain.StructureInfo{IdentNum: num}}
		b, err := json.Marshal(newSituationDTO(p))
		if err != nil {
			t.Fatal(err)
		}
		if strings.Contains(string(b), `"structureIdType":0`) != want {
			t.Errorf("n° %q : %s", num, b)
		}
	}
}
