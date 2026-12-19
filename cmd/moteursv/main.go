package main

import (
	"log"

	"vitaleng/internal/adapter/adri"
	"vitaleng/internal/adapter/billing"
	"vitaleng/internal/adapter/card"
	"vitaleng/internal/annex2"
	"vitaleng/internal/api"
	"vitaleng/internal/config"
	"vitaleng/internal/orchestrator"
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

	// Référentiels annexe II (données datées, versionnées)
	ref, err := annex2.Load(annex2.Embedded)
	if err != nil {
		log.Fatal(err)
	}

	// Moteur métier pur : règles + tarification
	engine := rules.NewEngine(ref, pricing.New(ref), catalog.All()...)

	// Orchestrateur branché sur les adaptateurs des wrappers
	orch := orchestrator.New(orchestrator.Deps{
		Cards:     card.New(),
		Rights:    adri.New(cfg.Adri.Endpoint),
		Evaluator: engine,
		Biller:    billing.New(),
		Settings:  cfg.Billing,
	})

	log.Fatal(api.NewServer(cfg.Listen, orch).ListenAndServe())
}
