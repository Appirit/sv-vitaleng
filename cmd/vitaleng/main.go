package main

import (
	"context"
	"log"
	"net"
	"os"
	"os/exec"
	"sync/atomic"

	annexe2 "github.com/Appirit/sv-annexe2.git"

	"vitaleng/internal/adapter/adri"
	"vitaleng/internal/adapter/billing"
	"vitaleng/internal/adapter/card"
	"vitaleng/internal/adapter/cryptolib"
	"vitaleng/internal/adapter/initflag"
	"vitaleng/internal/adapter/ssv"
	"vitaleng/internal/api"
	"vitaleng/internal/config"
	"vitaleng/internal/orchestrator"
	"vitaleng/internal/pinentry"
	"vitaleng/internal/pricing"
	"vitaleng/internal/rules"
	"vitaleng/internal/rules/catalog"
)

// Point d'entrée : seul endroit qui assemble les dépendances
func main() {
	cfg, err := config.Load()
	if err != nil {
		log.Fatal(err)
	}

	log.Print("***********************")
	log.Print("*** VITALENG server ***")
	log.Print("***********************")

	// dossier de travail : contient tous les outils nécessaires (lib, data)
	if cfg.Cwd != "" {
		if err := os.Chdir(cfg.Cwd); err != nil {
			log.Fatal(err)
		}
	} else {
		os.Chdir(`../../../testdata`) // développement ; absent : reste dans le dossier de lancement
	}
	log.Printf("working directory: %s", must(os.Getwd()))
	batch := must(cfg.BatchPath()) // relatif au dossier de travail
	// port ouvert avant l'initialisation : le batch peut appeler le serveur dès son lancement
	ln := must(net.Listen("tcp", cfg.Listen))
	log.Printf("VITALENG listening on %s", cfg.Listen)

	// API SSV (sauf paramètre -nossv) puis Cryptolib CPS : pré-initialisées en tâche de fond, State() donne leur état
	sv := ssv.Idle(cfg.Ssv)
	if !cfg.NoSsv {
		sv = ssv.Start(cfg.Ssv)
	}
	if len(cfg.DebugPIN) > 0 {
		log.Print("DEBUG: PIN given on the command line (-debugpin), presented once to the CPS at startup")
	}
	// présente et efface le code de -debugpin
	crypto := cryptolib.Start(sv, cfg.DebugPIN)
	var quitting atomic.Bool // arrêt demandé : ne plus lancer le batch
	go func() {
		ready := true
		if cfg.NoSsv {
			log.Print("SSV API: disabled (-nossv)")
		} else {
			ready = logInit("SSV API", sv.Flag)
		}
		logInit("Cryptolib CPS", crypto.Flag)

		if batch == "" || quitting.Load() {
			return
		}
		if !ready {
			log.Printf("batch %s: not started, SSV API initialization failed", batch)
			return
		}
		runBatch(batch)
	}()

	// Référentiels annexe II (données datées, versionnées)
	ref, err := annexe2.Open(annexe2.Embedded)
	if err != nil {
		log.Fatal(err)
	}

	// Moteur métier pur : règles + tarification
	engine := rules.NewEngine(ref, pricing.New(ref), catalog.All()...)

	// Code porteur saisi localement, hors UI web
	// code de /api/debug/pin s'il y en a un, sinon fenêtre de saisie
	pin := pinentry.NewPreset(nil, pinentry.New())

	// Orchestrateur branché sur les adaptateurs des wrappers
	orch := orchestrator.New(orchestrator.Deps{
		Cards:     card.New(sv, pin),
		Rights:    adri.New(cfg.Adri.Endpoint),
		Evaluator: engine,
		Biller:    billing.New(sv),
		Settings:  cfg.Billing,
	})

	err = api.NewServer(orch, pin, sv).Serve(ln)
	quitting.Store(true)
	pin.Set(nil) // efface un code de débogage non utilisé
	crypto.Close()
	sv.Close() // SSV_TermLIB avant de sortir (log.Fatal ne joue pas les defer)
	if err != nil {
		log.Fatal(err)
	}
	log.Print("VITALENG stopped") // arrêt par /api/quit
}

// runBatch exécute le batch dans le dossier de travail et attend sa fin.
// Ses sorties s'affichent dans la console du serveur.
func runBatch(path string) {
	log.Printf("batch %s: started", path)
	cmd := exec.Command(path)
	cmd.Stdout, cmd.Stderr = os.Stdout, os.Stderr
	if err := cmd.Run(); err != nil {
		log.Printf("batch %s: %v", path, err)
		return
	}
	log.Printf("batch %s: done", path)
}

// logInit attend l'initialisation d'une bibliothèque et journalise son résultat ; vrai si elle a réussi
func logInit(name string, f *initflag.Flag) bool {
	if err := f.Wait(context.Background()); err != nil {
		log.Printf("%s: initialization failed: %v", name, err)
		return false
	}
	log.Printf("%s: initialized", name)
	return true
}

// must retourne la première valeur si l'erreur est nil, sinon elle termine le programme.
func must[T any](val T, err error) T {
	if err != nil {
		log.Println("***********************************************************")
		log.Fatal(err)
	}
	return val
}
