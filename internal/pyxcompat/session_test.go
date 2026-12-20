package pyxcompat

import (
	"testing"

	"vitaleng/internal/domain"
)

// La session courante est unique et conservée d'un appel à l'autre
func TestCurrentSessionKept(t *testing.T) {
	st := NewStore(domain.BillingSettings{Place: "cabinet"})
	var first *Session
	st.With(func(ss *Session) {
		first = ss
		ss.Input.Acts = append(ss.Input.Acts, domain.Act{})
	})
	st.With(func(ss *Session) {
		if ss != first || len(ss.Input.Acts) != 1 {
			t.Error("session courante non conservée")
		}
		if ss.Input.Settings.Place != "cabinet" {
			t.Error("paramètres du poste non repris")
		}
	})
	st.Reset()
	st.With(func(ss *Session) {
		if ss == first || len(ss.Input.Acts) != 0 {
			t.Error("session courante non réinitialisée")
		}
		if ss.Input.Settings.Place != "cabinet" {
			t.Error("paramètres du poste non repris après réinitialisation")
		}
	})
}
