package main

import (
	"bufio"
	"errors"
	"fmt"
	"os"
	"strconv"
	"strings"
)

type Room struct {
	Name           string
	X, Y           int
	IsStart, IsEnd bool
}

type Tunnel struct {
	Start, End string
}

func parseLine(line string) (*Room, *Tunnel, int, error) {
	parts := strings.Fields(line)
	if len(parts) == 0 {
		return nil, nil, 0, errors.New("Ligne vide")
	}

	switch parts[0] {
	case "##start", "##end":
		return nil, nil, 0, nil // Ignore les lignes spéciales dans cette fonction.
	case "#":
		return nil, nil, 0, nil // Ignore les commentaires.
	default:
		if len(parts) == 3 && parts[1] != "L" {
			x, errX := strconv.Atoi(parts[1])
			y, errY := strconv.Atoi(parts[2])
			if errX != nil || errY != nil {
				return nil, nil, 0, errors.New("Erreur de conversion des coordonnées")
			}
			return &Room{Name: parts[0], X: x, Y: y}, nil, 0, nil
		} else if len(parts) == 1 {
			// Cas où la ligne contient uniquement le nombre de fourmis.
			antsCount, err := strconv.Atoi(parts[0])
			if err != nil {
				return nil, nil, 0, errors.New("Erreur de conversion du nombre de fourmis")
			}
			return nil, nil, antsCount, nil
		} else if len(parts) == 3 && parts[1] == "-" {
			return nil, &Tunnel{Start: parts[0], End: parts[2]}, 0, nil
		} else {
			return nil, nil, 0, errors.New("Format de ligne non reconnu")
		}
	}
}
func parseFile(fileName string) ([]Room, []Tunnel, int, error) {
	file, err := os.Open(fileName)
	if err != nil {
		return nil, nil, 0, err
	}
	defer file.Close()

	scanner := bufio.NewScanner(file)
	var rooms []Room
	var tunnels []Tunnel
	var antsCount int

	var startSpecified, endSpecified bool
	var isFirstLine = true

	for scanner.Scan() {
		line := scanner.Text()

		if strings.HasPrefix(line, "##start") {
			startSpecified = true
			endSpecified = false
		} else if strings.HasPrefix(line, "##end") {
			startSpecified = false
			endSpecified = true
		} else if strings.HasPrefix(line, "#") {
			// Ignore les commentaires.
		} else {
			// Si c'est la première ligne, essayez de la traiter comme le nombre de fourmis.
			if isFirstLine {
				antsCount, err = strconv.Atoi(line)
				if err != nil {
					return nil, nil, 0, errors.New("Erreur de conversion du nombre de fourmis")
				}
				isFirstLine = false
				continue
			}

			// Sinon, traitez la ligne comme une pièce ou un tunnel.
			room, tunnel, _, err := parseLine(line)
			if err != nil {
				return nil, nil, 0, err
			}

			if room != nil {
				if startSpecified {
					room.IsStart = true
				} else if endSpecified {
					room.IsEnd = true
				}
				rooms = append(rooms, *room)
			} else if tunnel != nil {
				tunnels = append(tunnels, *tunnel)
			}
		}
	}

	if err := scanner.Err(); err != nil {
		return nil, nil, 0, err
	}

	if !startSpecified || !endSpecified {
		return nil, nil, 0, errors.New("Pièce de départ ou pièce de destination manquante ou mal spécifiée.")
	}

	if isFirstLine {
		return nil, nil, 0, errors.New("Le nombre de fourmis est manquant.")
	}

	return rooms, tunnels, antsCount, nil
}

func main() {
	// Remplacez "test.txt" par le nom de votre fichier de test.
	rooms, tunnels, antsCount, err := parseFile("exemple00.txt")
	if err != nil {
		fmt.Println("ERROR:", err)
		return
	}

	fmt.Println("Rooms:")
	for _, room := range rooms {
		fmt.Printf("%+v\n", room)
	}

	fmt.Println("\nTunnels:")
	for _, tunnel := range tunnels {
		fmt.Printf("%+v\n", tunnel)
	}

	fmt.Println("\nNumber of Ants:", antsCount)
}
