// Exemple : traduction de codes Sesam-Vitale en libellés.
//
// go run ./examples/dico : le dictionnaire est embarqué dans ssvutils/dico.
package main

import (
	"fmt"

	"gitlab.pyxdev.fr/noyau/go-libs/ssvutils.git/dico"
)

func main() {
	d := dico.Default()
	fmt.Printf("%d dictionnaires, version %s\n\n", len(d.Names()), d.Version)

	show := func(name dico.Name, code string) {
		l, ok := d.Label(name, code)
		if !ok {
			l = "(inconnu)"
		}
		fmt.Printf("%-32s %-4s %s\n", name, code, l)
	}
	show(dico.CodeCivilite, "13")
	show(dico.CodeSpecialite, "1")
	show(dico.ModeExercice, "4")
	show(dico.CodeConventionnel, "1")
	show(dico.Qualite, "00")
	show(dico.CodeRegime, "02")

	// La zone tarifaire se lit selon la spécialité du PS.
	for _, spe := range []int{1, 24, 21} {
		l, _ := d.LabelZoneTarifaire(spe, 50)
		fmt.Printf("zone tarifaire 50, spécialité %-2d   %s\n", spe, l)
	}
}
