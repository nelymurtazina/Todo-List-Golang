package todos

import "time"

type Task struct {
	Title  string
	Text   string
	CreateAt time.Time
	IsDone bool
	DoneAt *time.Time
}

func NewTask(title string, text string) Task {
	return Task{
		Title: title,
		Text: text,
		CreateAt: time.Now(),
		IsDone: false,
		DoneAt: nil,
	}
}

func (t *Task) Done() {
	t.IsDone = true

	now := time.Now()
	t.DoneAt = &now
}