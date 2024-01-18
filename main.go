package main

import (
	mve "v2/moveants"
)

func main() {
	fileName := "exemple00.txt"

	// Appel de la fonction ParseFile pour obtenir les résultats.
	//numberOfAnts, antFarm, _, isError := test.ParseFile(fileName)

	mve.Move(fileName)
	// Vérification des erreurs éventuelles.
	// if isError {
	// 	//fmt.Println("Erreur lors de la lecture du fichier.")
	// 	return
	// }

	// // Affichage des résultats.
	// fmt.Printf("Nombre de fourmis : %d\n", numberOfAnts)
	// //fmt.Printf("Contenu du fichier :\n%s", fileContent)

	// // Affichage des informations sur la ferme de fourmis.
	// fmt.Printf("\nInformations sur la ferme de fourmis :\n")
	// fmt.Printf("Salle de départ : %+v\n", antFarm.Start)
	// fmt.Printf("Salle de fin : %+v\n", antFarm.End)

	// // Affichage des liens.
	// fmt.Println("Liens :")
	// for _, link := range antFarm.Links {
	// 	fmt.Printf("%s-%s\n", link.From, link.To)
	// }

	// // Affichage des salles.
	// fmt.Println("Salles :")
	// for _, room := range antFarm.Rooms {
	// 	//fmt.Printf("%+v\n", room.Name)
	// 	fmt.Println(room.Name, room.X,room.Y)
	// }
}
