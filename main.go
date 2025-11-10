package main

import (
	"toDo/event"
	task "toDo/task"
)

// "fmt"
// "time"
// "toDo/task"

// "github.com/k0kubun/pp"

func main() {
	taskList := task.NewTaskList()
	eventList := *event.NewEventList()
	Menu(&taskList, &eventList)

}
