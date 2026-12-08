package main

import (
	task "aoc-26/tasks/task_05"
)

var isTest bool = false
var taskNumber string = "05"

func main() {
	if isTest {
		Test(task.FirstStar, task.SecondStar)
	} else {
		Solve(task.FirstStar, task.SecondStar)
	}
}
