package task_09

import "fmt"

func PrintMotherboard(motherboard [][]byte, showPointOptional ...Point) {
	showPoint := Point{X: -1, Y: -1}
	if len(showPointOptional) > 0 {
		showPoint = showPointOptional[0]
	}

	fmt.Println()

	fmt.Print("  ")
	for x := range motherboard {
		if x == showPoint.X {
			fmt.Print("|")
		} else {
			fmt.Print(" ")
		}
	}

	fmt.Println()
	for y, line := range motherboard {
		if y == showPoint.Y {
			fmt.Println("-", string(line))
		} else {
			fmt.Println(" ", string(line))
		}
	}

	fmt.Println()
}
