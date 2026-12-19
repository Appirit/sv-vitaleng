package models

import (
	"encoding/json"
	"strings"
	"testing"
)

func TestInRoundTrip(t *testing.T) {
	src := `{"actes":{"acts":[{"date":"20230208","cod":"G","qte":1,"mtHon":26.5,"dep":"D","dents":[11,12],"nuit":"O","ald":"N"}],
	 "rmb":{"tpAmoAuto":true},"trt":{"natAuto":"10"},"forcages":{"X":"1"}},
	 "cv":{"ben":{"dateNais":"1970-19-01"}},"dmp":{"doc_n":[{"docId":"a"},{"docId":"b"}]}}`
	var in In
	if err := json.Unmarshal([]byte(src), &in); err != nil {
		t.Fatal(err)
	}
	p := in.Actes.Prestations[0]
	if p.Date.Format("2006-01-02") != "2023-02-08" || !p.Nuit.Bool() || p.ALD != Non || p.QualificatifDepense != DepEntenteDirecte {
		t.Fatalf("lecture : %+v", p)
	}
	if in.Actes.Assurance.Nature != NatMaladie || !in.Actes.Remboursement.TPAMO.Bool() || len(in.Dmp.Docs) != 2 {
		t.Fatal("sections")
	}
	out, _ := json.Marshal(in)
	s := string(out)
	for _, w := range []string{`"date":"2023-02-08"`, `"nuit":true`, `"ald":false`, `"dateNais":"1970-19-01"`, `"forcages":{"X":"1"}`} {
		if !strings.Contains(s, w) {
			t.Errorf("absent : %s dans %s", w, s)
		}
	}
	if strings.Contains(s, "urg") || strings.Contains(s, "cvi") {
		t.Errorf("champs vides non omis : %s", s)
	}
}
