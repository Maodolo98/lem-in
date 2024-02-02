package testinput

import (
	"errors"
	"fmt"
	"os"
	"strings"
)

func ExtractAntFarmInfo(lines []string) (AntFarm, error) {
	antFarm := AntFarm{}
	allRooms := map[string]Room{}
	var comptstart int
	var comptEnd int

	// Parcours les lignes
	for i := 0; i < len(lines); i++ {
		line := lines[i]
		// Ignore les lignes vides
		if line == "" {
			continue
		}

		// Vérifie les balises spéciales "##"
		if strings.HasPrefix(line, "##") {
			if line == "##start" {
				comptstart++

				// Traitement de la salle de départ
				if i+1 != len(lines) {
					i++
					line = lines[i]
					if line == "##start" {
						comptstart++
					}
					for strings.HasPrefix(line, "#") || (line == "") {
						i++
						line = lines[i]
					}
					
					room, err := ExtractRoom(line)
					if err != nil {
						return antFarm, errors.New("ERREUR : format de données invalide, salle mal formatée")
					}
					antFarm.Start = room
					if value, exists := allRooms[room.Name]; exists {
						fmt.Println("duplication de Rooms ", value)
						os.Exit(0)
					}
					allRooms[room.Name] = room
				} else {
					return antFarm, errors.New("ERREUR : format de données invalide, aucune salle de départ trouvée")
				}
			} else if line == "##end" {
				// Traitement de la salle de fin
				comptEnd++
				if i+1 != len(lines) {
					i++
					line = lines[i]
					if line == "##end" {
						comptEnd++
					}
					for strings.HasPrefix(line, "#") || (line == "") {
						i++
						line = lines[i]
					}
					room, err := ExtractRoom(line)
					if err != nil {
						return antFarm, errors.New("ERREUR : format de données invalide, salle mal formatée")
					}
					antFarm.End = room
					if value, exists := allRooms[room.Name]; exists {
						fmt.Println("duplication de Rooms ", value)
						os.Exit(0)
					}
					allRooms[room.Name] = room
				} else {
					return antFarm, errors.New("ERREUR : format de données invalide, aucune salle de fin trouvée")
				}
			}
		} else {
			// Traitement des salles et des liens
			if !strings.HasPrefix(line, "#") {
				if strings.Contains(line, "-") {
					// Traitement des liens
					link, err := ExtractLink(line)
					if err != nil {
						return antFarm, errors.New("ERROR: invalid data format")
					}
					_, fromExist := allRooms[link.From]
					_, toExist := allRooms[link.To]
					if fromExist && toExist {
						if !HaveDuplicateLink(link, antFarm.Links) {
							antFarm.Links = append(antFarm.Links, link)
						} else {
							return antFarm, errors.New("ERREUR : format de données invalide, liens en double")
						}
					} else {
						return antFarm, errors.New("ERROR: invalid data format")
					}
				} else {
					// Traitement des salles
				
					room, err := ExtractRoom(line)
					if err != nil {
						return antFarm, errors.New("ERREUR : format de données invalide, salle mal formatée")
					}
					if value, exists := allRooms[room.Name]; exists {
						fmt.Println("duplication de Rooms ", value)
						os.Exit(0)
					}
					allRooms[room.Name] = room
				}
			}
		}
	}

	if comptEnd > 1 || comptstart > 1 {
		fmt.Println("errueur nombre de room start or end")
		os.Exit(0)
	}
	// Attribution des salles à la ferme de fourmis
	antFarm.Rooms = allRooms
	return antFarm, nil
}
