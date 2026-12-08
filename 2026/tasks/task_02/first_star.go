package task_02

import (
	"strconv"
	"strings"
)

const WAYPOINTS = "roygbv"
const WAYPOINTS_LENGTH = 6

func GetPosition(waypoint rune) int {
	return strings.IndexRune(WAYPOINTS, waypoint)
}

func GetDistance(a rune, b rune) int {
	if a == b {
		return WAYPOINTS_LENGTH
	}

	aPosition := GetPosition(a)
	bPosition := GetPosition(b)

	if aPosition < bPosition {
		return bPosition - aPosition
	} else {
		return WAYPOINTS_LENGTH - aPosition + bPosition
	}
}

func RunProgram(program string) int {
	currentWaypoint := 'r'
	distance := 0

	for _, nextWaypoint := range program {
		distance += GetDistance(currentWaypoint, nextWaypoint)
		currentWaypoint = nextWaypoint
	}

	return distance
}

func FirstStar(lines []string) string {
	return strconv.Itoa(RunProgram(lines[0]))
}
