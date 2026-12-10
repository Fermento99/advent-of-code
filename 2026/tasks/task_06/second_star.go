package task_06

import (
	"fmt"
)

type Position struct {
	X, Y int
}

var P1 = Position{X: 47, Y: 30}
var P2 = Position{X: 29, Y: 59}
var P3 = Position{X: 56, Y: 35}

func GetPositionMap(neighbourMap map[string][]string) map[string]Position {
	currentNodes := map[string]bool{}
	positionGrid := map[string]Position{}

	for node, neighbours := range neighbourMap {
		if len(neighbours) == 2 {
			neighbours := neighbourMap[node]
			positionGrid[node] = Position{X: 1, Y: 1}
			positionGrid[neighbours[0]] = Position{X: 2, Y: 1}
			positionGrid[neighbours[1]] = Position{X: 1, Y: 2}

			for _, neighbour := range neighbours {
				for _, neighbouresNeighbour := range neighbourMap[neighbour] {
					if neighbouresNeighbour != node {
						currentNodes[neighbouresNeighbour] = true
					}
				}
			}

			break
		}
	}

	for len(currentNodes) > 0 {
		nextNodes := map[string]bool{}

		for node := range currentNodes {
			neighbours := neighbourMap[node]
			neighbourPositions := []Position{}

			for _, neighbour := range neighbours {
				if positionGrid[neighbour].X != 0 {
					neighbourPositions = append(neighbourPositions, positionGrid[neighbour])
				} else {
					nextNodes[neighbour] = true
				}
			}

			if len(neighbourPositions) == 1 {
				if neighbourPositions[0].X == 1 {
					positionGrid[node] = Position{X: 1, Y: neighbourPositions[0].Y + 1}
				} else {
					positionGrid[node] = Position{X: neighbourPositions[0].X + 1, Y: 1}
				}
			} else {
				positionGrid[node] = Position{
					X: max(neighbourPositions[0].X, neighbourPositions[1].X),
					Y: max(neighbourPositions[0].Y, neighbourPositions[1].Y),
				}
			}
		}

		currentNodes = nextNodes
	}

	return positionGrid
}

func Flip(point Position) Position {
	return Position{X: point.Y, Y: point.X}
}

func Rotate(point, rotationCenter Position) Position {
	return Position{X: rotationCenter.X + rotationCenter.Y - point.Y, Y: rotationCenter.Y - rotationCenter.X + point.X}
}

func Move(point, vector Position) Position {
	return Position{X: point.X + vector.X, Y: point.Y + vector.Y}
}

func CheckRelativePosition(p1, p2, p3 Position) bool {
	return p1.X-p2.X == P1.X-P2.X &&
		p2.X-p3.X == P2.X-P3.X &&
		p1.Y-p2.Y == P1.Y-P2.Y &&
		p2.Y-p3.Y == P2.Y-P3.Y
}

func GetMoveVector(p1 Position) Position {
	return Position{X: P1.X - p1.X, Y: P1.Y - p1.Y}
}

func Coordinate(p1, p2, p3, center, searched Position) Position {
	for i := range 8 {
		if CheckRelativePosition(p1, p2, p3) {
			break
		}
		if i == 4 {
			p1 = Flip(p1)
			p2 = Flip(p2)
			p3 = Flip(p3)
			searched = Flip(searched)
		} else {
			p1 = Rotate(p1, center)
			p2 = Rotate(p2, center)
			p3 = Rotate(p3, center)
			searched = Rotate(searched, center)
		}
		fmt.Println(i)
	}

	moveVector := GetMoveVector(p1)

	fmt.Println(Move(p1, moveVector))
	fmt.Println(Move(p2, moveVector))
	fmt.Println(Move(p3, moveVector))

	return Move(searched, GetMoveVector(p1))
}

func SecondStar(lines []string) string {
	lightsGrid := GetLightsGrid(lines)
	centerPoint := GetGridCenter(lightsGrid)
	positionGrid := GetPositionMap(lightsGrid)

	resultPosition := Coordinate(
		positionGrid["1"],
		positionGrid["2"],
		positionGrid["3"],
		positionGrid[centerPoint],
		positionGrid["2026"],
	)

	return fmt.Sprintf("%v,%v", resultPosition.X, resultPosition.Y)
}
