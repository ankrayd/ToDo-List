package task

import (
	"fmt"
	"strings"
	"time"
)

type Task struct {
	name          string
	discription   string
	time_create   time.Time
	complete      bool
	complete_time time.Time
}

func NewTask(
	name string,
	discription string,
	time_create time.Time,
	complete bool,
	complete_time time.Time,
) Task {
	fmt.Println("Валидация")
	if len(strings.Fields(name)) != 1 {
		fmt.Println("Заголовок должен состоять из одного слова")
		return Task{}
	}
	if complete && complete_time.IsZero() {
		fmt.Println("У завершённой задачи должно быть время завершения")
		return Task{}
	}
	fmt.Println("Валидация пройдена успешно")
	return Task{
		name:          name,
		discription:   discription,
		time_create:   time_create,
		complete:      complete,
		complete_time: complete_time,
	}
}

func (task *Task) Done() {
	if task.complete {
		fmt.Println("Задача уже выполнена")
	}
	task.complete = true
	task.complete_time = time.Now()
	fmt.Println("Задача", task.name, "- выполнена")
	fmt.Println("Время выполнения:", task.complete_time)
}

func (task *Task) GetName() string {
	return task.name
}
