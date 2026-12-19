package pyx

import (
	"encoding/json"
	"slices"
	"testing"

	"vitaleng/internal/domain"
	"vitaleng/internal/pyx/models"
)

func TestActs(t *testing.T) {
	src := `{"acts":[
	 {"date":"20230208","cod":"G","mtHon":26.5,"dep":"D","nuit":"O","ald":"N","dents":[11,12]},
	 {"date":"2023-02-08","cod":"CCAM","ccam":"YYYY010","actPha":"10","mod":"F U","qte":2,"coef":1.5}]}`
	var in models.Actes
	if err := json.Unmarshal([]byte(src), &in); err != nil {
		t.Fatal(err)
	}
	acts, err := Acts(in.Prestations)
	if err != nil {
		t.Fatal(err)
	}
	g := acts[0]
	if g.Code != "G" || g.CCAM || g.Fee != 2650 || g.Quantity != 1 || g.Coef != domain.CoefOne ||
		!g.Night || g.ALD || g.ExpenseQualifier != "D" || !slices.Equal(g.Teeth, []int{11, 12}) ||
		g.Date.Format("2006-01-02") != "2023-02-08" {
		t.Errorf("NGAP : %+v", g)
	}
	c := acts[1]
	if c.Code != "YYYY010" || !c.CCAM || c.ActivityPhase != "10" || c.Quantity != 2 || c.Coef != 150 ||
		!slices.Equal(c.Modifiers, []string{"F", "U"}) {
		t.Errorf("CCAM : %+v", c)
	}
}

func TestActErrors(t *testing.T) {
	d := models.Date{}
	_ = d.UnmarshalJSON([]byte(`"2023-02-08"`))
	for name, p := range map[string]models.ActesPrestation{
		"sans code":       {Date: d},
		"CCAM sans code":  {Date: d, Code: "CCAM"},
		"sans date":       {Code: "G"},
		"5 modificateurs": {Date: d, CodeCCAM: "YYYY010", ModificateursCCAM: "ABCDE"},
	} {
		if _, err := Act(p); err == nil {
			t.Errorf("%s : erreur attendue", name)
		}
	}
}
