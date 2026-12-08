package task_template

import "strconv"

func FirstStar(lines []string) string {
	maxY := len(lines)
	counter := 0

	for y, line := range lines {
		treesInRow := []int{}
		for x, tree := range line {
			if tree == '#' {
				treesInRow = append(treesInRow, x)
			}
		}

		for treeAIndex, treeA := range treesInRow {
			for _, treeB := range treesInRow[treeAIndex+1:] {
				bottomLineIndex := treeB - treeA + y
				if bottomLineIndex < maxY {
					bottomLine := lines[bottomLineIndex]
					if bottomLine[treeA] == '#' && bottomLine[treeB] == '#' {
						counter++
					}
				}
			}
		}
	}

	return strconv.Itoa(counter)
}
