package moveants

import (
	"fmt"
	"strconv"
	"sync"
	test "v2/testinput"
)

var numberOfAnts int
var antFarm test.AntFarm
var tunnelLocks map[string]*sync.Mutex
var i int
var Ants []test.Ant

type Tunnel struct {
	Lock sync.Mutex
}

var isError bool

func Move(fileName string) {
	//var Ants []test.Ant
	//antFarm.Rooms["7"]=antFarm.End

	numberOfAnts, antFarm, _, isError = test.ParseFile(fileName)

	//ants:=make(numberOfAnts,test.Ant)

	if isError {
		//fmt.Println("Erreur lors de la lecture du fichier.")
		return
	}

	//initilization of all ants to the startRomm

	//println(len(Ants))

	//initializeTunnels(antFarm.Links)
	Ants = initilization(numberOfAnts)

	//constructions des link dans le programme
	// ways:=makepaths(antFarm)

	// fmt.Println(ways)
	//fmt.Println(Ants)

	//voisinage := MakeNeighboor(antFarm)

	// Utiliser un WaitGroup pour attendre la fin de toutes les goroutines
	//var wg sync.WaitGroup
	var ant test.Ant
//fmt.Println(antFarm.Links)
	//for i<3{

	//fmt.Println(Ants)

	//for i<=3{

	for _, ant = range Ants {
		moveAnt(ant, antFarm)
	}

}

// Fonction pour déplacer une fourmi
func moveAnt(ant test.Ant, antfarm test.AntFarm) {

	//fmt.Println(antfarm.Links)

	enterTunnel(ant, antFarm.Links)

}

func initializeTunnels(links []test.Link) {
	tunnelLocks = make(map[string]*sync.Mutex) // Utiliser *sync.Mutex ici
	for _, link := range links {
		key := link.From + "-" + link.To
		tunnelLocks[key] = &sync.Mutex{} // Utiliser sync.Mutex{} ici
	}
}

// Fonction pour qu'une fourmi sorte d'un tunnel
func exitTunnel(ant test.Ant, link test.Link) {
	key := link.From + "-" + link.To
	tunnelLocks[key].Unlock()
	// Logique après le passage dans le tunnel
}

// Fonction pour qu'une fourmi entre dans un tunnel en évitant les conflits
func enterTunnel(ant test.Ant, links []test.Link) {
	var keys []string
	var temp string = ""

	for _, link := range links {
		keys = append(keys, link.From+"-"+link.To)
	}
	//fmt.Println(antFarm)

	for _, key := range keys {
		if key == "" {

		}
		for _, room := range antFarm.Rooms {
			if IsLinked(ant.CurrentRoom, room) && !room.State && temp == "" {
				room.State = true
				ant.CurrentRoom = room
				antFarm.Rooms[ant.CurrentRoom.Name] = room
				fmt.Printf("L%v-%v ", ant.Name, room.Name)
				temp = ant.Name
			
			}
		}

	}
}

// func FindOptimalPath(ant int, antfarm test.AntFarm) []test.Path {
// 	paths := []test.Path{}
// 	//rooms:=[]test.Room{}

// 	rooms := antfarm.Rooms
// 	for _, room := range rooms {
// 		paths = append(paths, FindPath(room))
// 	}
// 	return paths
// }

// func FindPath(startRoom test.Room) test.Path {
// 	paths := []test.Path{}

// 	return paths[0]
// }

func initilization(numberOfAntst int) []test.Ant {
	var Ants []test.Ant
	for i := 0; i < numberOfAnts; i++ {
		ant := test.Ant{}
		name := strconv.Itoa(i + 1)
		ant.Name = name
		antFarm.Start.State = true

		ant.CurrentRoom = antFarm.Start
		antFarm.Rooms[antFarm.Start.Name] = ant.CurrentRoom
		//fmt.Println(antFarm.Start.State)
		Ants = append(Ants, ant)
	}
	antFarm.Start.Presence = numberOfAnts
	return Ants
}

func IsLinked(room1 test.Room, room2 test.Room) bool {

	for _, link := range antFarm.Links {
		if (link.From == room1.Name || link.From == room2.Name) && (link.To == room2.Name || link.To == room1.Name) {
			return true
		}
	}
	return false
}
