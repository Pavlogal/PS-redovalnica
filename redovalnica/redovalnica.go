// Paket redovalnica zagotavlja preprost register ocen študentov in nekaj
// pomožnih funkcij, ki so uporabne za oblikovanje izpisov in enotno
// testiranje. Paket je majhen namenoma in primeren za uporabo iz
// ukazne aplikacije ali enotnih testov.
//
// Ključne lastnosti:
//   - Ocene so celoštevilske vrednosti v območju 0..10. Funkcija DodajOceno
//     ob neveljavnih ocenah izpiše obvestilo in ocene ne doda.
//   - IzpisVsehOcen vrne besedilni izpis vseh študentov in njihovih ocen (enostavno
//     preverljivo v testih).
//   - IzpisiKoncniUspeh pripravi besedilni povzetek končnega uspeha študentov
//     na podlagi notranje izračunanega povprečja.
package redovalnica

import (
	"fmt"
	"strings"
)

// Student predstavlja študenta z imenom (Ime), priimkom (Priimek) in z
// nič ali več ocenami (Ocene).
type Student struct {
	Ime     string
	Priimek string
	Ocene   []int
}

// StOcen je najmanjše število ocen potrebnih za pričakovan pozitivni izpis
// (privzeta vrednost = 2). Če ima študent manj ocen, bo `povprecje` vrnil
// 0.0 (neuspeh), tudi če je povprečje višje od mejnega praga.
var StOcen = 2

// MinOcena in MaxOcena določata dovoljene meje ocen. Privzeto so nastavljene
// na 0 in 10.
var MinOcena = 0
var MaxOcena = 10

// DodajOceno doda novo oceno študentu z dano vpisno številko. Če ocena ni
// v območju MinOcena..MaxOcena izpiše se sporočilo in ocena ni dodana. Če vpisna številka
// ne obstaja, se izpiše opozorilo in nič se ne spremeni.
func DodajOceno(studenti map[string]Student, vpisnaStevilka string, ocena int) {
	if ocena < MinOcena || ocena > MaxOcena {
		fmt.Println("neveljavna ocena")
		return
	}
	s, ok := studenti[vpisnaStevilka]
	if !ok {
		fmt.Printf("študenta %s ni v slovarju\n", vpisnaStevilka)
		return
	}
	s.Ocene = append(s.Ocene, ocena)
	studenti[vpisnaStevilka] = s
}

func povprecje(studenti map[string]Student, vpisnaStevilka string) float64 {
	s, ok := studenti[vpisnaStevilka]
	if !ok {
		return -1.0
	}
	var sum float64 = 0
	var count float64 = 0
	for _, ocena := range s.Ocene {
		sum += float64(ocena)
		count += 1.0
	}
	var avg float64 = sum / count

	// Če študent nima dovolj ocen, je neuspešen
	if len(s.Ocene) < StOcen {
		return 0.0
	}

	// Privzeta meja za pozitivno povprečje je 6
	if avg < (float64(MaxOcena)-float64(MinOcena))/2 {
		return 0.0
	}
	return avg
}

// IzpisVsehOcen vrne tekstovni izpis vseh vpisanih študentov in njihovih ocen.
// Namenjena je kot izvožena funkcija, ki omogoča uporabo v drugih paketih in
// olajša testiranje.
func IzpisVsehOcen(studenti map[string]Student) string {
	if len(studenti) == 0 {
		return "Ni vpisanih studentov."
	}
	var sb strings.Builder
	sb.WriteString("REDOVALNICA:\n")
	for k, v := range studenti {
		sb.WriteString(fmt.Sprintf("%v - %v %v: %v\n", k, v.Ime, v.Priimek, v.Ocene))
	}
	return sb.String()
}

// Funkcija za izpis končnega uspeha
// IzpisiKoncniUspeh vrne tekstovni izpis končnih uspehov za vse studente.
// Uporablja skrito funkcijo povprecje.
func IzpisiKoncniUspeh(studenti map[string]Student) string {
	if len(studenti) == 0 {
		return "Ni vpisanih studentov."
	}
	var sb strings.Builder
	for id, student := range studenti {
		povp := povprecje(studenti, id)
		line := fmt.Sprintf("%s %s: povprečna ocena %.1f -> ", student.Ime, student.Priimek, povp)
		sb.WriteString(line)
		if povp >= 0.9*(float64(MaxOcena)-float64(MinOcena)) {
			sb.WriteString("Odličen študent!\n")
		} else if povp >= 0.6*(float64(MaxOcena)-float64(MinOcena)) {
			sb.WriteString("Povprečen študent\n")
		} else {
			sb.WriteString("Neuspešen študent\n")
		}
	}
	return sb.String()
}
