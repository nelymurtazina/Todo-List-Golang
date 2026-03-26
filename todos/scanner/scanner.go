package scanner

import (
	"bufio"
	"fmt"
	"os"
	"strings"
	"todo/todos"

	"github.com/k0kubun/pp"
)

type Scanner struct {
	todoList *todos.List
	events   []Event
}

func NewScanner(todoList *todos.List) *Scanner {
	return &Scanner{
		todoList: todoList,
	}
}

func (s *Scanner) Start() {
	scanner := bufio.NewScanner(os.Stdin)
	fmt.Println("TodoList программа запущена. Введите 'help' для списка команд или 'exit' для выхода.")


	for {
		fmt.Print("Введите команду: ")

		if !scanner.Scan() {
			break
    }

		textInput := scanner.Text()
		result := s.process(textInput)

		if result != "" {
			if result == "Пустой ввод" {
				return
			}
		}
		event := NewEvent(result, textInput)
		s.events = append(s.events, event)

		if textInput == "exit" {
      fmt.Println("До свидания!")
      break
    }
	}

	
}

func (s *Scanner) process(textInput string) string {
	fields := strings.Fields(textInput)
	if len(fields) == 0 {
		return "Пустой ввод"
	}

	cmd := fields[0]

	if cmd == "exit" {
		fmt.Println("Запрос на выход из программы")
		return ""
	}

	if cmd == "add" {
		return s.cmdAdd(fields)
	}

	if cmd == "list" {
		return s.cmdList(fields)
	}

	if cmd == "done" {
		return s.cmdDone(fields)
	}

	if cmd == "del" {
		return s.cmdDelete(fields)
	}

	if cmd == "help" {
		return s.cmdHelp(fields)
	}

	if cmd == "events" {
		return s.cmdEvents(fields)
	}

	return "Unknow command"

}

func (s *Scanner) cmdAdd(fields []string) string {
	if len(fields) < 3 {
		return "Неверное количество аргементов"
	}

	title := fields[1]

	taskText := ""
	for i := 2; i < len(fields); i++ {
		taskText += fields[i]

		if i != len(fields)-1 {
			taskText += " "
		}
	}
	task := todos.NewTask(title, taskText)
	s.todoList.AddTodo(task)
	return ""
}

func (s *Scanner) cmdList(fields []string) string {
	if len(fields) != 1 {
		return "Error List"
	}
	tasks := s.todoList.ListTask()
	printList(tasks)
	return ""
}

func printList(tasks map[string]todos.Task) {
	pp.Println("Список дел: ", tasks)

}

func (s *Scanner) cmdDone(fields []string) string {
	if len(fields) != 2 {
		return "error cmdDone"
	}

	title := fields[1]

	doneTaskResult := s.todoList.DoneTask(title)
	if doneTaskResult != "" {
		return doneTaskResult
	}
	fmt.Println("Задача '" + title + "'помечена как выполненная")
	return ""
}

func (s *Scanner) cmdDelete(fields []string) string {
	if len(fields) != 2 {
		return "error cmdDone"
	}
	title := fields[1]

	delTaskResult := s.todoList.DeleteTask(title)
	if delTaskResult != "" {
		return delTaskResult
	}
	fmt.Println("Задача '" + title + "'удалена")
	return ""
}

func (s *Scanner) cmdHelp(fields []string) string {
	if len(fields) != 1 {
		return "error wrongArg"
	}
	fmt.Println("Список команд ... здесь описание ")

	return ""
}

func (s *Scanner) cmdEvents(fields []string) string {
	if len(fields) != 1 {
		return "error wrongArg"
	}

	pp.Println("События: ", s.events)

	return ""
}
