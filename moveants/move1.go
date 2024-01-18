package moveants

import (
	"fmt"
	"strconv"
	test "v2/testinput"
)

var numberOfAnts int
var antFarm test.AntFarm

var isError bool

func Move(fileName string) {
	//var Ants []test.Ant

	numberOfAnts, antFarm, _, isError = test.ParseFile(fileName)

	//ants:=make(numberOfAnts,test.Ant)

	if isError {
		//fmt.Println("Erreur lors de la lecture du fichier.")
		return
	}

	//initilization of all ants to the startRomm

	Ants:=initilization(numberOfAnts)

	//fmt.Println(Ants)
	
	fmt.Println(Ants)
	// for i := 0; i < numberOfAnts; i++ {
	// 	FindOptimalPath(i+1, antFarm)
	// }

}

func FindOptimalPath(ant int, antfarm test.AntFarm) []test.Path {
	paths := []test.Path{}
	//rooms:=[]test.Room{}

	rooms := antfarm.Rooms
	for _, room := range rooms {
		paths = append(paths, FindPath(room))
	}
	return paths
}

func FindPath(startRoom test.Room) test.Path {
	paths := []test.Path{}

	return paths[0]
}

func initilization(numberOfAntst int) []test.Ant{
	var Ants []test.Ant
	for i := 0; i < numberOfAnts; i++ {
		ant := test.Ant{}
		name:=strconv.Itoa(i+1)
		ant.Name=name
		antFarm.Start.State=true
		ant.CurrentRoom=&antFarm.Start
		//fmt.Println(ant.CurrentRoom.State)
		Ants = append(Ants,ant)
	}

	return Ants
}
