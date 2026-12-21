package cryptolib

import (
	"context"
	"errors"
	"log"

	cryptolibcps "github.com/Appirit/sv-cryptolibcps.git"

	"vitaleng/internal/adapter/initflag"
	"vitaleng/internal/adapter/ssv"
	"vitaleng/internal/pinentry"
)

// ErrNotReady : Cryptolib CPS pas encore initialisée (ou en échec)
var ErrNotReady = errors.New("Cryptolib CPS non initialisée")

// Runtime : cycle de vie de la Cryptolib CPS
type Runtime struct {
	*initflag.Flag
	crypto *cryptolibcps.ContextExtend // valide si l'état est Initialized
	// session connectée par le code de Start, nil sinon : la CPS est déconnectée à la fermeture
	// de la dernière session, celle-ci reste donc ouverte jusqu'à Close
	session pinSession
}

// Session sur une CPS ; implémentée par cryptolibcps.Pkcs11SessionExtend
type pinSession interface {
	Login(pin []byte) bool
	Close() error
}

// Start charge et initialise la Cryptolib CPS sans bloquer l'appelant.
// Les API SSV initialisent elles aussi la Cryptolib : leur démarrage est attendu,
// mais leur échec n'empêche pas celui de la Cryptolib.
//
// pin (débogage, vide = aucun) est présenté une seule fois à la CPS dès l'initialisation, puis effacé ;
// les API SSV réutilisent ensuite ce code. Un échec est journalisé sans faire échouer l'initialisation.
// Prend possession de pin.
func Start(sv *ssv.Runtime, pin []byte) *Runtime {
	r := &Runtime{}
	r.Flag = initflag.Start(ErrNotReady, func() (err error) {
		defer pinentry.Wipe(pin)
		_ = sv.Wait(context.Background())
		// AlreadyInitialized absent : initialise la Cryptolib, ou l'accepte déjà initialisée par les SSV
		r.crypto, err = cryptolibcps.NewCrypto(nil, nil)
		if err != nil {
			return err
		}
		if len(pin) > 0 {
			r.session = login(func() (pinSession, error) { return r.crypto.NewFromFirstTokenRessource() }, pin)
		}
		return nil
	})
	return r
}

// login présente le code à la CPS ; renvoie la session connectée, à garder ouverte, ou nil
func login(open func() (pinSession, error), pin []byte) pinSession {
	session, err := open()
	if err != nil {
		log.Printf("DEBUG: PIN not presented to the CPS: %v", err)
		return nil
	}
	if !session.Login(pin) {
		log.Print("DEBUG: PIN refused by the CPS")
		session.Close()
		return nil
	}
	log.Print("DEBUG: PIN accepted by the CPS")
	return session
}

// Close décharge la Cryptolib CPS si elle a été initialisée ; à appeler avant ssv.Runtime.Close
func (r *Runtime) Close() {
	r.Stop(func() {
		if r.session != nil {
			r.session.Close()
		}
		r.crypto.Finalize()
	})
}
