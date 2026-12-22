package task_09

import (
	"strconv"
)

type Point struct {
	X, Y int
}

func GetRemainingPath(determiningNeighbors [2]int, areBlocking bool) byte {
	if determiningNeighbors[0] == 0 && determiningNeighbors[1] == 1 {
		if areBlocking {
			return '7'
		} else {
			return 'L'
		}
	}

	if determiningNeighbors[0] == 0 && determiningNeighbors[1] == 2 {
		if areBlocking {
			return '-'
		} else {
			return '|'
		}
	}

	if determiningNeighbors[0] == 0 && determiningNeighbors[1] == 3 {
		if areBlocking {
			return 'F'
		} else {
			return 'J'
		}
	}

	if determiningNeighbors[0] == 1 && determiningNeighbors[1] == 2 {
		if areBlocking {
			return 'J'
		} else {
			return 'F'
		}
	}

	if determiningNeighbors[0] == 1 && determiningNeighbors[1] == 3 {
		if areBlocking {
			return '|'
		} else {
			return '-'
		}
	}

	if determiningNeighbors[0] == 2 && determiningNeighbors[1] == 3 {
		if areBlocking {
			return 'L'
		} else {
			return '7'
		}
	}

	panic("cannot determine the path needed")
}

func DeduceTile(neighborStatuses [4]int) (byte, bool) {
	blockingNeighbors := []int{}
	connectedNeighbors := []int{}

	for neighbor, status := range neighborStatuses {
		switch status {
		case -1:
			blockingNeighbors = append(blockingNeighbors, neighbor)
		case 1:
			connectedNeighbors = append(connectedNeighbors, neighbor)
		}
	}

	if len(blockingNeighbors) == 2 {
		return GetRemainingPath([2]int(blockingNeighbors), true), true
	}

	if len(blockingNeighbors) > 2 {
		panic("too many blockers")
	}

	if len(connectedNeighbors) == 2 {
		return GetRemainingPath([2]int(connectedNeighbors), false), true
	}

	if len(connectedNeighbors) > 2 {
		panic("too many connections")
	}

	return '.', false
}

/*
*

	@param neighborValue - value of the neighbor tile
	@param orientation - coded relative position of the neighbor:
		- 0: top neighbor
		- 1: right neighbor
		- 2: bottom neighbor
		- 3: left neighbor

	@returns coded int as a result:
		- 0 if tile is free
		- 1 if tile is connected directly
		- -1 if tile is blocked
*/
func GetNeighborStatus(neighborValue byte, orientation int) int {
	switch neighborValue {
	case '.':
		return 0
	case '#':
		return -1
	case '7':
		if orientation == 0 || orientation == 1 {
			return 1
		} else {
			return -1
		}
	case 'F':
		if orientation == 0 || orientation == 3 {
			return 1
		} else {
			return -1
		}
	case 'L':
		if orientation == 2 || orientation == 3 {
			return 1
		} else {
			return -1
		}
	case 'J':
		if orientation == 1 || orientation == 2 {
			return 1
		} else {
			return -1
		}
	case '-':
		if orientation == 0 || orientation == 2 {
			return -1
		} else {
			return 1
		}
	case '|':
		if orientation == 1 || orientation == 3 {
			return -1
		} else {
			return 1
		}

	default:
		panic("no status for neighbor value " + string(neighborValue))
	}
}

func DeductionStep(motherboard [][]byte, motherboardLimit Point) ([][]byte, bool) {

	isChanged := false

	for x := range motherboardLimit.X + 1 {
		for y := range motherboardLimit.Y + 1 {
			if motherboard[y][x] == '.' {
				neighborStatuses := [4]int{}

				if y > 0 {
					neighborStatuses[0] = GetNeighborStatus(motherboard[y-1][x], 0)
				} else {
					neighborStatuses[0] = -1
				}

				if x < motherboardLimit.X {
					neighborStatuses[1] = GetNeighborStatus(motherboard[y][x+1], 1)
				} else {
					neighborStatuses[1] = -1
				}

				if y < motherboardLimit.Y {
					neighborStatuses[2] = GetNeighborStatus(motherboard[y+1][x], 2)
				} else {
					neighborStatuses[2] = -1
				}

				if x > 0 {
					neighborStatuses[3] = GetNeighborStatus(motherboard[y][x-1], 3)
				} else {
					neighborStatuses[3] = -1
				}

				var isChangedTemp bool

				motherboard[y][x], isChangedTemp = DeduceTile(neighborStatuses)

				if !isChanged && isChangedTemp {
					isChanged = true
				}
			}
		}
	}

	return motherboard, isChanged
}

func GetMotherboardLimit(motherboard [][]byte) Point {
	return Point{X: len(motherboard[0]) - 1, Y: len(motherboard) - 1}
}

func DeductionLoop(motherboard [][]byte) [][]byte {
	isChanged := true
	motherboardLimit := GetMotherboardLimit(motherboard)

	for isChanged {
		motherboard, isChanged = DeductionStep(motherboard, motherboardLimit)
	}

	return motherboard
}

func EvaluatePiece(piece byte) int {
	switch piece {
	case '|':
		return 2
	case '-':
		return 3
	case 'F':
		return 5
	case '7':
		return 7
	case 'L':
		return 11
	case 'J':
		return 13
	default:
		return 0
	}
}

func EvaluateMotherboardPrintTime(motherboard [][]byte) int {
	sum := 0

	for y, row := range motherboard {
		for x, value := range row {
			if value != '.' && value != '#' {
				sum += (1 + y + x*1000) * EvaluatePiece(value)
			}
		}
	}

	return sum
}

func FirstStar(lines []string) string {
	motherboard := [][]byte{}

	for _, line := range lines {
		motherboard = append(motherboard, []byte(line))
	}

	PrintMotherboard(motherboard)

	motherboard = DeductionLoop(motherboard)

	PrintMotherboard(motherboard)
	return strconv.Itoa(EvaluateMotherboardPrintTime(motherboard))
}
