package main

import (
	"Todo_CLI/todo"
	"fmt"
	"os"
)

func main() {
	header()

	todolist := todo.NewTodoList()

	for {
		if true {
			command := commandInput()

			switch command {
			case "help":
				helpCommand()
				break
			case "version":
				versionCommand()
				break
			case "add":
				addTask(todolist)
				break
			case "list":
				listTasks(todolist)
				break
			case "done":
				doneTask(todolist)
				break
			case "delete":
				deleteTask(todolist)
				break
			case "exit":
				os.Exit(0)
			}
		}
	}
}

func addTask(t *todo.TodoList) {
	var name string

	fmt.Print("Enter Task Name: ")
	_, err := fmt.Scanln(&name)

	if err != nil {
		fmt.Println("Invalid Input")
		return
	}

	task, err := t.Add(name)

	if err != nil {
		fmt.Println(err)
		return
	}

	fmt.Printf("Task %v Added \n", task.Title)
}

func listTasks(t *todo.TodoList) {
	tasks := t.Display()

	fmt.Println("╭─ TODO LIST ──────────────────────────────────────────────────╮")
	fmt.Printf("│ %-30s │ %-5s │ %-19s │\n", "TITLE", "DONE", "CREATED")
	fmt.Println("├──────────────────────────────────────────────────────────────┤")

	for _, task := range tasks {
		fmt.Printf(
			"│ %-30s │ %-5t │ %-19s │\n",
			task.Title,
			task.Done,
			task.CreatedAt.Format("2006-01-02 15:04:05"),
		)
	}

	fmt.Println("╰──────────────────────────────────────────────────────────────╯")
}

func doneTask(t *todo.TodoList) {
	var name string

	fmt.Print("Enter Task Name: ")
	_, err := fmt.Scanln(&name)

	if err != nil {
		fmt.Println("Invalid Input")
		return
	}

	t.MarkDone(name)
	fmt.Printf("Task %v Marked Done \n", name)
}

func deleteTask(t *todo.TodoList) {
	var name string

	fmt.Print("Enter Task Name: ")
	_, err := fmt.Scanln(&name)

	if err != nil {
		fmt.Println("Invalid Input")
		return
	}

	t.Delete(name)
	fmt.Printf("Task %v Deleted \n", name)
}

func header() {
	fmt.Println("╭──────────────────────────────────────────────────────────╮")
	fmt.Println("│                                                          │")
	fmt.Println("│   ████████╗ ██████╗ ██████╗  ██████╗                     │")
	fmt.Println("│   ╚══██╔══╝██╔═══██╗██╔══██╗██╔═══██╗                    │")
	fmt.Println("│      ██║   ██║   ██║██║  ██║██║   ██║                    │")
	fmt.Println("│      ██║   ██║   ██║██║  ██║██║   ██║                    │")
	fmt.Println("│      ██║   ╚██████╔╝██████╔╝╚██████╔╝                    │")
	fmt.Println("│      ╚═╝    ╚═════╝ ╚═════╝  ╚═════╝                     │")
	fmt.Println("│                                                          │")
	fmt.Println("│        Personal Task Manager                             │")
	fmt.Println("│                                                          │")
	fmt.Println("╰──────────────────────────────────────────────────────────╯")
}

func versionCommand() {
	fmt.Println("╭─ TODO Version ────────────────────────────────────────────╮")
	fmt.Println("│ Version 1                              Date: June 2026    │")
	fmt.Println("╰───────────────────────────────────────────────────────────╯")
}

func helpCommand() {
	fmt.Println("╭─ COMMAND CENTER ──────────────────────────────────────────╮")
	fmt.Println("│ add <task>      Create a task                             │")
	fmt.Println("│ list            Show tasks                                │")
	fmt.Println("│ done <id>       Complete task                             │")
	fmt.Println("│ delete <id>     Delete task                               │")
	fmt.Println("│ help            Show help                                 │")
	fmt.Println("│ exit            Exit CLi                                  │")
	fmt.Println("│ version         Show version                              │")
	fmt.Println("╰───────────────────────────────────────────────────────────╯")
}

func commandInput() string {
	fmt.Print("❯ ")

	var input string

	_, err := fmt.Scan(&input)

	if err != nil {
		fmt.Println("invalid command!")
		commandInput() // might not be good because it can crash if made many times...
	}

	if len(input) == 0 {
		commandInput()
	}

	return input
}
