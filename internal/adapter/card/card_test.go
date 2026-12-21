package card

import (
	"context"
	"errors"
	"slices"
	"testing"

	"github.com/Appirit/sv-apissv9.git/pkg/apicr"

	"vitaleng/internal/adapter/initflag"
	"vitaleng/internal/adapter/ssv"
	"vitaleng/internal/domain"
	"vitaleng/internal/pinentry"
)

// Saisies successives simulées ; annulation quand il n'y en a plus
type fakePrompter struct {
	codes []string
	given [][]byte
}

func (f *fakePrompter) AskPIN(context.Context, pinentry.Request) ([]byte, error) {
	if len(f.codes) == 0 {
		return nil, pinentry.ErrCanceled
	}
	pin := []byte(f.codes[0])
	f.codes = f.codes[1:]
	f.given = append(f.given, pin)
	return pin, nil
}

func TestReadCPS(t *testing.T) {
	for _, tc := range []struct {
		name      string
		codes     []string      // saisies de l'utilisateur
		results   []apicr.SsvCR // codes retour successifs de l'API
		presented []string      // codes attendus par l'API, "" = nil
		wantCode  uint16
		wantErr   bool
	}{
		{name: "code déjà présenté", results: []apicr.SsvCR{0}, presented: []string{""}},
		{name: "code demandé", codes: []string{"1111"}, results: []apicr.SsvCR{0xFF21, 0}, presented: []string{"", "1111"}},
		{name: "code erroné puis correct", codes: []string{"1111", "2222"}, results: []apicr.SsvCR{0xFF21, 0xF003, 0}, presented: []string{"", "1111", "2222"}},
		{name: "code erroné puis annulation", codes: []string{"1111"}, results: []apicr.SsvCR{0xFF21, 0xF003}, presented: []string{"", "1111"}, wantErr: true},
		{name: "carte bloquée", codes: []string{"1111", "2222"}, results: []apicr.SsvCR{0xFF21, 0xF002}, presented: []string{"", "1111"}, wantErr: true, wantCode: 0xF002},
		{name: "carte absente", codes: []string{"1111"}, results: []apicr.SsvCR{0xF001}, presented: []string{""}, wantErr: true, wantCode: 0xF001},
	} {
		t.Run(tc.name, func(t *testing.T) {
			sv := &ssv.Runtime{Flag: initflag.Start(ssv.ErrNotReady, func() error { return nil })}
			sv.Wait(t.Context())
			prompter := &fakePrompter{codes: tc.codes}
			r := New(sv, prompter)
			var presented []string
			r.lireCPS = func(pin []byte) ([]byte, apicr.SsvCR) {
				presented = append(presented, string(pin))
				cr := tc.results[len(presented)-1]
				if cr != 0 {
					return nil, cr
				}
				return cpsData(holderGroup(), situationGroup(1)), 0
			}

			got, err := r.ReadCPS(t.Context())
			if !slices.Equal(presented, tc.presented) {
				t.Errorf("codes présentés : %q, attendu %q", presented, tc.presented)
			}
			for _, pin := range prompter.given {
				if string(pin) != "\x00\x00\x00\x00" {
					t.Error("code porteur non effacé")
				}
			}
			if !tc.wantErr {
				if err != nil || len(got) == 0 {
					t.Fatalf("%v, %v", got, err)
				}
				return
			}
			var cardErr *domain.CardError
			if !errors.As(err, &cardErr) || cardErr.Code != tc.wantCode || got != nil {
				t.Fatalf("%v, %#v", got, err)
			}
		})
	}
}

func TestReadCPSNotReady(t *testing.T) {
	prompter := &fakePrompter{codes: []string{"1111"}}
	_, err := New(ssv.Idle(), prompter).ReadCPS(t.Context())
	if !errors.Is(err, domain.ErrCardAPINotReady) || len(prompter.given) != 0 {
		t.Fatalf("%v, %d saisies", err, len(prompter.given))
	}
}
