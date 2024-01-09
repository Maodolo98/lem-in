package main

import (
	"bufio"
	"errors"
	"fmt"
	"os"
	"strconv"
	"strings"
)

// Ant représente une fourmi avec un nom.
type Ant struct {
	Name string
}

// Room représente une salle avec un nom, et des coordonnées X et Y.
type Room struct {
	Name string
	X    string
	Y    string
}

// Link représente un lien entre deux salles.
type Link struct {
	From string
	To   string
}

// AntFarm représente toute la ferme de fourmis, avec une salle de départ, une salle de fin, une carte de salles et des liens entre les salles.
type AntFarm struct {
	Start Room
	End   Room
	Rooms map[string]Room
	Links []Link
}

// ParseFile lit un fichier, extrait des informations, et renvoie le nombre de fourmis, un objet AntFarm, le contenu du fichier, et un statut d'erreur.
func ParseFile(fileName string) (int, AntFarm, string, bool) {
	file, err := os.Open(fileName)
	if err != nil {
		fmt.Println("Fichier introuvable")
		return 0, AntFarm{}, "", true
	}
	defer file.Close()

	scanner := bufio.NewScanner(file)

	var lines []string
	fileContent := ""

	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		lines = append(lines, line)
		fileContent += line + "\n"
	}

	if len(lines) == 0 {
		return 0, AntFarm{}, "", true
	}

	numberOfAnts, err := strconv.Atoi(lines[0])
	if err != nil || numberOfAnts <= 0 {
		fmt.Println("ERREUR : format de données invalide, nombre de fourmis invalide")
		return 0, AntFarm{}, "", true
	}

	antFarm, err := GetAntFarmInfos(lines[1:])
	if err != nil {
		fmt.Println(err.Error())
		return 0, AntFarm{}, "", true
	}

	if antFarm.Start.Name == "" || antFarm.End.Name == "" {
		fmt.Println("ERREUR : format de données invalide, salle de départ ou de fin manquante")
		return 0, AntFarm{}, "", true
	}

	return numberOfAnts, antFarm, fileContent, false
}

// GetAntFarmInfos extrait des informations sur la ferme de fourmis à partir des lignes données.
func GetAntFarmInfos(lines []string) (AntFarm, error) {
	antFarm := AntFarm{}
	allRooms := map[string]Room{}

	for i := 0; i < len(lines); i++ {
		line := lines[i]

		if line == "" {
			continue
		}

		if strings.HasPrefix(line, "##") {
			if line == "##start" || line == "##end" {
				roomType := "start"
				if line == "##end" {
					roomType = "end"
				}

				if i+1 != len(lines) {
					i++
					line = lines[i]
					room, err := GetRoom(line)
					if err != nil {
						return antFarm, err
					}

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
			if strings.Contains(line, "-") {
				link, err := GetLink(line)
				if err != nil {
					return antFarm, err
				}

				_, fromExist := allRooms[link.From]
				_, toExist := allRooms[link.To]

				if fromExist && toExist && !haveDuplicate(link, antFarm.Links) {
					antFarm.Links = append(antFarm.Links, link)
				} else {
					return antFarm, errors.New("ERREUR : format de données invalide, lien mal formaté ou en double")
				}
			} else {
				room, err := GetRoom(line)
				if err != nil {
					return antFarm, err
				}
				allRooms[room.Name] = room
			}
		}
	}

	antFarm.Rooms = allRooms
	return antFarm, nil
}

// GetRoom analyse une chaîne et renvoie un objet Room.
func GetRoom(s string) (Room, error) {
	ss := strings.Fields(s)
	room := Room{}

	if len(ss) == 3 {
		x, err1 := strconv.Atoi(ss[1])
		y, err2 := strconv.Atoi(ss[2])

		if err1 != nil || err2 != nil {
			return room, errors.New("ERREUR : format de données invalide, coordonnées de la salle mal formatées")
		}

		room.Name = ss[0]
		room.X = strconv.Itoa(x)
		room.Y = strconv.Itoa(y)
		return room, nil
	}

	return room, errors.New("ERREUR : format de données invalide, salle mal formatée")
}

// GetLink analyse une chaîne et renvoie un objet Link.
func GetLink(s string) (Link, error) {
	ss := strings.Split(s, "-")

	if len(ss) == 2 && ss[0] != ss[1] {
		return Link{
			From: ss[0],
			To:   ss[1],
		}, nil
	}

	return Link{}, errors.New("ERREUR : format de données invalide, lien mal formaté")
}

// haveDuplicate vérifie si un lien existe déjà dans la liste des liens pour éviter les doublons.
func haveDuplicate(link Link, links []Link) bool {
	for _, existingLink := range links {
		if (existingLink.From == link.From && existingLink.To == link.To) || (existingLink.To == link.From && existingLink.From == link.To) {
			return true
		}
	}
	return false
}

func main() {
	fileName := "exemple00.txt"

	// Appel de la fonction ParseFile pour obtenir les résultats.
	numberOfAnts, antFarm, fileContent, isError := ParseFile(fileName)

	// Vérification des erreurs éventuelles.
	if isError {
		fmt.Println("Erreur lors de la lecture du fichier.")
		return
	}

	// Affichage des résultats.
	fmt.Printf("Nombre de fourmis : %d\n", numberOfAnts)
	fmt.Printf("Contenu du fichier :\n%s", fileContent)

	// Affichage des informations sur la ferme de fourmis.
	fmt.Printf("\nInformations sur la ferme de fourmis :\n")
	fmt.Printf("Salle de départ : %+v\n", antFarm.Start)
	fmt.Printf("Salle de fin : %+v\n", antFarm.End)

	// Affichage des liens.
	fmt.Println("Liens :")
	for _, link := range antFarm.Links {
		fmt.Printf("%s - %s\n", link.From, link.To)
	}

	// Affichage des salles.
	fmt.Println("Salles :")
	for _, room := range antFarm.Rooms {
		fmt.Printf("%+v\n", room)
	}
}
