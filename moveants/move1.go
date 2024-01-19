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

	//constructions des link dans le programme 
	// ways:=makepaths(antFarm)

	// fmt.Println(ways)
	//fmt.Println(Ants)

	voisinage:=MakeNeighboor(antFarm)

	fmt.Println(voisinage,"\n\n\n")
	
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

func makepaths(antfarm test.AntFarm)[]test.Path{
	y:=antfarm.Rooms
	paths:=[]test.Path{}

	for _,x:=range(antfarm.Links){
		path:=test.Path{}
		path.Start=y[x.From]
		path.End=y[x.To]
		paths=append(paths, path)
	}
		return paths
}

func MakeNeighboor(antfarm test.AntFarm)map[string][]test.Neighboor{
	// for _, link := range antFarm.Links {
	// 		fmt.Printf("%s-%s\n", link.From, link.To)
	// 	}

	tab :=map[string][]test.Neighboor{}
	//var tabneight []test.Neighboor

	fmt.Println(antfarm.Links)
	for _,x:=range(antfarm.Rooms){
		tabneight:=[]test.Neighboor{}
		for i,y:=range(antFarm.Links){
			neigh:=test.Neighboor{}
			if x.Name==y.From{
				neigh.RoomName=y.To
				neigh.Cout=1
				//tabneight=append(tabneight,neigh)
				//continue
				}else{
					neigh.RoomName=y.To
					neigh.Cout=10+i
					//continue
				}
				tabneight=append(tabneight,neigh)
			}
		tab[x.Name]=tabneight
		//paths=append(paths, path)
	}
	//fmt.Println(tab)
	return tab
}