package todo

import (
	"errors"
	"time"
)

type Task struct {
	Title     string
	Done      bool
	CreatedAt time.Time
}

func NewTask(title string) Task {
	NewT := Task{
		Title:     title,
		Done:      false,
		CreatedAt: time.Now(),
	}

	return NewT
}

func (t *Task) MarkDone() {
	t.Done = true
}

type TodoList struct {
	tasks []Task
}

func NewTodoList() *TodoList {
	return &TodoList{} // just creating a new object empty
}

func (l *TodoList) Add(title string) (Task, error) {
	for _, task := range l.tasks {
		if task.Title == title {
			return task, errors.New("task already exists")
		}
	}

	newTask := NewTask(title)

	l.tasks = append(l.tasks, newTask)

	return newTask, nil
}

func (l *TodoList) Display() []Task {
	return l.tasks
}

func (l *TodoList) MarkDone(title string) {
	for i := range l.tasks {
		if l.tasks[i].Title == title && !l.tasks[i].Done {
			l.tasks[i].MarkDone()
			return
		}
	}
}

func (l *TodoList) Delete(title string) {
	for idx, task := range l.tasks {
		if task.Title == title {
			l.tasks = append(l.tasks[:idx], l.tasks[idx+1:]...)
			return
		}
	}
}
