package task_01

import (
	"strconv"
)

type Entry struct {
	key   string
	value int
}

func FindTopThree(countMap map[string]int) [3]string {
	topThree := make([]Entry, 3)

	for key, value := range countMap {
		var tempEntry Entry
		currentEntry := Entry{key, value}

		for i := 0; i < 3 && currentEntry.value > 0; i++ {
			if currentEntry.value > topThree[i].value {
				tempEntry = topThree[i]
				topThree[i] = currentEntry
				currentEntry = tempEntry
			}
		}
	}

	return [3]string{topThree[0].key, topThree[1].key, topThree[2].key}
}

func FirstStar(lines []string) string {
	countMap := GetCountMap(lines)

	topThree := FindTopThree(countMap)
	idProduct := 1

	for _, value := range topThree {
		parsed, _ := strconv.Atoi(value)
		idProduct *= parsed
	}

	return strconv.Itoa(idProduct)
}
