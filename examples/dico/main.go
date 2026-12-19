// Exemple : traduction de codes Sesam-Vitale en libellés.
//
// À lancer depuis la racine du projet : go run ./examples/dico
// Le programme se place dans ./testdata et lit la table data/dictionnaires.json.
package main

import (
	"fmt"
	"log"
	"os"

	"vitaleng/internal/dico"
)

func main() {
	if err := os.Chdir("..\\..\\testdata"); err != nil {
		log.Fatalf("lancer depuis la racine du projet : %v", err)
	}

	d, err := dico.Load(dico.DefaultPath)
	if err != nil {
		log.Fatal(err)
	}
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
