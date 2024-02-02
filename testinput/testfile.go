package testinput

import (
	"bufio"
	"fmt"
	"os"
	"strconv"
	"strings"
)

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

	// Parcourir chaque ligne du fichier
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		lines = append(lines, line)
		fileContent += line + "\n"
	}

	// Vérifier si le fichier est vide
	if len(lines) == 0 {
		return 0, AntFarm{}, "", true
	}
	k := 0
	arg0 := ""
	for arg0 == "" {
		arg0 = lines[k]
		k++
	}
	// Extraire le nombre de fourmis
	numberOfAnts, err := strconv.Atoi(arg0)
	if err != nil {
		fmt.Println("ERREUR : invalid data format")
		return 0, AntFarm{}, "", true
	}
	if numberOfAnts <= 0 {
		fmt.Println("ERROR: invalid data format")
		return 0, AntFarm{}, "", true
	}

	// Extraire les informations de la ferme de fourmis
	antFarm, err := ExtractAntFarmInfo(lines[k:])
	if err != nil {
		fmt.Println(err.Error())
		return 0, AntFarm{}, "", true
	}

	// Vérifier si les salles de départ et de fin sont présentes
	if antFarm.Start.Name == "" || antFarm.End.Name == "" {
		fmt.Println("ERREUR : data format, no start || no end  room found")
		return 0, AntFarm{}, "", true
	}

	return numberOfAnts, antFarm, fileContent, false
}

// HaveDuplicateLink vérifie si un lien existe déjà dans la liste des liens pour éviter les doublons.
func HaveDuplicateLink(link Link, links []Link) bool {
	for _, existingLink := range links {
		if (existingLink.From == link.From && existingLink.To == link.To) || (existingLink.To == link.From && existingLink.From == link.To) {
			return true
		}
	}
	return false
}
