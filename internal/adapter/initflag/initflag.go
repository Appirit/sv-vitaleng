// Package initflag : état d'initialisation d'une bibliothèque native (SSV, Cryptolib CPS)
package initflag

import (
	"context"
	"errors"
	"sync/atomic"
)

// State : état d'initialisation d'une bibliothèque
type State int32

const (
	NotInitialized State = iota // jamais initialisée (ou en cours d'initialisation, ou déchargée)
	Failed                      // erreur d'initialisation, voir Flag.Err
	Initialized                 // initialisée et utilisable
)

func (s State) String() string {
	switch s {
	case NotInitialized:
		return "jamais initialisé"
	case Failed:
		return "erreur d'initialisation"
	case Initialized:
		return "initialisé"
	}
	return "état inconnu"
}

// Flag : état d'initialisation, lisible depuis toutes les goroutines
type Flag struct {
	state    atomic.Int32
	done     chan struct{}
	err      error // valide après fermeture de done
	notReady error
}

// Start lance init en tâche de fond et positionne l'état à la fin.
// notReady est l'erreur renvoyée par Check tant que l'état n'est pas Initialized.
func Start(notReady error, init func() error) *Flag {
	f := &Flag{done: make(chan struct{}), notReady: notReady}
	go func() {
		defer close(f.done)
		if f.err = init(); f.err != nil {
			f.state.Store(int32(Failed))
			return
		}
		f.state.Store(int32(Initialized))
	}()
	return f
}

// Idle renvoie un état définitivement NotInitialized : bibliothèque non demandée
func Idle(notReady error) *Flag {
	f := &Flag{done: make(chan struct{}), notReady: notReady}
	close(f.done)
	return f
}

// State renvoie l'état courant, sans attendre
func (f *Flag) State() State {
	return State(f.state.Load())
}

// Err renvoie l'erreur d'initialisation (nil tant que le démarrage est en cours)
func (f *Flag) Err() error {
	select {
	case <-f.done:
		return f.err
	default:
		return nil
	}
}

// Wait attend la fin de l'initialisation ; nil si elle a réussi
func (f *Flag) Wait(ctx context.Context) error {
	select {
	case <-f.done:
		return f.err
	case <-ctx.Done():
		return ctx.Err()
	}
}

// Check : garde à placer avant tout appel à la bibliothèque
func (f *Flag) Check() error {
	if f.State() == Initialized {
		return nil
	}
	if err := f.Err(); err != nil {
		return errors.Join(f.notReady, err)
	}
	return f.notReady
}

// Stop attend la fin de l'initialisation, puis appelle release si elle avait réussi.
// L'état repasse à NotInitialized ; un état Failed est conservé.
func (f *Flag) Stop(release func()) {
	<-f.done
	if f.state.CompareAndSwap(int32(Initialized), int32(NotInitialized)) {
		release()
	}
}
