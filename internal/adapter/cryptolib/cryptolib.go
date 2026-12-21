package cryptolib

import (
	"context"
	"errors"

	cryptolibcps "github.com/Appirit/sv-cryptolibcps.git"

	"vitaleng/internal/adapter/initflag"
	"vitaleng/internal/adapter/ssv"
)

// ErrNotReady : Cryptolib CPS pas encore initialisée (ou en échec)
var ErrNotReady = errors.New("Cryptolib CPS non initialisée")

// Runtime : cycle de vie de la Cryptolib CPS
type Runtime struct {
	*initflag.Flag
	crypto *cryptolibcps.ContextExtend // valide si l'état est Initialized
}

// Start charge et initialise la Cryptolib CPS sans bloquer l'appelant.
// Les API SSV initialisent elles aussi la Cryptolib : leur démarrage est attendu,
// mais leur échec n'empêche pas celui de la Cryptolib.
func Start(sv *ssv.Runtime) *Runtime {
	r := &Runtime{}
	r.Flag = initflag.Start(ErrNotReady, func() (err error) {
		_ = sv.Wait(context.Background())
		// AlreadyInitialized absent : initialise la Cryptolib, ou l'accepte déjà initialisée par les SSV
		r.crypto, err = cryptolibcps.NewCrypto(nil, nil)
		return err
	})
	return r
}

// Close décharge la Cryptolib CPS si elle a été initialisée ; à appeler avant ssv.Runtime.Close
func (r *Runtime) Close() {
	r.Stop(func() { r.crypto.Finalize() })
}
