package main

import (
	task "aoc-26/tasks/task_04"
)

var isTest bool = true
var taskNumber string = "04"

func main() {
	if (isTest) {
		Test(task.FirstStar, task.SecondStar)
	} else {
		Solve(task.FirstStar, task.SecondStar)
	}
}