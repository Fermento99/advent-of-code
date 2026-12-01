package task_01

func GetCountMap(lines []string) map[string]int {
	countMap := make(map[string]int)

	for _, line := range lines {
		if (countMap[line] == 0) {
			countMap[line] = 1 
		} else {
			countMap[line]++
		}
	}

	return countMap
}