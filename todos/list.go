package todos


type List struct {
	tasks map[string]Task
}

func NewList() List{
	return List{
		tasks: make(map[string]Task),
	}
}

func (l *List) AddTodo(task Task) {
	l.tasks[task.Title] = task
}

func (l *List) ListTask() map[string]Task {
	return l.tasks
}

func (l *List) DoneTask(title string) string{
	task, ok := l.tasks[title]
	if !ok{
		return "Error !ok"
	}
	task.Done()
	l.tasks[title] = task
	return ""
}

func (l *List) DeleteTask(title string) string{
	_, ok := l.tasks[title] 
	if !ok {
		return "Error delete"
	}
	delete(l.tasks, title)
	return ""
}