package task

import (
	"github.com/k0kubun/pp"
)

type TaskList struct {
	taskMap map[string]*Task
	// complete   []*Task
	// incomplete []*Task
}

func NewTaskList() TaskList {
	return TaskList{
		taskMap: make(map[string]*Task),
		// complete:   make([]*Task, 0),
		// incomplete: make([]*Task, 0),
	}
}

func (taskList *TaskList) Add(task *Task) {
	taskList.taskMap[task.name] = task
	// if task.complete {
	// 	taskList.complete = append(taskList.complete, &task)
	// 	return
	// } else {
	// 	taskList.incomplete = append(taskList.incomplete, &task)
	// 	return
	// }
}

func (taskList *TaskList) GetAll() {
	pp.Println("Список задач:")
	pp.Println(taskList.taskMap)
}

func (taskList *TaskList) GetCompleted() {
	pp.Println("Список выполненых задач:")
	for k, v := range taskList.taskMap {
		if taskList.taskMap[k].complete {
			pp.Println(v)
		}
	}
	pp.Println()
}

func (taskList *TaskList) GetIncompleted() {
	pp.Println("Список не выполненых задач:")
	for k, v := range taskList.taskMap {
		if !taskList.taskMap[k].complete {
			pp.Println(v)
		}
	}
	pp.Println()
}

func (taskList *TaskList) Done(task *Task) {
	task.Done()
}

func (taskList *TaskList) Remove(name string) {
	pp.Println("Удаление элемента")
	delete(taskList.taskMap, name)
	pp.Println(name, "удален")
}

func (taskList *TaskList) FindByName(taskName string) *Task {
	return taskList.taskMap[taskName]
}
