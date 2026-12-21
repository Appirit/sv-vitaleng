package pinentry

import (
	"context"
	"testing"
)

type countPrompter int

func (c *countPrompter) AskPIN(context.Context, Request) ([]byte, error) {
	*c++
	return nil, ErrCanceled
}

func TestPreset(t *testing.T) {
	var next countPrompter
	code := []byte("1111")
	p := NewPreset(code, &next)

	canceled, cancel := context.WithCancel(t.Context())
	cancel()
	if _, err := p.AskPIN(canceled, Request{}); err == nil {
		t.Fatal("contexte annulé : erreur attendue, sans consommer le code")
	}

	pin, err := p.AskPIN(t.Context(), Request{})
	if err != nil || string(pin) != "1111" || next != 0 {
		t.Fatalf("première demande : %v, %d", err, next)
	}
	Wipe(pin)
	if string(code) != "\x00\x00\x00\x00" {
		t.Error("une copie du code n'a pas été effacée")
	}

	if pin, err := p.AskPIN(t.Context(), Request{}); pin != nil || err != ErrCanceled || next != 1 {
		t.Errorf("deuxième demande : %v, %d", err, next)
	}
}
