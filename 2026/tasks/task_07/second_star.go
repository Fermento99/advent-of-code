package task_07

import (
	"fmt"
	"strings"
)

type ReferenceMap map[string][]string
type PositionMap map[string][2]int

func GetReferenceAndPositionMap(lines []string) (ReferenceMap, PositionMap) {
	referenceMap := ReferenceMap{}
	positionMap := PositionMap{}

	for _, line := range lines {
		originalPoint, instruction, _ := strings.Cut(line, " is ")
		referenceMap[originalPoint] = append(referenceMap[originalPoint], line)

		position, isKnowPosition := strings.CutPrefix(instruction, "at ")
		if isKnowPosition {
			positionMap[originalPoint] = StrToPos(position)
		} else {
			points, isBetween := strings.CutPrefix(instruction, "between ")
			if isBetween {
				for betweenPoint := range strings.SplitSeq(points, " and ") {
					referenceMap[betweenPoint] = append(referenceMap[betweenPoint], line)
				}
			} else {
				_, basePoint, _ := strings.Cut(instruction, " from ")
				referenceMap[basePoint] = append(referenceMap[basePoint], line)
			}
		}
	}

	return referenceMap, positionMap
}

func SecondStar(lines []string) string {
	referenceMap, positionMap := GetReferenceAndPositionMap(lines)

	for point, value := range referenceMap {
		fmt.Println(point, ": ")
		for _, v := range value {
			fmt.Println("\t", v)
		}
	}
	fmt.Println(positionMap)

	return "X"
}
