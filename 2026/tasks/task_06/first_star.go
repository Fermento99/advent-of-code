package task_06

import (
	"strconv"
)

func GetGridCenter(lightsGrid map[string][]string) string {
	currentNodes := map[string]bool{}

	for node, neighbours := range lightsGrid {
		if len(neighbours) == 2 {
			currentNodes[node] = true
		}
	}

	visited := map[string]bool{}

	for len(currentNodes) != 1 {
		nextNodes := map[string]bool{}

		for node := range currentNodes {
			visited[node] = true
			for _, neighbour := range lightsGrid[node] {
				if !visited[neighbour] {
					nextNodes[neighbour] = true
				}
			}
		}

		currentNodes = nextNodes
	}

	var result string

	for node := range currentNodes {
		result = node
	}

	return result
}

func FirstStar(lines []string) int {
	lightGrid := GetLightsGrid(lines)
	centerNode := GetGridCenter(lightGrid)

	centerNodeValue, err := strconv.Atoi(centerNode)

	if err != nil {
		panic(err)
	}

	return centerNodeValue
}
