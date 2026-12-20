package main

import (
	"context"
	"log"
	"os"
	"path/filepath"

	annexe2 "github.com/Appirit/sv-annexe2.git"

	"vitaleng/internal/adapter/adri"
	"vitaleng/internal/adapter/billing"
	"vitaleng/internal/adapter/card"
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

	os.Chdir(must(filepath.Abs(`../../../testdata`))) // tous les outils nécessaires sont dans ce dossier
	// log de l'URL écoutée
	log.Printf("VITALENG listening on %s", cfg.Listen)
	// API SSV : démarrage immédiat en tâche de fond, sv.Ready() passe à vrai dès qu'elles sont initialisées
	sv := ssv.Start(cfg.Ssv)
	go func() {
		if err := sv.Wait(context.Background()); err != nil {
			log.Printf("SSV API: initialization failed: %v", err)
			return
		}
		log.Print("SSV API: initialized")
	}()

	// Référentiels annexe II (données datées, versionnées)
	ref, err := annexe2.Open(annexe2.Embedded)
	if err != nil {
		log.Fatal(err)
	}

	// Moteur métier pur : règles + tarification
	engine := rules.NewEngine(ref, pricing.New(ref), catalog.All()...)

	// Orchestrateur branché sur les adaptateurs des wrappers
	orch := orchestrator.New(orchestrator.Deps{
		Cards:     card.New(sv, pinentry.New()), // code porteur saisi localement, hors UI web
		Rights:    adri.New(cfg.Adri.Endpoint),
		Evaluator: engine,
		Biller:    billing.New(sv),
		Settings:  cfg.Billing,
	})

	err = api.NewServer(cfg.Listen, orch).ListenAndServe()
	sv.Close() // SSV_TermLIB avant de sortir (log.Fatal ne joue pas les defer)
	log.Fatal(err)
}

// must retourne la première valeur si l'erreur est nil, sinon elle termine le programme.
func must[T any](val T, err error) T {
	if err != nil {
		log.Println("***********************************************************")
		log.Fatal(err)
	}
	return val
}
