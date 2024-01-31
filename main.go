package main

import (
	"fmt"
	"os"
	f "v2/moveants"
	p "v2/testinput"
)

func main() {
	args := os.Args
	if len(args) == 2 {
		numberOfAnts, antFarm, fileContent, shouldReturn := p.ParseFile(args[1])
		if shouldReturn {
			return
		}
		fmt.Println(fileContent)
		paths, err := f.FindPaths(antFarm)

		if err != nil {
			fmt.Println(err)
			fmt.Println("No path found")
			return
		}

		f.MoveAnts(paths, numberOfAnts)
	} else {
		fmt.Println("[USAGE] ")
	}


	
}
