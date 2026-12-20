package config

import (
	"vitaleng/internal/adapter/ssv"
	"vitaleng/internal/domain"
)

// Configuration du poste
type Config struct {
	Listen  string // adresse d'écoute, toujours sur 127.0.0.1
	Adri    AdriConfig
	Ssv     ssv.Options            // chargement des API SSV (sesam.ini, bibliothèques)
	Billing domain.BillingSettings // paramètres de facturation par défaut
}

// Accès au téléservice ADRi
type AdriConfig struct {
	Endpoint string
}

// Charge la configuration (fichier, puis surcharge par l'environnement)
func Load() (Config, error) {
	return Config{Listen: "127.0.0.1:14000"}, nil
}
