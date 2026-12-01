package main

import (
	task "aoc-26/tasks/task_template"
	"aoc-26/utils"
	"fmt"
	"time"
)

var isExampleInput bool = false
var taskNumber string = "00"

func main() {
	lines := utils.GetInput(taskNumber, isExampleInput)

	firstStarStart := time.Now()
	firstSolution := task.FirstStar(lines)
	firstStarElapsedTime := time.Since(firstStarStart)

	secondStarStart := time.Now()
	secondSolution := task.SecondStar(lines)
	secondStarElapsedTime := time.Since(secondStarStart)

	fmt.Println("First solution time: ", firstStarElapsedTime)
	fmt.Println("First solution: ", firstSolution)
	fmt.Println("Second solution time: ", secondStarElapsedTime)
	fmt.Println("Second solution: ", secondSolution)
}