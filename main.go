package main

import (
	"bufio"
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"strconv"
	"strings"
	"todo-cli/storage"
	"todo-cli/todo"
)

func main() {
	if len(os.Args) < 2 {
		runInteractive()
		return
	}

	exitCode := runApp(os.Args[1:], os.Stdout, os.Stderr)
	os.Exit(exitCode)
}

func runAppWithPath(args []string, stdout io.Writer, stderr io.Writer, defaultPath string) int {
	options, remaining, err := parseAppOptions(args, defaultPath)
	if err != nil {
		fmt.Fprintln(stderr, err)
		return 1
	}

	if options.Help {
		printHelp(stdout)
		return 0
	}

	command, err := parseCommand(remaining)
	if err != nil {
		fmt.Fprintln(stderr, err)
		return 1
	}

	repo := storage.NewJSONRepository(options.FilePath)
	service, err := todo.NewServiceWithRepository(repo)
	if err != nil {
		fmt.Fprintln(stderr, err)
		return 1
	}

	err = runCLI(command, service, stdout)
	if err != nil {
		fmt.Fprintln(stderr, err)
		return 1
	}

	return 0
}

func runApp(args []string, stdout io.Writer, stderr io.Writer) int {
	return runAppWithPath(args, stdout, stderr, "todos.json")
}

func runCLI(command CLICommand, service *todo.Service, w io.Writer) error {
	switch command.Name {
	case "list":
		printTodos(w, service.List())
	case "add":
		todo, err := service.AddAndSave(command.Args[0], command.DueDate)
		if err != nil {
			return err
		}
		fmt.Fprintf(w, "%d. %s 添加成功\n", todo.ID, todo.Title)
	case "done":
		err := service.CompleteAndSave(command.ID)
		if err != nil {
			return err
		}
		fmt.Fprintf(w, "%d 已完成\n", command.ID)
	case "delete":
		err := service.DeleteAndSave(command.ID)
		if err != nil {
			return err
		}
		fmt.Fprintf(w, "%d 刪除成功\n", command.ID)
	case "search":
		todos := service.Search(command.Args[0])
		if len(todos) == 0 {
			fmt.Fprint(w, "找不到任何項目\n")
			break
		}

		printTodos(w, todos)
	default:
		return errors.New("unknown command")
	}

	return nil
}

func runInteractive() {
	todos, err := storage.LoadTodos()
	if err != nil {
		fmt.Println(err)
		return
	}
	nextID := todo.GetNextID(todos)

	scanner := bufio.NewScanner(os.Stdin)

	for scanner.Scan() {
		input := scanner.Text()
		parts := strings.SplitN(input, " ", 2)
		switch parts[0] {
		case "add":
			if len(parts) > 1 {
				todos, err = todo.AddTodo(todos, parts[1], nextID, "")
				if err != nil {
					fmt.Println("新增失敗:", err)
					continue
				}
				nextID++

				if !save(todos) {
					continue
				}

				fmt.Println("新增成功")
			}
		case "list":
			printTodos(os.Stdout, todos)
		case "done":
			if len(parts) > 1 {
				id, err := strconv.Atoi(parts[1])
				if err != nil {
					fmt.Println("ID 必須是數字")
					continue
				}
				if todo.CompleteTodo(todos, id) {
					if !save(todos) {
						continue
					}

					fmt.Println("完成成功")
				} else {
					fmt.Println("找不到此項目")
				}
			}
		case "delete":
			if len(parts) > 1 {
				id, err := strconv.Atoi(parts[1])
				if err != nil {
					fmt.Println("ID 必須是數字")
					continue
				}

				newTodos, err := todo.DeleteTodo(todos, id)
				if err != nil {
					var notFoundErr *todo.TodoNotFoundError

					if errors.As(err, &notFoundErr) {
						fmt.Printf("找不到 Todo，ID: %d\n", notFoundErr.ID)
					} else {
						fmt.Println("刪除失敗: ", err)
					}

					continue
				}

				todos = newTodos

				if !save(todos) {
					continue
				}

				fmt.Println("刪除成功")
			}
		case "search":
			if len(parts) > 1 {
				foundTodos := todo.SearchTodos(todos, parts[1])
				if len(foundTodos) == 0 {
					fmt.Println("找不到任何項目")
					continue
				}
				printTodos(os.Stdout, foundTodos)
			}
		case "exit":
			fmt.Println("Bye!")
			return
		}

		if err := scanner.Err(); err != nil {
			fmt.Fprintln(os.Stderr, "讀取輸入失敗: ", err)
		}
	}
}

func printTodos(w io.Writer, todos []todo.Todo) {
	for _, todo := range todos {
		status := "[ ]"
		if todo.Done {
			status = "[x]"
		}

		dueDateSuffix := ""
		if todo.DueDate != "" {
			dueDateSuffix = fmt.Sprintf(" (Due: %s)", todo.DueDate)
		}

		fmt.Fprintf(w, "%d. %s %s%s\n", todo.ID, status, todo.Title, dueDateSuffix)
	}
}

