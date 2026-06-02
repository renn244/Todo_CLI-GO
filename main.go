package main

import (
	"Todo_CLI/todo"
	"fmt"
	"os"
	"strings"

	"github.com/charmbracelet/bubbles/textinput"
	tea "github.com/charmbracelet/bubbletea"
)

type model struct {
	todo   *todo.TodoList
	input  textinput.Model
	output string
}

func (m model) Init() tea.Cmd {
	return textinput.Blink
}

func (m model) View() string {
	return fmt.Sprintf(
		"%s\n\n%s\n",
		m.output,
		m.input.View(),
	)
}

func (m model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	var cmd tea.Cmd

	// Let textinput handle typing, backspace, arrows, etc.
	m.input, cmd = m.input.Update(msg)

	switch msg := msg.(type) {

	case tea.KeyMsg:

		switch msg.String() {

		case "ctrl+c":
			return m, tea.Quit

		case "enter":
			command := strings.TrimSpace(m.input.Value())

			parts := strings.Fields(command)

			if len(parts) == 0 {
				return m, nil
			}

			if len(parts) > 1 {
				switch parts[0] {
				case "add":
					title := strings.Join(parts[1:], " ")

					addTask(&m, title)
				case "done":
					title := strings.Join(parts[1:], " ")

					markDoneTask(&m, title)
				case "delete":
					title := strings.Join(parts[1:], " ")

					deleteTask(&m, title)
				}
			} else {
				switch command {
				case "help":
					m.output = helpText()
				case "version":
					m.output = versionText()
				case "list":
					m.output = renderTasks(m.todo)
				case "exit":
					return m, tea.Quit
				default:
					m.output = "Unknown command: " + command
				}
			}

			// Clear input after running command
			m.input.SetValue("")
		}
	}

	return m, cmd
}

func main() {
	ti := textinput.New()
	ti.Focus()

	m := model{
		todo:   todo.NewTodoList(),
		input:  ti,
		output: headerText(),
	}

	p := tea.NewProgram(m)

	if _, err := p.Run(); err != nil {
		fmt.Println(err)
		os.Exit(1)
	}
}

func renderTasks(t *todo.TodoList) string {
	var b strings.Builder

	tasks := t.Display()

	b.WriteString("╭─ TODO LIST ──────────────────────────────────────────────────╮\n")
	b.WriteString(fmt.Sprintf("│ %-30s │ %-5s │ %-19s │\n", "TITLE", "DONE", "CREATED"))
	b.WriteString("├──────────────────────────────────────────────────────────────┤\n")

	for _, task := range tasks {
		b.WriteString(
			fmt.Sprintf(
				"│ %-30s │ %-5t │ %-19s │\n",
				task.Title,
				task.Done,
				task.CreatedAt.Format("2006-01-02 15:04:05"),
			),
		)
	}

	b.WriteString("╰──────────────────────────────────────────────────────────────╯")

	return b.String()
}

func headerText() string {
	return `╭──────────────────────────────────────────────────────────╮
│                                                          │
│   ████████╗ ██████╗ ██████╗  ██████╗                     │
│   ╚══██╔══╝██╔═══██╗██╔══██╗██╔═══██╗                    │
│      ██║   ██║   ██║██║  ██║██║   ██║                    │
│      ██║   ██║   ██║██║  ██║██║   ██║                    │
│      ██║   ╚██████╔╝██████╔╝╚██████╔╝                    │
│      ╚═╝    ╚═════╝ ╚═════╝  ╚═════╝                     │
│                                                          │
│        Personal Task Manager                             │
│                                                          │
╰──────────────────────────────────────────────────────────╯`
}

func versionText() string {
	return `╭─ TODO Version ────────────────────────────────────────────╮
│ Version 1                              Date: June 2026    │
╰───────────────────────────────────────────────────────────╯`
}

func helpText() string {
	return `╭─ COMMAND CENTER ──────────────────────────────────────────╮
│ add <task>      Create a task                             │
│ list            Show tasks                                │
│ done <task>     Complete task                             │
│ delete <task>   Delete task                               │
│ help            Show help                                 │
│ exit            Exit CLI                                  │
│ version         Show version                              │
╰───────────────────────────────────────────────────────────╯`
}

func addTask(m *model, title string) {
	task, err := m.todo.Add(title)

	if err != nil {
		m.output = err.Error()
	} else {
		m.output = "Task added: " + task.Title
	}
}

func markDoneTask(m *model, title string) {
	m.todo.MarkDone(title)
	m.output = "Task Done: " + title
}

func deleteTask(m *model, title string) {
	m.todo.Delete(title)
	m.output = "Task Deleted" + title
}
