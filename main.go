package main

import (
	"bufio"
	"errors"
	"fmt"
	"os"
	"strconv"
	"strings"
)

// Room représente une pièce dans la fourmilière.
type Room struct {
	Name           string
	X, Y           int
	IsStart, IsEnd bool
}

// Tunnel représente un tunnel entre deux pièces.
type Tunnel struct {
	Start, End string
}

// parseLine prend une ligne du fichier et renvoie une pièce, un tunnel, le nombre de fourmis ou une erreur.
func parseLine(line string) (*Room, *Tunnel, int, error) {
	// Supprime les espaces au début et à la fin de la ligne.
	line = strings.TrimSpace(line)

	// Ignore les lignes vides.
	if line == "" {
		return nil, nil, 0, nil
	}

	// Vérifie si la ligne contient des informations sur les fourmis.
	if antsCount, err := strconv.Atoi(line); err == nil {
		return nil, nil, antsCount, nil
	}

	// Vérifie si la ligne contient un tunnel.
	if strings.Count(line, "-") == 1 {
		tunnelParts := strings.Split(line, "-")
		if len(tunnelParts) != 2 {
			return nil, nil, 0, errors.New("Format de tunnel invalide: " + line)
		}

		return nil, &Tunnel{Start: tunnelParts[0], End: tunnelParts[1]}, 0, nil
	}

	// Vérifie si la ligne contient des informations sur une pièce.
	parts := strings.Fields(line)
	if len(parts) == 3 {
		x, err := strconv.Atoi(parts[1])
		if err != nil {
			return nil, nil, 0, err
		}

		y, err := strconv.Atoi(parts[2])
		if err != nil {
			return nil, nil, 0, err
		}

		return &Room{Name: parts[0], X: x, Y: y}, nil, 0, nil
	}

	return nil, nil, 0, errors.New("Format de ligne invalide: " + line)
}

// parseFile lit le fichier, extrait les informations sur les pièces, tunnels et le nombre de fourmis.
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
	var isStart, isEnd bool

	// Parcours chaque ligne du fichier.
	for scanner.Scan() {
		line := scanner.Text()

		// Vérifie si la ligne commence par "##start" ou "##end".
		if strings.HasPrefix(line, "##start") {
			isStart = true
			isEnd = false
		} else if strings.HasPrefix(line, "##end") {
			isStart = false
			isEnd = true
		} else if strings.HasPrefix(line, "#") {
			// Gère les commentaires.
		} else {
			// Parse les pièces et les tunnels.
			room, tunnel, antCount, err := parseLine(line)
			if err != nil {
				return nil, nil, 0, err
			}

			if room != nil {
				// Vérifie si la pièce est la pièce de départ ou de destination.
				if isStart {
					room.IsStart = true
				} else if isEnd {
					room.IsEnd = true
				}

				rooms = append(rooms, *room)
			} else if tunnel != nil {
				tunnels = append(tunnels, *tunnel)
			}

			// Met à jour le nombre total de fourmis uniquement si c'est la première ligne qui indique le nombre de fourmis.
			if antCount > 0 && antsCount == 0 {
				antsCount = antCount
			}
		}
	}

	if err := scanner.Err(); err != nil {
		return nil, nil, 0, err
	}

	// Vérifie si au moins une pièce de départ et une pièce de destination ont été spécifiées.
	startCount := 0
	endCount := 0
	for i := range rooms {
		if rooms[i].IsStart {
			startCount++
		}
		if rooms[i].IsEnd {
			endCount++
			if endCount > 1 {
				return nil, nil, 0, errors.New("Plus d'une pièce de destination spécifiée.")
			}
		}
	}

	if startCount == 0 || endCount == 0 {
		return nil, nil, 0, errors.New("Aucune pièce de départ ou pièce de destination spécifiée.")
	}
	if antsCount == 0 {
		return nil, nil, 0, errors.New("le nombre dee fourmies ne doit pas etre 0")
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
