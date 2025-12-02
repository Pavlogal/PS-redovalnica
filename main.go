package main

import (
	"context"
	"fmt"
	"log"
	"os"

	cli "github.com/urfave/cli/v3"

	"github.com/Pavlogal/PS-redovalnica/redovalnica"
)

func main() {
	// Uporabimo cli.Command in ga poženemo z Run — to je stil, ki ga
	// predlagate (ni potrebe po cli.App). Vse sporočila so v slovenščini.
	cmd := &cli.Command{
		Name:  "redovalnica",
		Usage: "Preprosta aplikacija za delo z ocenami študentov",
		Flags: []cli.Flag{
			&cli.IntFlag{Name: "stOcen", Value: 2, Usage: "najmanjše število ocen potrebnih za pozitivno oceno"},
			&cli.IntFlag{Name: "minOcena", Value: 0, Usage: "najmanjša možna ocena"},
			&cli.IntFlag{Name: "maxOcena", Value: 10, Usage: "največja možna ocena"},
		},
		Action: func(ctx context.Context, cmd *cli.Command) error {
			// Dostop do vrednosti preko metode Int na ukazu
			stOcen := cmd.Int("stOcen")
			minOcena := cmd.Int("minOcena")
			maxOcena := cmd.Int("maxOcena")

			if minOcena > maxOcena {
				return fmt.Errorf("minOcena (%d) ne more biti večja od maxOcena (%d)", minOcena, maxOcena)
			}
			if stOcen < 0 {
				return fmt.Errorf("stOcen ne sme biti negativno")
			}

			// Nastavimo konfiguracijo v paket redovalnica tako, da
			// paketne funkcije uporabljajo vrednosti, ki jih poda uporabnik.
			redovalnica.StOcen = stOcen
			redovalnica.MinOcena = minOcena
			redovalnica.MaxOcena = maxOcena

			fmt.Printf("Konfiguracija: stOcen=%d minOcena=%d maxOcena=%d\n\n", stOcen, minOcena, maxOcena)

			studenti := map[string]redovalnica.Student{
				"63210001": {Ime: "Ana", Priimek: "Novak", Ocene: []int{10, 9, 8}},
				"63210002": {Ime: "Boris", Priimek: "Kralj", Ocene: []int{6, 7, 5, 8}},
				"63210003": {Ime: "Janez", Priimek: "Novak", Ocene: []int{4, 5, 3, 5}},
			}

			fmt.Println(redovalnica.IzpisVsehOcen(studenti))
			fmt.Println(redovalnica.IzpisiKoncniUspeh(studenti))

			return nil
		},
	}

	if err := cmd.Run(context.Background(), os.Args); err != nil {
		log.Fatal(err)
	}
}
