// Essai manuel de la fenêtre de saisie du code porteur.
// N'affiche jamais le code : seulement sa longueur.
//
//	go run ./examples/pinentry -timeout 30s -retries 3
package main

import (
	"context"
	"flag"
	"log"
	"time"

	"vitaleng/internal/pinentry"
)

func main() {
	timeout := flag.Duration("timeout", time.Minute, "fermeture automatique de la fenêtre")
	retries := flag.Int("retries", 0, "essais restants affichés (0 : non affiché)")
	flag.Parse()

	ctx, cancel := context.WithTimeout(context.Background(), *timeout)
	defer cancel()

	pin, err := pinentry.New().AskPIN(ctx, pinentry.Request{Retries: *retries})
	if err != nil {
		log.Fatal(err)
	}
	defer pinentry.Wipe(pin)
	log.Printf("code porteur saisi : %d chiffres", len(pin))
}
