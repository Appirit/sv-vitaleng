package cryptolib

import (
	"errors"
	"testing"
)

type fakeSession struct {
	accept bool
	logins []string
	closed bool
}

func (f *fakeSession) Login(pin []byte) bool {
	f.logins = append(f.logins, string(pin))
	return f.accept
}

func (f *fakeSession) Close() error {
	f.closed = true
	return nil
}

// La session reste ouverte si le code est accepté ; un code refusé n'est jamais représenté
func TestLogin(t *testing.T) {
	for _, accept := range []bool{true, false} {
		f := &fakeSession{accept: accept}
		got := login(func() (pinSession, error) { return f, nil }, []byte("1111"))
		if (got != nil) != accept || f.closed == accept || len(f.logins) != 1 || f.logins[0] != "1111" {
			t.Errorf("accepté %v : session %v, %+v", accept, got, f)
		}
	}
	if got := login(func() (pinSession, error) { return nil, errors.New("carte absente") }, []byte("1111")); got != nil {
		t.Errorf("carte absente : %v", got)
	}
}
