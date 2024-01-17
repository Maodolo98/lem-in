package testinput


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