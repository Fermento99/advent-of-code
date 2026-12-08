package task_02

import (
	"strconv"
	"strings"
)

func SecondStar(lines []string) string {
	program := lines[0]

	length := len(program)*WAYPOINTS_LENGTH - WAYPOINTS_LENGTH + 1

	for i := 1; i < WAYPOINTS_LENGTH; i++ {
		if strings.ContainsRune(program, rune(WAYPOINTS[i])) {
			break
		} else {
			length++
		}
	}

	for i := WAYPOINTS_LENGTH; i > 0; i-- {
		if strings.ContainsRune(program, rune(WAYPOINTS[i%WAYPOINTS_LENGTH])) {
			break
		} else {
			length--
		}
	}

	return strconv.Itoa(length)
}
