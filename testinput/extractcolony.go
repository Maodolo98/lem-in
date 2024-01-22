package testinput

import (
	"errors"
	"strings"
)

func ExtractAntFarmInfo(lines []string) (AntFarm, error) {
	antFarm := AntFarm{}
	allRooms := map[string]Room{}

	for i := 0; i < len(lines); i++ {
		line := lines[i]

		// Ignorer les lignes vides
		if line == "" {
			continue
		}

		// Vérifier si la ligne commence par "##"
		if strings.HasPrefix(line, "##") {
			if line == "##start" || line == "##end" {
				roomType := "start"
				if line == "##end" {
					roomType = "end"
				}

				// Vérifier si la ligne suivante existe
				if i+1 != len(lines) {
					i++
					line = lines[i]
					room, err := ExtractRoom(line)
					if err != nil {
						return antFarm, err
					}

					// Assigner la salle de départ ou de fin
					if roomType == "start" {
						antFarm.Start = room

					} else {
						antFarm.End = room

					}

					allRooms[room.Name] = room
				} else {
					return antFarm, errors.New("ERREUR : format de données invalide, pas de salle trouvée après " + roomType)
				}
			}
		} else if !strings.HasPrefix(line, "#") {
			// Vérifier si la ligne contient un lien
			if strings.Contains(line, "-") {
				link, err := ExtractLink(line)
				if err != nil {
					return antFarm, err
				}

				_, fromExist := allRooms[link.From]
				_, toExist := allRooms[link.To]

				// Vérifier si le lien est valide et non en double
				if fromExist && toExist && !HaveDuplicateLink(link, antFarm.Links) {
					if link.To == antFarm.End.Name {
						link.To = "end"
					}
					antFarm.Links = append(antFarm.Links, link)
				} else {
					return antFarm, errors.New("ERREUR : format de données invalide, lien mal formaté ou en double")
				}
			} else {
				// Si la ligne ne commence pas par "#", elle doit être une salle
				room, err := ExtractRoom(line)
				if err != nil {
					return antFarm, err
				}
				allRooms[room.Name] = room
			}
		}
	}

	newRooms := make(map[string]Room)

	// Copy elements excluding the specified key
	for key, value := range allRooms {
		if key != antFarm.End.Name {
			newRooms[key] = value
		}
	}
	newRooms["end"] = allRooms[antFarm.End.Name]
	//fmt.Println(antFarm.Links)

	//fmt.Println(newRooms)

	// Assigner les salles à la ferme de fourmis
	// delete(allRooms,antFarm.Start.Name)
	//delete(allRooms, antFarm.End.Name)
	//allRooms[antFarm.End.Name] = antFarm.End
	//fmt.Println(allRooms)
	antFarm.Rooms = newRooms

	return antFarm, nil
}
