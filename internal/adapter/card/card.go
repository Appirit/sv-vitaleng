package card

import (
	"context"
	"errors"
	"log"
	"strings"
	"sync"

	"github.com/Appirit/sv-apissv9.git/pkg/apicr"
	"github.com/Appirit/sv-apissv9.git/pkg/apissv9"

	"vitaleng/internal/adapter/ssv"
	"vitaleng/internal/domain"
	"vitaleng/internal/pinentry"
)

// Codes retour de SSV_LireCartePS relatifs au code porteur
const (
	crWrongPIN    apicr.SsvCR = 0xF003 // code porteur erroné
	crPINRequired apicr.SsvCR = 0xFF21 // code porteur non renseigné
)

// Saisie locale du code porteur : le code ne transite jamais par l'UI web.
// Implémenté par pinentry.Dialog (fenêtre native du poste).
type PinPrompter interface {
	AskPIN(ctx context.Context, req pinentry.Request) ([]byte, error)
}

// Lecture Vitale / CPS via les wrappers.
// PC/SC et API SV non réentrants : une goroutine propriétaire sérialise les accès.
type Reader struct {
	cmds chan func()
	pin  PinPrompter
	sv   *ssv.Runtime

	cpsMu   sync.Mutex // une seule lecture CPS, donc une seule saisie de code, à la fois
	lireCPS func(pin []byte) ([]byte, apicr.SsvCR)
	// groupe 3, absent de la réponse de lireCPS ; sans code porteur
	identifierCPS func() ([]byte, apicr.SsvCR)
	numSerieCPS   func() (string, apicr.SsvCR)
}

func New(sv *ssv.Runtime, pin PinPrompter) *Reader {
	r := &Reader{cmds: make(chan func()), pin: pin, sv: sv,
		lireCPS: lireCartePS, identifierCPS: identifierPorteurCPS, numSerieCPS: lireNumSerieCPS}
	go r.loop()
	return r
}

// Goroutine propriétaire du lecteur
func (r *Reader) loop() {
	for cmd := range r.cmds {
		cmd()
	}
}

// Exécute cmd dans la goroutine propriétaire et attend sa fin
func (r *Reader) run(cmd func()) {
	done := make(chan struct{})
	r.cmds <- func() { defer close(done); cmd() }
	<-done
}

// Première CPS trouvée ; pin nil : utilise le code déjà présenté à la carte
func lireCartePS(pin []byte) ([]byte, apicr.SsvCR) {
	return apissv9.SSV_LireCartePS(nil, pin)
}

// Porteur de la CPS ; nom de lecteur vide : détection automatique
func identifierPorteurCPS() ([]byte, apicr.SsvCR) {
	return apissv9.SSV_IdentifierPorteurCarteCPS("")
}

// N° de série de la CPS ; nom de lecteur vide : détection automatique
func lireNumSerieCPS() (string, apicr.SsvCR) {
	return apissv9.SSV_LireNumSerieCarteCPS("")
}

// Lit la carte Vitale : un bénéficiaire par entrée de la carte
func (r *Reader) ReadVitale(ctx context.Context) ([]domain.Beneficiary, error) {
	if err := r.sv.Check(); err != nil {
		return nil, err
	}
	return nil, nil
}

// Lit la CPS : une entrée par situation de facturation.
// Le code porteur n'est demandé que si la carte l'exige, puis redemandé s'il est erroné.
// Un code n'est jamais présenté deux fois : la carte se bloque après trois codes erronés.
func (r *Reader) ReadCPS(ctx context.Context) ([]domain.Practitioner, error) {
	// API non prêtes : inutile de demander le code porteur
	if err := r.sv.Check(); err != nil {
		return nil, err
	}
	r.cpsMu.Lock()
	defer r.cpsMu.Unlock()
	if err := ctx.Err(); err != nil {
		return nil, err // requête abandonnée pendant l'attente
	}

	data, cr := r.presentPIN(nil)
	req := pinentry.Request{}
	for cr == crPINRequired || cr == crWrongPIN {
		if cr == crWrongPIN {
			req.Prompt = "Code porteur erroné. Saisissez-le à nouveau.\nAttention : la carte se bloque après 3 codes erronés."
		}
		pin, err := r.pin.AskPIN(ctx, req)
		if errors.Is(err, pinentry.ErrCanceled) {
			return nil, &domain.CardError{Text: err.Error()}
		}
		if err != nil {
			return nil, err
		}
		data, cr = r.presentPIN(pin)
	}
	if cr != 0 {
		return nil, &domain.CardError{Code: uint16(cr), Text: apicr.CrText(cr)}
	}
	situations, err := decodeCPS(data)
	if err != nil {
		return nil, err
	}
	r.addSerialNum(situations)
	r.addProfession(situations)
	return situations, nil
}

// Complète les situations avec le n° de série de la carte, sans les zéros ajoutés à gauche
// par l'API SSV : même format que la Cryptolib. Un échec est seulement journalisé.
func (r *Reader) addSerialNum(situations []domain.Practitioner) {
	var num string
	var cr apicr.SsvCR
	r.run(func() { num, cr = r.numSerieCPS() })
	if cr != 0 {
		log.Printf("CPS: serial number not read: %s", apicr.CrText(cr))
		return
	}
	num = strings.TrimLeft(num, "0")
	for i := range situations {
		situations[i].CPS.SerialNum = num
	}
}

// Complète les situations avec le code profession (groupe 3).
// Un échec est seulement journalisé : les situations de facturation restent utilisables.
func (r *Reader) addProfession(situations []domain.Practitioner) {
	var data []byte
	var cr apicr.SsvCR
	r.run(func() { data, cr = r.identifierCPS() })
	if cr != 0 {
		log.Printf("CPS: group 3 not read: %s", apicr.CrText(cr))
		return
	}
	code, err := decodeProfession(data, situations[0])
	if err != nil {
		log.Printf("CPS: group 3 ignored: %v", err)
		return
	}
	for i := range situations {
		situations[i].ProfessionCode = code
	}
}

// Lit la CPS avec ce code porteur, qui est effacé dans tous les cas.
// Il ne remonte jamais vers l'orchestrateur ni vers l'API.
func (r *Reader) presentPIN(pin []byte) (data []byte, cr apicr.SsvCR) {
	defer pinentry.Wipe(pin)
	r.run(func() { data, cr = r.lireCPS(pin) })
	return data, cr
}
