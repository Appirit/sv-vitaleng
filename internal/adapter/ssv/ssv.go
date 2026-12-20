package ssv

import (
	"context"
	"errors"
	"sync/atomic"

	"github.com/Appirit/sv-apissv8.git/pkg/apissv8"
)

// ErrNotReady : API SSV pas encore initialisées (ou en échec)
var ErrNotReady = errors.New("API SSV non initialisées")

// Options de chargement des API SSV (vide = valeurs par défaut du wrapper)
type Options struct {
	SesamIni string // chemin du sesam.ini, défaut ./sesam.ini
	LibDir   string // répertoire des bibliothèques, défaut lib (Windows)
}

// Runtime : cycle de vie des API SSV.
// Démarrage en tâche de fond (SSV_InitLIB2 peut être long) ; Ready passe à vrai
// dès que l'initialisation a réussi.
type Runtime struct {
	ready atomic.Bool
	done  chan struct{}
	err   error // valide après fermeture de done
}

// Start charge et initialise les API SSV sans bloquer l'appelant
func Start(o Options) *Runtime {
	r := &Runtime{done: make(chan struct{})}
	go func() {
		defer close(r.done)
		r.err = apissv8.NewSsv(&apissv8.SsvOptions{
			SesamIniFilename: o.SesamIni,
			LibPathname:      o.LibDir,
			NoLazyInit:       true, // InitLIB2 immédiat : l'erreur éventuelle remonte ici
		})
		if r.err == nil {
			r.ready.Store(true)
		}
	}()
	return r
}

// Ready indique si les API SSV sont initialisées et utilisables
func (r *Runtime) Ready() bool {
	return r.ready.Load()
}

// Err renvoie l'erreur d'initialisation (nil tant que le démarrage est en cours)
func (r *Runtime) Err() error {
	select {
	case <-r.done:
		return r.err
	default:
		return nil
	}
}

// Wait attend la fin de l'initialisation ; nil si les API sont prêtes
func (r *Runtime) Wait(ctx context.Context) error {
	select {
	case <-r.done:
		return r.err
	case <-ctx.Done():
		return ctx.Err()
	}
}

// Check : garde à placer avant tout appel aux API SSV
func (r *Runtime) Check() error {
	if r.Ready() {
		return nil
	}
	if err := r.Err(); err != nil {
		return errors.Join(ErrNotReady, err)
	}
	return ErrNotReady
}

// Close décharge les API SSV si elles ont été initialisées
func (r *Runtime) Close() {
	<-r.done
	if r.ready.Swap(false) {
		apissv8.Finalize()
	}
}