const usage = `Usage:
  todo [global flags] <command> [arguments]
  todo --help

Global Flags:
  --file <path>      Specify the todo data file (default: todos.json)
  --help             Show this help message

  Global flags must be specified before the command.
  The --file and --help flags are mutually exclusive
  and cannot be used together.

Commands:
  list                         List all todos
  add <title> [--due <date>]   Add a new todo
  done <id>                    Mark a todo as done
  delete <id>                  Delete a todo
  search <keyword>             Search todos

  --due <date> is optional and must use YYYY-MM-DD format.
  The --due flag must be specified after the title.

Examples:
  todo list
  todo add "Buy groceries"
  todo add "Write Tests" --due 2027-01-10
  todo done 1
  todo delete 2
  todo search "groceries"

  # Use a custom data file
  todo --file work.json list
  todo --file work.json add "Review code"

  # Show help
  todo --help

  # Invalid usage: mutually exclusive flags
  todo --file work.json --help

  # Invalid usage: global flag after the command
  todo list --file work.json`

func printHelp(w io.Writer) {
	fmt.Fprintln(w, usage)
}

func save(todos []todo.Todo) bool {
	err := storage.SaveTodos(todos)
	if err != nil {
		fmt.Println("保存失敗:", err)
		return false
	}
	return true
}

func parseAppOptions(args []string, defaultPath string) (AppOptions, []string, error) {
	var options AppOptions

	fs := flag.NewFlagSet("todo", flag.ContinueOnError)

	fs.SetOutput(io.Discard)
	fs.StringVar(&options.FilePath, "file", defaultPath, "file path")
	fs.BoolVar(&options.Help, "help", false, "Show help information")

	err := fs.Parse(args)
	if errors.Is(err, flag.ErrHelp) {
		return options, []string{}, errors.New("unknown command")
	}
	if err != nil {
		return options, []string{}, err
	}

	hasPathFlag := false

	fs.Visit(func(f *flag.Flag) {
		if f.Name == "file" {
			hasPathFlag = true
		}
	})

	if len(strings.TrimSpace(options.FilePath)) == 0 {
		return options, []string{}, errors.New("file path cannot be empty")
	}

	if options.Help && hasPathFlag {
		return options, []string{}, errors.New("--file and --help cannot be used together")
	}

	remaining := fs.Args()
	if options.Help && len(remaining) > 0 {
		return options, []string{}, errors.New("too many arguments")
	}

	return options, remaining, nil
}

func parseCommand(args []string) (CLICommand, error) {
	if len(args) == 0 {
		return CLICommand{}, errors.New("missing command")
	}

	switch args[0] {
	case "list":
		if len(args) > 1 {
			return CLICommand{}, errors.New("too many arguments")
		}
		return CLICommand{Name: "list"}, nil
	case "add":
		if len(args) < 2 {
			return CLICommand{}, errors.New("add missing title")
		}
		if strings.TrimSpace(args[1]) == "" {
			return CLICommand{}, errors.New("add empty title")
		}

		var dueDate todo.Date

		if len(args) > 2 {
			if args[2] != "--due" {
				return CLICommand{}, errors.New("too many arguments")
			}
			if len(args) < 4 {
				return CLICommand{}, errors.New("add missing due date")
			}
			if len(args) > 4 {
				return CLICommand{}, errors.New("too many arguments")
			}
			if strings.TrimSpace(args[3]) == "" {
				return CLICommand{}, errors.New("add empty due date")
			}
			dueDate = todo.Date(args[3])
		}

		return CLICommand{Name: "add", Args: []string{args[1]}, DueDate: dueDate}, nil
	case "done":
		if len(args) > 2 {
			return CLICommand{}, errors.New("too many arguments")
		}
		if len(args) < 2 {
			return CLICommand{}, errors.New("done missing ID")
		}

		id, err := parsePositiveID(args[1])
		if err != nil {
			return CLICommand{}, err
		}
		return CLICommand{Name: "done", ID: id}, nil
	case "delete":
		if len(args) > 2 {
			return CLICommand{}, errors.New("too many arguments")
		}
		if len(args) < 2 {
			return CLICommand{}, errors.New("delete missing ID")
		}

		id, err := parsePositiveID(args[1])
		if err != nil {
			return CLICommand{}, err
		}
		return CLICommand{Name: "delete", ID: id}, nil
	case "search":
		if len(args) > 2 {
			return CLICommand{}, errors.New("too many arguments")
		}
		if len(args) < 2 {
			return CLICommand{}, errors.New("search missing keyword")
		}
		if strings.TrimSpace(args[1]) == "" {
			return CLICommand{}, errors.New("search empty keyword")
		}
		return CLICommand{Name: "search", Args: []string{args[1]}}, nil
	default:
		return CLICommand{}, errors.New("unknown command")
	}
}

func parsePositiveID(raw string) (int, error) {
	id, err := strconv.Atoi(raw)
	if err != nil {
		return 0, errors.New("ID must be an integer")
	}
	if id <= 0 {
		return 0, errors.New("ID must be greater than zero")
	}
	return id, nil
}

type CLICommand struct {
	Name    string
	Args    []string
	ID      int
	DueDate todo.Date
}

type AppOptions struct {
	FilePath string
	Help     bool
}
