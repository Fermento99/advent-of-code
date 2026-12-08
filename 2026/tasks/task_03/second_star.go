package task_template

import "strconv"

type Point struct {
	X, Y int
}

func CheckBoundry(point, boundry Point) bool {
	return point.X < boundry.X && point.Y < boundry.Y && point.X >= 0 && point.Y >= 0
}

func GetPotentialSecondTree(lines []string, point, boundry Point) []Point {
	potentialSecondTrees := []Point{}

	for y := point.Y; y < boundry.Y; y++ {
		for x := point.X + 1; x < boundry.X; x++ {
			if lines[y][x] == '#' {
				potentialSecondTrees = append(potentialSecondTrees, Point{X: x, Y: y})
			}
		}
	}

	return potentialSecondTrees
}

func CheckSquareExists(lines []string, firstPoint, secondPoint, boundry Point) bool {
	secondTreeVector := Point{X: secondPoint.X - firstPoint.X, Y: secondPoint.Y - firstPoint.Y}

	thirdPoint := Point{X: secondPoint.X - secondTreeVector.Y, Y: secondPoint.Y + secondTreeVector.X}
	if !CheckBoundry(thirdPoint, boundry) || lines[thirdPoint.Y][thirdPoint.X] != '#' {
		return false
	}

	fourthPoint := Point{X: firstPoint.X - secondTreeVector.Y, Y: firstPoint.Y + secondTreeVector.X}
	if !CheckBoundry(fourthPoint, boundry) || lines[fourthPoint.Y][fourthPoint.X] != '#' {
		return false
	}

	return true
}

func SecondStar(lines []string) string {
	boundry := Point{X: len(lines[0]), Y: len(lines)}
	counter := 0

	for y, line := range lines {
		for x, tree := range line {
			if tree == '#' {
				treePoint := Point{X: x, Y: y}
				potentialSecondTrees := GetPotentialSecondTree(lines, treePoint, boundry)
				for _, potentialSecondTree := range potentialSecondTrees {
					if CheckSquareExists(lines, treePoint, potentialSecondTree, boundry) {
						counter++
					}
				}
			}
		}
	}

	return strconv.Itoa(counter)
}
