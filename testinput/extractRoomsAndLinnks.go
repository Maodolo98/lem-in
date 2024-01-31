package testinput

import (
	"errors"
	"strconv"
	"strings"
)

func ExtractRoom(s string) (Room, error) {
	ss := strings.Fields(s)
	room := Room{}

	// Vérifier si la ligne contient trois champs
	if len(ss) == 3 {
		roomName := ss[0]

		// Vérifier que la pièce ne commence pas par L ou #
		if strings.HasPrefix(roomName, "L") || strings.HasPrefix(roomName, "l") {
			return room, errors.New("ERREUR : format de données invalide, une pièce ne peut pas commencer par L ou #")
		}

		// Vérifier qu'il n'y a pas d'espace dans le nom de la pièce
		if strings.Contains(roomName, " ") {
			return room, errors.New("ERREUR : format de données invalide, une pièce ne peut pas contenir d'espace")
		}

		x, err1 := strconv.Atoi(ss[1])
		y, err2 := strconv.Atoi(ss[2])

		if err1 != nil || err2 != nil {
			return room, errors.New("ERREUR : format de données invalide, coordonnées de la salle mal formatées")
		}

		room.Name = roomName
		room.X = strconv.Itoa(x)
		room.Y = strconv.Itoa(y)
		return room, nil
	}

	return room, errors.New("ERREUR : format de données invalide, salle mal formatée")
}

// ExtractLink analyse une chaîne et renvoie un objet Link.
func ExtractLink(s string) (Link, error) {
	ss := strings.Split(s, "-")

	// Vérifier si la ligne contient deux champs distincts
	if len(ss) == 2 && ss[0] != ss[1] {
		return Link{
			From: ss[0],
			To:   ss[1],
		}, nil
	}

	return Link{}, errors.New("ERREUR : format de données invalide, lien mal formaté")
}
