package ssv

import (
	"sync"

	"github.com/Appirit/sv-apissv9.git/pkg/apissv9"

	"vitaleng/internal/adapter/initflag"
	"vitaleng/internal/domain"
)

// ErrNotReady : API SSV pas encore initialisées (ou en échec)
var ErrNotReady = domain.ErrCardAPINotReady

// Options de chargement des API SSV (vide = valeurs par défaut du wrapper)
type Options struct {
	SesamIni string // chemin du sesam.ini, défaut ./data/sesam.ini
}

// Runtime : cycle de vie des API SSV.
// Démarrage en tâche de fond (SSV_InitLIB2 peut être long) ; State donne l'état d'initialisation.
type Runtime struct {
	*initflag.Flag
	ini   string     // chemin du sesam.ini
	iniMu sync.Mutex // une modification du sesam.ini à la fois
}

// Start charge et initialise les API SSV sans bloquer l'appelant
func Start(o Options) *Runtime {
	return &Runtime{ini: iniPath(o), Flag: initflag.Start(ErrNotReady, func() error {
		return apissv9.NewSsv(&apissv9.SsvOptions{
			SesamIniFilename: o.SesamIni,
			NoLazyInit:       true, // InitLIB2 immédiat : l'erreur éventuelle remonte ici
		})
	})}
}

// Idle : API SSV non demandées, l'état reste NotInitialized
func Idle(o Options) *Runtime {
	return &Runtime{ini: iniPath(o), Flag: initflag.Idle(ErrNotReady)}
}

func iniPath(o Options) string {
	if o.SesamIni == "" {
		return defaultSesamIni
	}
	return o.SesamIni
}

// Close décharge les API SSV si elles ont été initialisées
func (r *Runtime) Close() {
	r.Stop(apissv9.Finalize)
}
