package moveants

import (
	"errors"
	test "v2/testinput"
)

func FindPaths(antFarm test.AntFarm) ([]test.Path, error) {
	visited := make(map[string]bool)
	paths := [][]string{}

	// Recursive function to find paths
	var findPathsRecursive func(currentRoom string, path []string)
	findPathsRecursive = func(currentRoom string, path []string) {
		visited[currentRoom] = true
		path = append(path, currentRoom)
		if currentRoom == antFarm.End.Name {
			newPath := make([]string, len(path))
			copy(newPath, path)

			// Check if newPath shares any room with existing paths
			newPathHasSharedRoom := false
			matchingPathIndex := 0
			for i, existingPath := range paths {
				for _, room := range newPath {
					if room != antFarm.Start.Name && room != antFarm.End.Name && contains(existingPath, room) {
						newPathHasSharedRoom = true
						matchingPathIndex = i
						break
					}
				}
				if newPathHasSharedRoom {
					break
				}
			}

			// Only append newPath if it does not share any room with existing paths
			if !newPathHasSharedRoom {
				paths = append(paths, newPath)
			} else if len(paths[matchingPathIndex]) > len(newPath) {
				paths[matchingPathIndex] = newPath
			}
		} else {
			for _, tunnel := range antFarm.Links {
				if tunnel.From == currentRoom && !visited[tunnel.To] {
					findPathsRecursive(tunnel.To, path)
				} else if tunnel.To == currentRoom && !visited[tunnel.From] {
					findPathsRecursive(tunnel.From, path)
				}
			}
		}
		visited[currentRoom] = false
	}

	findPathsRecursive(antFarm.Start.Name, []string{})
	SortPaths(paths)

	if len(paths) != 0 {
		return StringToRoom(paths, antFarm), nil
	}
	return StringToRoom(paths, antFarm), errors.New("")
}

// Contains checks if a slice contains a string
func contains(slice []string, str string) bool {
	for _, item := range slice {
		if item == str {
			return true
		}
	}
	return false
}
func SortPaths(Paths [][]string) {
	for i := 0; i < len(Paths)-1; {
		if len(Paths[i]) > len(Paths[i+1]) {
			tmp := Paths[i]
			Paths[i] = Paths[i+1]
			Paths[i+1] = tmp
			i = 0
		} else {
			i++
		}
	}
}

func StringToRoom(Paths [][]string, antFarm test.AntFarm) []test.Path {
	var PathsRoom []test.Path

	for _, path := range Paths {
		_rooms := []test.Room{}
		for _, room := range path {
			if room != antFarm.Start.Name {
				_rooms = append(_rooms, antFarm.Rooms[room])
			}
		}
		PathsRoom = append(PathsRoom, test.Path{Rooms: _rooms})
	}
	return PathsRoom
}
