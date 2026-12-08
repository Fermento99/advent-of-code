package task_01

import "strconv"

func FindLastThree(countMap map[string]int) [3]string {
	lastThree := make([]Entry, 3)

	for key, value := range countMap {
		var tempEntry Entry
		currentEntry := Entry{key, value}

		for i := 0; i < 3 && currentEntry.value > 0; i++ {
			if currentEntry.value < lastThree[i].value || lastThree[i].value == 0 {
				tempEntry = lastThree[i]
				lastThree[i] = currentEntry
				currentEntry = tempEntry
			}
		}
	}

	return [3]string{lastThree[0].key, lastThree[1].key, lastThree[2].key}
}

func SecondStar(lines []string) string {
	countMap := GetCountMap(lines)

	lastThree := FindLastThree(countMap)
	idProduct := 1

	for _, value := range lastThree {
		parsed, _ := strconv.Atoi(value)
		idProduct *= parsed
	}

	return strconv.Itoa(idProduct)
}
