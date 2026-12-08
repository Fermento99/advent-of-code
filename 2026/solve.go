package main

import (
	"aoc-26/utils"
	"fmt"
	"time"
)

func Solve(FirstStar, SecondStar func([]string) string) {
	lines := utils.GetPersonalInput(taskNumber)

	firstStarStart := time.Now()
	firstSolution := FirstStar(lines)
	firstStarElapsedTime := time.Since(firstStarStart)

	secondStarStart := time.Now()
	secondSolution := SecondStar(lines)
	secondStarElapsedTime := time.Since(secondStarStart)

	fmt.Println("First solution time: ", firstStarElapsedTime)
	fmt.Println("First solution: ", firstSolution)
	fmt.Println("Second solution time: ", secondStarElapsedTime)
	fmt.Println("Second solution: ", secondSolution)
}
