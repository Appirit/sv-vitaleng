package initflag

import (
	"context"
	"errors"
	"testing"
)

var errNotReady = errors.New("non initialisée")

func TestInitialized(t *testing.T) {
	gate := make(chan struct{})
	f := Start(errNotReady, func() error { <-gate; return nil })

	// en cours : pas encore initialisée, et ce n'est pas une erreur d'initialisation
	if f.State() != NotInitialized || f.Err() != nil || !errors.Is(f.Check(), errNotReady) {
		t.Fatalf("en cours : %v, %v, %v", f.State(), f.Err(), f.Check())
	}
	close(gate)
	if err := f.Wait(context.Background()); err != nil {
		t.Fatal(err)
	}
	if f.State() != Initialized || f.Check() != nil {
		t.Fatalf("après init : %v, %v", f.State(), f.Check())
	}

	released := 0
	f.Stop(func() { released++ })
	f.Stop(func() { released++ })
	if released != 1 || f.State() != NotInitialized || !errors.Is(f.Check(), errNotReady) {
		t.Fatalf("après arrêt : %d, %v, %v", released, f.State(), f.Check())
	}
}

func TestFailed(t *testing.T) {
	cause := errors.New("DLL absente")
	f := Start(errNotReady, func() error { return cause })
	if err := f.Wait(context.Background()); err != cause {
		t.Fatal(err)
	}
	f.Stop(func() { t.Error("release appelée après un échec") })
	if err := f.Check(); f.State() != Failed || !errors.Is(err, errNotReady) || !errors.Is(err, cause) {
		t.Fatalf("après échec : %v, %v", f.State(), err)
	}
}

func TestWaitCanceled(t *testing.T) {
	gate := make(chan struct{})
	defer close(gate)
	f := Start(errNotReady, func() error { <-gate; return nil })
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if err := f.Wait(ctx); !errors.Is(err, context.Canceled) {
		t.Fatal(err)
	}
}

func TestIdle(t *testing.T) {
	f := Idle(errNotReady)
	if err := f.Wait(context.Background()); err != nil {
		t.Fatal(err)
	}
	f.Stop(func() { t.Error("release appelée sans initialisation") })
	if f.State() != NotInitialized || !errors.Is(f.Check(), errNotReady) {
		t.Fatalf("%v, %v", f.State(), f.Check())
	}
}
