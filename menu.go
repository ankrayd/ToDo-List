package main

import (
	"bufio"
	"fmt"
	"os"
	"strings"
	"time"
	"toDo/event"
	"toDo/task"

	"github.com/k0kubun/pp"
)

func Menu(taskList *task.TaskList, eventList *event.EventList) {
	scanner := bufio.NewScanner(os.Stdin)
	for {
		pp.Println("Введите команду")
		if ok := scanner.Scan(); !ok {
			fmt.Println("Ошибка ввода")
			return
		}
		textArr := strings.Fields(scanner.Text())
		eventText := scanner.Text()

		switch textArr[0] {
		case "help":

			eventList.Add(event.NewEvent(eventText, ""))

			fmt.Println("- help — эта команда позволяет узнать доступные команды и их формат")
			fmt.Println("- add {заголовок задачи из одного слова} {текст задачи из одного или нескольких слов} — эта команда позволяет добавлять новые задачи в список задач")
			fmt.Println("- list — эта команда позволяет получить полный список всех задач")
			fmt.Println("- del {заголовок существующей задачи} — эта команда позволяет удалить задачу по её заголовку")
			fmt.Println("- done {заголовок существующей задачи} — эта команда позволяет отменить задачу как выполненную")
			fmt.Println(" - events — эта команда позволяет получить список всех событий")
			fmt.Println("- exit — эта команда позволяет завершить выполнение программы")
		case "add":
			if len(textArr) < 3 {
				pp.Println("Неверный формат команды")
				eventList.Add(event.NewEvent(eventText, "Неверный формат команды"))
				continue
			}

			eventList.Add(event.NewEvent(eventText, ""))

			taskDiscription := strings.Join(textArr[2:], " ")
			task := task.NewTask(
				textArr[1],
				taskDiscription,
				time.Now(),
				false,
				time.Time{})

			taskList.Add(&task)

		case "list":
			eventList.Add(event.NewEvent(eventText, ""))
			taskList.GetAll()
		case "del":
			if len(textArr) != 2 {
				eventList.Add(event.NewEvent(eventText, "Неверный формат команды"))
				pp.Println("Неверный формат команды")
				continue
			}

			eventList.Add(event.NewEvent(eventText, ""))

			taskList.Remove(textArr[1])
		case "done":
			if len(textArr) != 2 {
				eventList.Add(event.NewEvent(eventText, "Неверный формат команды"))
				pp.Println("Неверный формат команды")
				continue
			}

			eventList.Add(event.NewEvent(eventText, ""))

			taskList.Done(taskList.FindByName(textArr[1]))
		case "events":
			eventList.Add(event.NewEvent(eventText, ""))
			eventList.List()
		case "exit":
			pp.Println("Выход")
			return
		default:
			eventList.Add(event.NewEvent(eventText, "Неизвестная команда"))
			fmt.Println("Неизвестная команда")
		}
	}
}
