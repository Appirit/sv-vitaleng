package models

import (
	"encoding/json"
	"testing"
)

func TestCentsCoef(t *testing.T) {
	for _, c := range []struct {
		in   string
		want int64
	}{
		{`26.5`, 2650}, {`"26,50"`, 2650}, {`26`, 2600}, {`0.07`, 7}, {`"-3.1"`, -310},
		{`".5"`, 50}, {`null`, 0}, {`""`, 0}, {`0.10`, 10}, {`1.230`, 123},
	} {
		var m Cents
		if err := json.Unmarshal([]byte(c.in), &m); err != nil || int64(m) != c.want {
			t.Errorf("Cents %s : %d (%v), attendu %d", c.in, m, err, c.want)
		}
		var k Coef
		if err := json.Unmarshal([]byte(c.in), &k); err != nil || int64(k) != c.want {
			t.Errorf("Coef %s : %d (%v), attendu %d", c.in, k, err, c.want)
		}
	}
	for _, bad := range []string{`1.234`, `"abc"`, `"--5"`, `"1.2.3"`, `true`} {
		var m Cents
		if err := json.Unmarshal([]byte(bad), &m); err == nil {
			t.Errorf("%s accepté : %d", bad, m)
		}
	}
	for v, want := range map[Cents]string{2650: "26.5", 2605: "26.05", 300: "3", -5: "-0.05", 0: "0"} {
		if b, _ := json.Marshal(v); string(b) != want {
			t.Errorf("Marshal %d : %s, attendu %s", v, b, want)
		}
	}
	var p ActesPrestation
	if err := json.Unmarshal([]byte(`{"mtHon":0.1,"coef":1.5}`), &p); err != nil || p.MontantHonoraires+p.MontantHonoraires+p.MontantHonoraires != 30 || p.Coefficient != 150 {
		t.Fatalf("prestation : %+v %v", p, err)
	}
}
