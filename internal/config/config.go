package config

import (
	"errors"
	"flag"
	"fmt"
	"os"
	"path/filepath"

	"vitaleng/internal/adapter/ssv"
	"vitaleng/internal/domain"
	"vitaleng/internal/pinentry"
)

// Configuration du poste
type Config struct {
	Listen string // adresse d'écoute, toujours sur 127.0.0.1
	Adri   AdriConfig
	Cwd    string // -cwd : chemin absolu du dossier de travail (lib, data), vide = défaut
	NoSsv  bool   // -nossv : ne pas initialiser les API SSV au démarrage
	Batch  string // -batch : batch lancé dès l'initialisation, voir BatchPath ; vide = aucun
	// -debugpin : code porteur présenté à la CPS dès l'initialisation de la Cryptolib, puis effacé ; débogage uniquement
	DebugPIN []byte
	Ssv      ssv.Options            // chargement des API SSV (sesam.ini, bibliothèques)
	Billing  domain.BillingSettings // paramètres de facturation par défaut
}

// Accès au téléservice ADRi
type AdriConfig struct {
	Endpoint string
}

// Charge la configuration, complétée par les paramètres de la ligne de commande.
// À appeler avant tout changement de dossier courant : -cwd peut être relatif.
func Load() (Config, error) {
	return parse(flag.NewFlagSet("vitaleng", flag.ExitOnError), os.Args[1:])
}

func parse(fs *flag.FlagSet, args []string) (Config, error) {
	cfg := Config{Listen: "127.0.0.1:14400"}
	fs.StringVar(&cfg.Cwd, "cwd", "", "`dossier` de travail, contenant lib et data")
	fs.BoolVar(&cfg.NoSsv, "nossv", false, "ne pas initialiser les API SSV au démarrage")
	fs.StringVar(&cfg.Batch, "batch", "start/run-default.bat", "`fichier` batch (.bat, .cmd) lancé dès l'initialisation")
	fs.Func("debugpin", "DEBUG : `code` porteur présenté à la CPS dès l'initialisation de la Cryptolib", func(s string) error {
		cfg.DebugPIN = []byte(s)
		return nil // contrôlé plus bas : une erreur ici ferait afficher le code
	})
	if err := fs.Parse(args); err != nil {
		return Config{}, err
	}
	if len(cfg.DebugPIN) > 0 && !pinentry.Valid(cfg.DebugPIN) {
		return Config{}, errors.New("-debugpin : le code porteur doit comporter 4 chiffres")
	}
	if fs.NArg() > 0 {
		return Config{}, fmt.Errorf("paramètre inattendu : %q (chemin avec espaces à mettre entre guillemets)", fs.Arg(0))
	}
	if cfg.Cwd != "" {
		path, err := filepath.Abs(cfg.Cwd)
		if err != nil {
			return Config{}, err
		}
		info, err := os.Stat(path)
		if err != nil {
			return Config{}, fmt.Errorf("dossier de travail introuvable : %w", err)
		}
		if !info.IsDir() {
			return Config{}, fmt.Errorf("dossier de travail : %s n'est pas un dossier", path)
		}
		cfg.Cwd = path
	}
	return cfg, nil
}

// BatchPath renvoie le chemin absolu du batch, vide si aucun n'est demandé.
// À appeler une fois dans le dossier de travail : un chemin relatif en part.
func (c Config) BatchPath() (string, error) {
	if c.Batch == "" {
		return "", nil
	}
	path, err := filepath.Abs(c.Batch)
	if err != nil {
		return "", err
	}
	info, err := os.Stat(path)
	if err != nil {
		return "", fmt.Errorf("batch introuvable : %w", err)
	}
	if info.IsDir() {
		return "", fmt.Errorf("batch : %s est un dossier", path)
	}
	return path, nil
}
