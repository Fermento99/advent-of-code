package task_06

import "strings"

func GetLightsGrid(lines []string) map[string][]string {
	lightGridNodes := map[string][]string{}

	for _, line := range lines {
		node, neighboursStr, _ := strings.Cut(line, "-")
		neighbours := strings.Split(neighboursStr, ",")

		lightGridNodes[node] = append(lightGridNodes[node], neighbours...)

		for _, neighbour := range neighbours {
			lightGridNodes[neighbour] = append(lightGridNodes[neighbour], node)
		}
	}

	return lightGridNodes
}
