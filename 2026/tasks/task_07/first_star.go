package task_07

import (
	"fmt"
	"strconv"
	"strings"
)

type PointMap = map[string]string

func GetPointMap(lines []string) PointMap {
	pointMap := map[string]string{}

	for _, line := range lines {
		point, instruction, _ := strings.Cut(line, " is ")
		pointMap[point] = instruction
	}

	return pointMap
}

func StrToPos(position string) [2]int {
	x, y, _ := strings.Cut(position, ",")
	numX, _ := strconv.Atoi(x)
	numY, _ := strconv.Atoi(y)
	return [2]int{numX, numY}
}

func PosToStr(pos [2]int) string {
	return fmt.Sprintf("%v,%v", pos[0], pos[1])
}

func ResolveBetween(pointA, pointB string, pointMap PointMap) string {
	between := [2]int{}
	positionA := StrToPos(GetTargetPosition(pointA, pointMap))
	positionB := StrToPos(GetTargetPosition(pointB, pointMap))

	for i := range 2 {
		between[i] = (positionA[i] + positionB[i]) / 2
	}

	return PosToStr(between)
}

func MoveByVector(vector, point string, pointMap PointMap) string {
	moved := [2]int{}
	pointPosition := StrToPos(GetTargetPosition(point, pointMap))
	vectorPosition := StrToPos(vector)

	for i := range 2 {
		moved[i] = pointPosition[i] + vectorPosition[i]
	}

	return PosToStr(moved)
}

func GetTargetPosition(target string, pointMap PointMap) string {
	instruction := pointMap[target]

	position, isKnowPosition := strings.CutPrefix(instruction, "at ")
	if isKnowPosition {
		return position
	}

	points, isBetween := strings.CutPrefix(instruction, "between ")
	if isBetween {
		pointA, pointB, _ := strings.Cut(points, " and ")
		return ResolveBetween(pointA, pointB, pointMap)
	}

	vector, point, _ := strings.Cut(instruction, " from ")
	return MoveByVector(vector, point, pointMap)
}

func FirstStar(lines []string) string {
	pointMap := GetPointMap(lines)
	return GetTargetPosition("SHOVEL", pointMap)
}
