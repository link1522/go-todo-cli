package main

import (
	"bytes"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"
	"todo-cli/todo"
)

type fakeRepository struct {
	todos     []todo.Todo
	loadError error
	saveError error
}

func (r *fakeRepository) Load() ([]todo.Todo, error) {
	if r.loadError != nil {
		return nil, r.loadError
	}
	return r.todos, nil
}

func (r *fakeRepository) Save(todos []todo.Todo) error {
	if r.saveError != nil {
		return r.saveError
	}
	r.todos = todos
	return nil
}

func TestPrintTodos(t *testing.T) {
	tests := []struct {
		name     string
		todos    []todo.Todo
		expected string
	}{
		{
			name:     "empty todo",
			todos:    []todo.Todo{},
			expected: "",
		},
		{
			name:     "single unfinished",
			todos:    []todo.Todo{{ID: 1, Title: "Learn Go", Done: false}},
			expected: "1. [ ] Learn Go\n",
		},
		{
			name:     "single done",
			todos:    []todo.Todo{{ID: 1, Title: "Learn Go", Done: true}},
			expected: "1. [x] Learn Go\n",
		},
		{
			name: "multiple todos",
			todos: []todo.Todo{
				{ID: 1, Title: "Learn Go", Done: false},
				{ID: 2, Title: "Learn Testing", Done: true},
			},
			expected: "1. [ ] Learn Go\n2. [x] Learn Testing\n",
		},
		{
			name: "single unfinished with due date",
			todos: []todo.Todo{
				{ID: 1, Title: "Learn Go", DueDate: todo.Date("2026-01-02")},
			},
			expected: "1. [ ] Learn Go (Due: 2026-01-02)\n",
		},
		{
			name: "single done with due date",
			todos: []todo.Todo{
				{ID: 1, Title: "Learn Go", Done: true, DueDate: todo.Date("2026-01-02")},
			},
			expected: "1. [x] Learn Go (Due: 2026-01-02)\n",
		},
		{
			name: "multiple todos with mixed due dates",
			todos: []todo.Todo{
				{ID: 1, Title: "Learn Go", Done: true, DueDate: todo.Date("2026-01-02")},
				{ID: 2, Title: "Learn ABC", DueDate: todo.Date("2026-03-04")},
				{ID: 3, Title: "Learn DEF"},
				{ID: 4, Title: "Learn GHI", Done: true},
			},
			expected: "1. [x] Learn Go (Due: 2026-01-02)\n2. [ ] Learn ABC (Due: 2026-03-04)\n3. [ ] Learn DEF\n4. [x] Learn GHI\n",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var buf bytes.Buffer

			printTodos(&buf, tt.todos)

			got := buf.String()
			if tt.expected != got {
				t.Errorf("expected %q, got %q", tt.expected, got)
			}
		})
	}
}

func TestParseCommand(t *testing.T) {
	tests := []struct {
		name   string
		args   []string
		wanted CLICommand
	}{
		{
			name:   "list command",
			args:   []string{"list"},
			wanted: CLICommand{Name: "list"},
		},
		{
			name:   "add command",
			args:   []string{"add", "Learn Go"},
			wanted: CLICommand{Name: "add", Args: []string{"Learn Go"}},
		},
		{
			name:   "done command",
			args:   []string{"done", "3"},
			wanted: CLICommand{Name: "done", ID: 3},
		},
		{
			name:   "delete command",
			args:   []string{"delete", "3"},
			wanted: CLICommand{Name: "delete", ID: 3},
		},
		{
			name:   "search command",
			args:   []string{"search", "Go"},
			wanted: CLICommand{Name: "search", Args: []string{"Go"}},
		},
		{
			name:   "search command 2",
			args:   []string{"search", "Learn Go"},
			wanted: CLICommand{Name: "search", Args: []string{"Learn Go"}},
		},
		{
			name: "search preserve whitespace",
			args: []string{"search", "  Learn Go  "},
			wanted: CLICommand{
				Name: "search",
				Args: []string{"  Learn Go  "},
			},
		},
		{
			name: "add command with due date",
			args: []string{
				"add",
				"Learn Go",
				"--due",
				"2027-01-10",
			},
			wanted: CLICommand{
				Name:    "add",
				Args:    []string{"Learn Go"},
				DueDate: todo.Date("2027-01-10"),
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			command, err := parseCommand(tt.args)

			if err != nil {
				t.Fatal(err)
			}

			if command.Name != tt.wanted.Name {
				t.Errorf("expected %s, got %s", tt.wanted.Name, command.Name)
			}
			if command.ID != tt.wanted.ID {
				t.Errorf("expected %d, got %d", tt.wanted.ID, command.ID)
			}
			if !slices.Equal(command.Args, tt.wanted.Args) {
				t.Errorf("expected %v, got %v", tt.wanted.Args, command.Args)
			}
			if command.DueDate != tt.wanted.DueDate {
				t.Errorf("expected %q, got %q", tt.wanted.DueDate, command.DueDate)
			}
		})
	}
}

func TestParseCommand_Failed(t *testing.T) {
	tests := []struct {
		name         string
		args         []string
		errorMessage string
	}{
		{
			name:         "missing command",
			args:         []string{},
			errorMessage: "missing command",
		},
		{
			name:         "unknown command",
			args:         []string{"unknown"},
			errorMessage: "unknown command",
		},
		{
			name:         "list too many arguments",
			args:         []string{"list", "extra"},
			errorMessage: "too many arguments",
		},
		{
			name:         "add missing title",
			args:         []string{"add"},
			errorMessage: "add missing title",
		},
		{
			name:         "add empty title",
			args:         []string{"add", ""},
			errorMessage: "add empty title",
		},
		{
			name:         "add empty title (space)",
			args:         []string{"add", "   "},
			errorMessage: "add empty title",
		},
		{
			name:         "add too many arguments",
			args:         []string{"add", "Learn", "Go"},
			errorMessage: "too many arguments",
		},

		{
			name:         "done missing id",
			args:         []string{"done"},
			errorMessage: "done missing ID",
		},
		{
			name:         "done id is not a int",
			args:         []string{"done", "abc"},
			errorMessage: "ID must be an integer",
		},
		{
			name:         "done id should greater than zero (0)",
			args:         []string{"done", "0"},
			errorMessage: "ID must be greater than zero",
		},
		{
			name:         "done id should greater than zero (-1)",
			args:         []string{"done", "-1"},
			errorMessage: "ID must be greater than zero",
		},
		{
			name:         "done too many args",
			args:         []string{"done", "3", "extra"},
			errorMessage: "too many arguments",
		},

		{
			name:         "delete missing id",
			args:         []string{"delete"},
			errorMessage: "delete missing ID",
		},
		{
			name:         "delete id is not a int",
			args:         []string{"delete", "abc"},
			errorMessage: "ID must be an integer",
		},
		{
			name:         "delete 0",
			args:         []string{"delete", "0"},
			errorMessage: "ID must be greater than zero",
		},
		{
			name:         "delete -1",
			args:         []string{"delete", "-1"},
			errorMessage: "ID must be greater than zero",
		},
		{
			name:         "delete too many args",
			args:         []string{"delete", "3", "extra"},
			errorMessage: "too many arguments",
		},

		{
			name:         "search missing keyword",
			args:         []string{"search"},
			errorMessage: "search missing keyword",
		},
		{
			name:         "search empty keyword",
			args:         []string{"search", ""},
			errorMessage: "search empty keyword",
		},
		{
			name:         "search empty keyword (space)",
			args:         []string{"search", "   "},
			errorMessage: "search empty keyword",
		},
		{
			name:         "search too many arguments",
			args:         []string{"search", "Go", "extra"},
			errorMessage: "too many arguments",
		},

		{
			name:         "--help unknown",
			args:         []string{"--help"},
			errorMessage: "unknown command",
		},
		{
			name:         "help unknown",
			args:         []string{"help"},
			errorMessage: "unknown command",
		},
		{
			name:         "-h unknown",
			args:         []string{"-h"},
			errorMessage: "unknown command",
		},

		{
			name:         "add due date missing value",
			args:         []string{"add", "Learn Go", "--due"},
			errorMessage: "add missing due date",
		},
		{
			name:         "add due date empty value",
			args:         []string{"add", "Learn Go", "--due", ""},
			errorMessage: "add empty due date",
		},
		{
			name: "add due date too many arguments",
			args: []string{
				"add",
				"Learn Go",
				"--due",
				"2027-01-10",
				"extra",
			},
			errorMessage: "too many arguments",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			command, err := parseCommand(tt.args)
			if err == nil {
				t.Fatalf("expected error with message %s", tt.errorMessage)
			}

			if err.Error() != tt.errorMessage {
				t.Errorf("expected error message: %s, got %s", tt.errorMessage, err.Error())
			}

			if command.Name != "" {
				t.Errorf("expected command name '', got %s", command.Name)
			}
			if command.ID != 0 {
				t.Errorf("expected command ID 0, got %d", command.ID)
			}
			if len(command.Args) > 0 {
				t.Errorf("expected length of command args to be 0, got %d", len(command.Args))
			}
		})
	}
}

func TestRunCLI_List(t *testing.T) {
	todos := []todo.Todo{
		{ID: 1, Title: "Learn Go"},
	}
	fakeRepo := &fakeRepository{
		todos: todos,
	}
	service, err := todo.NewServiceWithRepository(fakeRepo)
	if err != nil {
		t.Fatal(err)
	}
	var buf bytes.Buffer

	err = runCLI(CLICommand{Name: "list"}, service, &buf)
	if err != nil {
		t.Fatal(err)
	}

	wanted := "1. [ ] Learn Go\n"
	if wanted != buf.String() {
		t.Errorf("expected %v, got %v", wanted, buf.String())
	}
}

func TestRunCLI_Add(t *testing.T) {
	todos := []todo.Todo{
		{ID: 1, Title: "Learn Go"},
	}
	fakeRepo := &fakeRepository{
		todos: todos,
	}
	service, err := todo.NewServiceWithRepository(fakeRepo)
	if err != nil {
		t.Fatal(err)
	}

	var buf bytes.Buffer

	err = runCLI(CLICommand{Name: "add", Args: []string{"Sleep"}}, service, &buf)
	if err != nil {
		t.Fatal(err)
	}

	if !strings.Contains(buf.String(), "2. Sleep 添加成功") {
		t.Errorf("unexpected stdout: %q", buf.String())
	}

	todosFromService := service.List()

	if len(todosFromService) != 2 {
		t.Fatal("length of todos from repository should be 2")
	}
	if todosFromService[1].CreatedAt.IsZero() {
		t.Errorf("unexpected createdAt %v", time.Time{})
	}

	got := todosFromService
	got[1].CreatedAt = time.Time{}
	wanted := []todo.Todo{
		{ID: 1, Title: "Learn Go"},
		{ID: 2, Title: "Sleep"},
	}

	if !slices.Equal(wanted, got) {
		t.Errorf("expcted %v, got %v", wanted, got)
	}

	if len(fakeRepo.todos) != 2 {
		t.Fatal("length of todos from repository should be 2")
	}
	if fakeRepo.todos[1].CreatedAt.IsZero() {
		t.Errorf("unexpected createdAt %v", time.Time{})
	}

	got = slices.Clone(fakeRepo.todos)
	got[1].CreatedAt = time.Time{}
	if !slices.Equal(wanted, got) {
		t.Errorf("expcted %v, got %v", wanted, got)
	}
}

func TestRunCLI_Add_SaveFailed(t *testing.T) {
	todos := []todo.Todo{
		{ID: 1, Title: "Learn Go"},
	}
	saveError := errors.New("save failed")
	fakeRepo := &fakeRepository{
		todos:     todos,
		saveError: saveError,
	}
	service, err := todo.NewServiceWithRepository(fakeRepo)
	if err != nil {
		t.Fatal(err)
	}

	var buf bytes.Buffer

	err = runCLI(CLICommand{Name: "add", Args: []string{"Sleep"}}, service, &buf)
	if !errors.Is(err, saveError) {
		t.Fatal("expected save error")
	}

	if buf.Len() != 0 {
		t.Errorf("unexpected stdout: %q", buf.String())
	}

	got := service.List()
	wanted := []todo.Todo{
		{ID: 1, Title: "Learn Go"},
	}

	if !slices.Equal(wanted, got) {
		t.Errorf("expcted %v, got %v", wanted, got)
	}

	if !slices.Equal(wanted, fakeRepo.todos) {
		t.Errorf("expcted %v, got %v", wanted, fakeRepo.todos)
	}
}

func TestRunAppCommand_Error(t *testing.T) {
	tests := []struct {
		name         string
		args         []string
		errorMessage string
	}{
		{
			name:         "unknown command",
			args:         []string{"unknown"},
			errorMessage: "unknown command",
		},
		{
			name:         "add missing title",
			args:         []string{"add"},
			errorMessage: "add missing title",
		},
		{
			name:         "too many arguments",
			args:         []string{"list", "extra"},
			errorMessage: "too many arguments",
		},
		{
			name:         "--help too many arguments",
			args:         []string{"--help", "list"},
			errorMessage: "too many arguments",
		},
		{
			name:         "help unknown command",
			args:         []string{"help"},
			errorMessage: "unknown command",
		},
		{
			name:         "-h unknown command",
			args:         []string{"-h"},
			errorMessage: "unknown command",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var stdout bytes.Buffer
			var stderr bytes.Buffer
			exitCode := runApp(tt.args, &stdout, &stderr)

			if exitCode != 1 {
				t.Errorf("expected 1, got %d", exitCode)
			}

			if stdout.String() != "" {
				t.Errorf("expected \"\", got %s", stdout.String())
			}

			if !strings.Contains(stderr.String(), tt.errorMessage) {
				t.Errorf("unexpected stderr: %q", stderr.String())
			}
		})
	}
}

func TestRunCLI_Done(t *testing.T) {
	todos := []todo.Todo{
		{ID: 1, Title: "Learn Go"},
	}
	fakeRepo := &fakeRepository{
		todos: todos,
	}
	service, err := todo.NewServiceWithRepository(fakeRepo)
	if err != nil {
		t.Fatal(err)
	}
	var buf bytes.Buffer

	err = runCLI(CLICommand{Name: "done", ID: 1}, service, &buf)
	if err != nil {
		t.Fatal(err)
	}

	wantedMsg := "1 已完成"
	if !strings.Contains(buf.String(), wantedMsg) {
		t.Errorf("unexpected stdout: %q", buf.String())
	}

	got := service.List()
	wanted := []todo.Todo{
		{ID: 1, Title: "Learn Go", Done: true},
	}
	if !slices.Equal(wanted, got) {
		t.Errorf("expected %v, got %v", wanted, got)
	}

	if !slices.Equal(wanted, fakeRepo.todos) {
		t.Errorf("expected %v, got %v", wanted, fakeRepo.todos)
	}
}

func TestRunCLI_Done_NotFound(t *testing.T) {
	todos := []todo.Todo{
		{ID: 1, Title: "Learn Go"},
	}
	fakeRepo := &fakeRepository{
		todos: todos,
	}
	service, err := todo.NewServiceWithRepository(fakeRepo)
	if err != nil {
		t.Fatal(err)
	}
	var buf bytes.Buffer

	targetID := 99
	err = runCLI(CLICommand{Name: "done", ID: targetID}, service, &buf)
	if !errors.Is(err, todo.ErrTodoNotFound) {
		t.Errorf("expect error %v, got %v", todo.ErrTodoNotFound, err)
	}
	var notFoundErr *todo.TodoNotFoundError
	if !errors.As(err, &notFoundErr) {
		t.Fatalf("expect error %v, got %v", notFoundErr, err)
	}
	if notFoundErr.ID != targetID {
		t.Errorf("expect ID %d, got %d", targetID, notFoundErr.ID)
	}

	if buf.Len() != 0 {
		t.Errorf("unexpected stdout: %q", buf.String())
	}

	got := service.List()
	wanted := []todo.Todo{
		{ID: 1, Title: "Learn Go"},
	}
	if !slices.Equal(wanted, got) {
		t.Errorf("expected %v, got %v", wanted, got)
	}
}

func TestRunCLI_Done_SaveFailed(t *testing.T) {
	todos := []todo.Todo{
		{ID: 1, Title: "Learn Go"},
	}
	saveError := errors.New("save failed")
	fakeRepo := &fakeRepository{
		todos:     todos,
		saveError: saveError,
	}
	service, err := todo.NewServiceWithRepository(fakeRepo)
	if err != nil {
		t.Fatal(err)
	}
	var buf bytes.Buffer

	err = runCLI(CLICommand{Name: "done", ID: 1}, service, &buf)
	if !errors.Is(err, saveError) {
		t.Fatal("expected save error")
	}
	if len(buf.String()) != 0 {
		t.Errorf("unexpected stdout: %q", buf.String())
	}

	got := service.List()
	wanted := []todo.Todo{
		{ID: 1, Title: "Learn Go"},
	}
	if !slices.Equal(wanted, got) {
		t.Errorf("expected %v, got %v", wanted, got)
	}
	if !slices.Equal(wanted, fakeRepo.todos) {
		t.Errorf("expected %v, got %v", wanted, fakeRepo.todos)
	}
}

func TestParsePositiveID(t *testing.T) {
	id, err := parsePositiveID("3")
	if err != nil {
		t.Fatal(err)
	}
	if id != 3 {
		t.Errorf("expected %d, got %d", 3, id)
	}
}

func TestParsePositiveID_Failed(t *testing.T) {
	tests := []struct {
		name     string
		input    string
		wanted   int
		errorMsg string
	}{
		{
			name:     "not integer",
			input:    "abc",
			wanted:   0,
			errorMsg: "ID must be an integer",
		},
		{
			name:     "zero",
			input:    "0",
			wanted:   0,
			errorMsg: "ID must be greater than zero",
		},
		{
			name:     "-1",
			input:    "-1",
			wanted:   0,
			errorMsg: "ID must be greater than zero",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			id, err := parsePositiveID(tt.input)
			if err == nil {
				t.Fatalf("expected error: %s", tt.errorMsg)
			}
			if id != 0 {
				t.Errorf("expected id 0 when failed, but got %d", id)
			}
			if !strings.Contains(err.Error(), tt.errorMsg) {
				t.Errorf("unexpected error message: %v", err)
			}
		})
	}
}

func TestRunCLI_Delete(t *testing.T) {
	todos := []todo.Todo{
		{ID: 1, Title: "Learn Go"},
		{ID: 2, Title: "Learn Python"},
		{ID: 3, Title: "Learn Rust"},
	}
	fakeRepo := &fakeRepository{
		todos: todos,
	}
	service, err := todo.NewServiceWithRepository(fakeRepo)
	if err != nil {
		t.Fatal(err)
	}
	var buf bytes.Buffer

	err = runCLI(CLICommand{Name: "delete", ID: 2}, service, &buf)
	if err != nil {
		t.Fatal(err)
	}

	wantedMsg := "2 刪除成功"
	if !strings.Contains(buf.String(), wantedMsg) {
		t.Errorf("unexpected stdout: %q", buf.String())
	}

	got := service.List()
	wanted := []todo.Todo{
		{ID: 1, Title: "Learn Go"},
		{ID: 3, Title: "Learn Rust"},
	}
	if !slices.Equal(wanted, got) {
		t.Errorf("expected %v, got %v", wanted, got)
	}

	if !slices.Equal(wanted, fakeRepo.todos) {
		t.Errorf("expected %v, got %v", wanted, fakeRepo.todos)
	}
}

func TestRunCLI_Delete_NotFound(t *testing.T) {
	todos := []todo.Todo{
		{ID: 1, Title: "Learn Go"},
	}
	fakeRepo := &fakeRepository{
		todos: todos,
	}
	service, err := todo.NewServiceWithRepository(fakeRepo)
	if err != nil {
		t.Fatal(err)
	}
	var buf bytes.Buffer

	targetID := 99
	err = runCLI(CLICommand{Name: "delete", ID: targetID}, service, &buf)
	if !errors.Is(err, todo.ErrTodoNotFound) {
		t.Errorf("expect error %v, got %v", todo.ErrTodoNotFound, err)
	}
	var notFoundErr *todo.TodoNotFoundError
	if !errors.As(err, &notFoundErr) {
		t.Fatalf("expect error %v, got %v", notFoundErr, err)
	}
	if notFoundErr.ID != targetID {
		t.Errorf("expect ID %d, got %d", targetID, notFoundErr.ID)
	}

	if buf.Len() != 0 {
		t.Errorf("unexpected stdout: %q", buf.String())
	}

	got := service.List()
	wanted := []todo.Todo{
		{ID: 1, Title: "Learn Go"},
	}
	if !slices.Equal(wanted, got) {
		t.Errorf("expected %v, got %v", wanted, got)
	}
}

func TestRunCLI_Delete_SaveFailed(t *testing.T) {
	todos := []todo.Todo{
		{ID: 1, Title: "Learn Go"},
	}
	saveError := errors.New("save failed")
	fakeRepo := &fakeRepository{
		todos:     todos,
		saveError: saveError,
	}
	service, err := todo.NewServiceWithRepository(fakeRepo)
	if err != nil {
		t.Fatal(err)
	}
	var buf bytes.Buffer

	err = runCLI(CLICommand{Name: "delete", ID: 1}, service, &buf)
	if !errors.Is(err, saveError) {
		t.Fatal("expected save error")
	}
	if len(buf.String()) != 0 {
		t.Errorf("unexpected stdout: %q", buf.String())
	}

	got := service.List()
	wanted := []todo.Todo{
		{ID: 1, Title: "Learn Go"},
	}
	if !slices.Equal(wanted, got) {
		t.Errorf("expected %v, got %v", wanted, got)
	}
	if !slices.Equal(wanted, fakeRepo.todos) {
		t.Errorf("expected %v, got %v", wanted, fakeRepo.todos)
	}
}

func TestRunCLI_Search(t *testing.T) {
	tests := []struct {
		name      string
		todos     []todo.Todo
		keyword   string
		wantedMsg string
	}{
		{
			name: "search matched",
			todos: []todo.Todo{
				{
					ID:    1,
					Title: "Learn Go",
					Done:  true,
				},
				{
					ID:    2,
					Title: "Sleep",
				},
				{
					ID:    3,
					Title: "Learn TS",
				},
			},
			keyword:   "Learn",
			wantedMsg: "1. [x] Learn Go\n3. [ ] Learn TS\n",
		},
		{
			name: "search not found",
			todos: []todo.Todo{
				{
					ID:    1,
					Title: "Learn Go",
					Done:  true,
				},
				{
					ID:    2,
					Title: "Sleep",
				},
				{
					ID:    3,
					Title: "Learn TS",
				},
			},
			keyword:   "apple",
			wantedMsg: "找不到任何項目\n",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			fakeRepo := &fakeRepository{
				todos: slices.Clone(tt.todos),
			}
			service, err := todo.NewServiceWithRepository(fakeRepo)
			if err != nil {
				t.Fatal(err)
			}
			var buf bytes.Buffer

			err = runCLI(CLICommand{Name: "search", Args: []string{tt.keyword}}, service, &buf)
			if err != nil {
				t.Fatal(err)
			}

			if got := buf.String(); got != tt.wantedMsg {
				t.Errorf("expected %q, got %q", tt.wantedMsg, got)
			}

			if !slices.Equal(service.List(), tt.todos) {
				t.Errorf("expected %v, got %v", tt.todos, service.List())
			}
			if !slices.Equal(fakeRepo.todos, tt.todos) {
				t.Errorf("expected %v, got %v", tt.todos, fakeRepo.todos)
			}
		})
	}
}

func TestRunApp_Search(t *testing.T) {
	tests := []struct {
		name      string
		todos     []todo.Todo
		args      []string
		wantedMsg string
	}{
		{
			name: "search matched",
			todos: []todo.Todo{
				{
					ID:    1,
					Title: "Learn Go",
					Done:  true,
				},
				{
					ID:    2,
					Title: "Sleep",
				},
				{
					ID:    3,
					Title: "Learn TS",
				},
			},
			args:      []string{"search", "Learn"},
			wantedMsg: "1. [x] Learn Go\n3. [ ] Learn TS\n",
		},
		{
			name: "search not found",
			todos: []todo.Todo{
				{
					ID:    1,
					Title: "Learn Go",
					Done:  true,
				},
				{
					ID:    2,
					Title: "Sleep",
				},
				{
					ID:    3,
					Title: "Learn TS",
				},
			},
			args:      []string{"search", "apple"},
			wantedMsg: "找不到任何項目\n",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var stdout bytes.Buffer
			var stderr bytes.Buffer
			dir := t.TempDir()
			path := filepath.Join(dir, "todos.json")
			data, err := json.Marshal(tt.todos)
			if err != nil {
				t.Fatal(err)
			}
			err = os.WriteFile(path, data, 0644)
			if err != nil {
				t.Fatal(err)
			}

			code := runAppWithPath(tt.args, &stdout, &stderr, path)
			if code != 0 {
				t.Errorf("expect code 0, got %d", code)
			}
			if stderr.String() != "" {
				t.Errorf("unexpected error message: %s", stderr.String())
			}

			got := stdout.String()
			if tt.wantedMsg != got {
				t.Errorf("expected %q, got %q", tt.wantedMsg, got)
			}

			data, err = os.ReadFile(path)
			if err != nil {
				t.Fatal(err)
			}
			var todosFromFile []todo.Todo
			err = json.Unmarshal(data, &todosFromFile)
			if err != nil {
				t.Fatal(err)
			}
			if !slices.Equal(tt.todos, todosFromFile) {
				t.Errorf("expected %v,got %v", tt.todos, todosFromFile)
			}
		})
	}
}

func TestRunApp_Search_Failed(t *testing.T) {
	tests := []struct {
		name         string
		todos        []todo.Todo
		args         []string
		errorMessage string
	}{
		{
			name: "search missing keyword",
			todos: []todo.Todo{
				{
					ID:    1,
					Title: "Learn Go",
					Done:  true,
				},
			},
			args:         []string{"search"},
			errorMessage: "search missing keyword\n",
		},
		{
			name: "search empty keyword",
			todos: []todo.Todo{
				{
					ID:    1,
					Title: "Learn Go",
					Done:  true,
				},
			},
			args:         []string{"search", ""},
			errorMessage: "search empty keyword\n",
		},
		{
			name: "search empty keyword (space)",
			todos: []todo.Todo{
				{
					ID:    1,
					Title: "Learn Go",
					Done:  true,
				},
			},
			args:         []string{"search", "   "},
			errorMessage: "search empty keyword\n",
		},
		{
			name: "search too many arguments",
			todos: []todo.Todo{
				{
					ID:    1,
					Title: "Learn Go",
					Done:  true,
				},
			},
			args:         []string{"search", "Go", "extra"},
			errorMessage: "too many arguments\n",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var stdout bytes.Buffer
			var stderr bytes.Buffer
			dir := t.TempDir()
			path := filepath.Join(dir, "todos.json")
			data, err := json.Marshal(tt.todos)
			if err != nil {
				t.Fatal(err)
			}
			err = os.WriteFile(path, data, 0644)
			if err != nil {
				t.Fatal(err)
			}

			code := runAppWithPath(tt.args, &stdout, &stderr, path)
			if code != 1 {
				t.Errorf("expect code 1, got %d", code)
			}
			if stdout.String() != "" {
				t.Errorf("unexpected message: %s", stdout.String())
			}

			if got := stderr.String(); got != tt.errorMessage {
				t.Errorf("expected error message: %q, got %q", tt.errorMessage, got)
			}

			data, err = os.ReadFile(path)
			if err != nil {
				t.Fatal(err)
			}
			var todosFromFile []todo.Todo
			err = json.Unmarshal(data, &todosFromFile)
			if err != nil {
				t.Fatal(err)
			}
			if !slices.Equal(tt.todos, todosFromFile) {
				t.Errorf("expected %v,got %v", tt.todos, todosFromFile)
			}
		})
	}
}

const expectedHelp = `Usage:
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
  todo list --file work.json` + "\n"

func TestPrintHelp(t *testing.T) {
	var buf bytes.Buffer
	printHelp(&buf)

	if buf.String() != expectedHelp {
		t.Errorf("expected %q, got %q", expectedHelp, buf.String())
	}
}

func TestRunApp_Help(t *testing.T) {
	tests := []struct {
		name        string
		jsonContent string
		missingJson bool
	}{
		{
			name:        "normal json",
			jsonContent: "[]",
		},
		{
			name:        "missing json",
			missingJson: true,
		},
		{
			name:        "broken json",
			jsonContent: "[{",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			dir := t.TempDir()
			path := filepath.Join(dir, "todos.json")
			if !tt.missingJson {
				err := os.WriteFile(path, []byte(tt.jsonContent), 0644)
				if err != nil {
					t.Fatal(err)
				}
			}
			var stdout bytes.Buffer
			var stderr bytes.Buffer

			code := runAppWithPath([]string{"--help"}, &stdout, &stderr, path)

			if code != 0 {
				t.Errorf("expect exit code %d, got %d", 0, code)
			}
			if stderr.String() != "" {
				t.Errorf("unexpected error: %s", stderr.String())
			}

			if stdout.String() != expectedHelp {
				t.Errorf("expected %q, got %q", expectedHelp, stdout.String())
			}

			if tt.missingJson {
				_, err := os.Stat(path)
				if !errors.Is(err, os.ErrNotExist) {
					t.Errorf("expected todos.json to not exist, got error: %v", err)
				}
			} else {
				data, err := os.ReadFile(path)
				if err != nil {
					t.Fatal(err)
				}
				gotJson := string(data)
				if gotJson != tt.jsonContent {
					t.Errorf("expected %v, got %v", tt.jsonContent, gotJson)
				}
			}
		})
	}
}

func TestParseAppOptions(t *testing.T) {
	tests := []struct {
		name        string
		args        []string
		defaultPath string
		wantOptions AppOptions
		wantArgs    []string
		wantErr     string
	}{
		{
			name:        "Default path",
			args:        []string{"list"},
			defaultPath: "test.json",
			wantOptions: AppOptions{
				FilePath: "test.json",
				Help:     false,
			},
			wantArgs: []string{"list"},
		},
		{
			name:        "Custom file",
			args:        []string{"--file", "work.json", "list"},
			defaultPath: "test.json",
			wantOptions: AppOptions{
				FilePath: "work.json",
				Help:     false,
			},
			wantArgs: []string{"list"},
		},
		{
			name:        "Equals syntax",
			args:        []string{"--file=work.json", "list"},
			defaultPath: "test.json",
			wantOptions: AppOptions{
				FilePath: "work.json",
				Help:     false,
			},
			wantArgs: []string{"list"},
		},
		{
			name:        "Preserve arguments",
			args:        []string{"--file", "work.json", "add", "Learn Go"},
			defaultPath: "test.json",
			wantOptions: AppOptions{
				FilePath: "work.json",
				Help:     false,
			},
			wantArgs: []string{"add", "Learn Go"},
		},
		{
			name:        "Preserve path",
			args:        []string{"--file= work.json ", "list"},
			defaultPath: " test.json ",
			wantOptions: AppOptions{
				FilePath: " work.json ",
				Help:     false,
			},
			wantArgs: []string{"list"},
		},
		{
			name:        "Help only",
			args:        []string{"--help"},
			defaultPath: "test.json",
			wantOptions: AppOptions{
				FilePath: "test.json",
				Help:     true,
			},
		},
		{
			name:        "Explicit false help",
			args:        []string{"--help=false", "list"},
			defaultPath: "test.json",
			wantOptions: AppOptions{
				FilePath: "test.json",
				Help:     false,
			},
			wantArgs: []string{"list"},
		},
		{
			name:        "File with false help",
			args:        []string{"--file", "work.json", "--help=false", "list"},
			defaultPath: "test.json",
			wantOptions: AppOptions{
				FilePath: "work.json",
				Help:     false,
			},
			wantArgs: []string{"list"},
		},
		{
			name:        "Flag after command",
			args:        []string{"list", "--file", "work.json"},
			defaultPath: "test.json",
			wantOptions: AppOptions{
				FilePath: "test.json",
				Help:     false,
			},
			wantArgs: []string{"list", "--file", "work.json"},
		},
		{
			name:        "Missing command",
			args:        []string{"--file", "work.json"},
			defaultPath: "test.json",
			wantOptions: AppOptions{
				FilePath: "work.json",
				Help:     false,
			},
		},

		{
			name:        "Empty file",
			args:        []string{"--file=", "list"},
			defaultPath: "test.json",
			wantErr:     "file path cannot be empty",
		},
		{
			name:        "Blank file",
			args:        []string{"--file= ", "list"},
			defaultPath: "test.json",
			wantErr:     "file path cannot be empty",
		},
		{
			name:        "Missing flag value",
			args:        []string{"--file"},
			defaultPath: "test.json",
			wantErr:     "flag needs an argument: -file",
		},
		{
			name:        "Unknown flag",
			args:        []string{"--unknown", "list"},
			defaultPath: "test.json",
			wantErr:     "flag provided but not defined: -unknown",
		},
		{
			name:        "File and help conflict",
			args:        []string{"--file", "work.json", "--help"},
			defaultPath: "test.json",
			wantErr:     "--file and --help cannot be used together",
		},
		{
			name:        "Reverse flag conflict",
			args:        []string{"--help", "--file", "work.json"},
			defaultPath: "test.json",
			wantErr:     "--file and --help cannot be used together",
		},
		{
			name:        "Explicit default conflict",
			args:        []string{"--file", "test.json", "--help"},
			defaultPath: "test.json",
			wantErr:     "--file and --help cannot be used together",
		},
		{
			name:        "Help with arguments",
			args:        []string{"--help", "list"},
			defaultPath: "test.json",
			wantErr:     "too many arguments",
		},
		{
			name:        "Unsupported short help",
			args:        []string{"-h"},
			defaultPath: "test.json",
			wantErr:     "unknown command",
		},
		{
			name:        "Invalid default path",
			args:        []string{"list"},
			defaultPath: "",
			wantErr:     "file path cannot be empty",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			options, args, err := parseAppOptions(
				tt.args,
				tt.defaultPath,
			)

			if tt.wantErr != "" {
				if err == nil {
					t.Fatalf("expected error: %s", tt.wantErr)
				}

				if tt.wantErr != err.Error() {
					t.Errorf("expected error: %s, got %s", tt.wantErr, err.Error())
				}

				return
			}

			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}

			if options != tt.wantOptions {
				t.Errorf("expected %+v, got %+v", tt.wantOptions, options)
			}

			if !slices.Equal(tt.wantArgs, args) {
				t.Errorf("expected %v, got %v", tt.wantArgs, args)
			}
		})
	}
}

func writeTestTodos(
	t *testing.T,
	path string,
	todos []todo.Todo,
) {
	t.Helper()

	data, err := json.Marshal(todos)
	if err != nil {
		t.Fatal(err)
	}
	err = os.WriteFile(path, data, 0644)
	if err != nil {
		t.Fatal(err)
	}
}

func readTestTodos(
	t *testing.T,
	path string,
) []todo.Todo {
	t.Helper()

	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	var todos []todo.Todo
	err = json.Unmarshal(data, &todos)
	if err != nil {
		t.Fatal(err)
	}

	return todos
}

func TestRunApp_FileSelection(t *testing.T) {
	tests := []struct {
		name                string
		args                []string
		expectedDefaultPath bool
	}{
		{
			name:                "Default path",
			args:                []string{"list"},
			expectedDefaultPath: true,
		},
		{
			name: "Custom path",
			args: []string{"--file", "work.json", "list"},
		},
		{
			name: "Equals syntax",
			args: []string{"--file=work.json", "list"},
		},
		{
			name:                "Explicit false help",
			args:                []string{"--help=false", "list"},
			expectedDefaultPath: true,
		},
		{
			name:                "End of flags",
			args:                []string{"--", "list"},
			expectedDefaultPath: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			defaultPath := filepath.Join(t.TempDir(), "default.json")
			defaultTodos := []todo.Todo{
				{
					ID:    1,
					Title: "Learn Go",
				},
				{
					ID:    2,
					Title: "Read Book",
					Done:  true,
				},
			}
			writeTestTodos(t, defaultPath, defaultTodos)

			customPath := filepath.Join(t.TempDir(), "work.json")
			customTodos := []todo.Todo{
				{
					ID:    10,
					Title: "Fix Bug",
				},
				{
					ID:    11,
					Title: "Code Review",
					Done:  true,
				},
			}
			writeTestTodos(t, customPath, customTodos)

			var stdout bytes.Buffer
			var stderr bytes.Buffer

			for i := range tt.args {
				if strings.Contains(tt.args[i], "work.json") {
					tt.args[i] = strings.ReplaceAll(tt.args[i], "work.json", customPath)
				}
			}

			exitCode := runAppWithPath(tt.args, &stdout, &stderr, defaultPath)
			if exitCode != 0 {
				t.Fatalf("expected exit code 0, got %d", exitCode)
			}

			if stderr.String() != "" {
				t.Errorf("unexpected error: %s", stderr.String())
			}

			wantedDefault := "1. [ ] Learn Go\n2. [x] Read Book\n"
			wantedCostom := "10. [ ] Fix Bug\n11. [x] Code Review\n"

			if tt.expectedDefaultPath {
				if stdout.String() != wantedDefault {
					t.Errorf("expected %s, got %s", wantedDefault, stdout.String())
				}
			} else {
				if stdout.String() != wantedCostom {
					t.Errorf("expected %s, got %s", wantedCostom, stdout.String())
				}
			}

			gotDefaultTodos := readTestTodos(t, defaultPath)
			if !slices.Equal(gotDefaultTodos, defaultTodos) {
				t.Errorf("expected %+v, got %+v", defaultTodos, gotDefaultTodos)
			}

			gotcustomTodos := readTestTodos(t, customPath)
			if !slices.Equal(gotcustomTodos, customTodos) {
				t.Errorf("expected %+v, got %+v", customTodos, gotcustomTodos)
			}
		})
	}
}

func TestRunApp_FileIsolation(t *testing.T) {
	tests := []struct {
		name               string
		args               []string
		noInitCustom       bool
		wantedStdout       string
		addToDefault       bool
		wantedDefaultTodos []todo.Todo
		wantedCustomTodos  []todo.Todo
	}{
		{
			name:         "寫入自訂檔案",
			args:         []string{"--file", "work.json", "add", "Write Tests"},
			wantedStdout: "12. Write Tests 添加成功\n",
			addToDefault: false,
			wantedDefaultTodos: []todo.Todo{
				{
					ID:    1,
					Title: "Learn Go",
				},
				{
					ID:    2,
					Title: "Read Book",
					Done:  true,
				},
			},
			wantedCustomTodos: []todo.Todo{
				{
					ID:    10,
					Title: "Fix Bug",
				},
				{
					ID:    11,
					Title: "Code Review",
					Done:  true,
				},
				{
					ID:    12,
					Title: "Write Tests",
				},
			},
		},
		{
			name:         "寫入預設檔案",
			args:         []string{"add", "Learn Testing"},
			wantedStdout: "3. Learn Testing 添加成功\n",
			addToDefault: true,
			wantedDefaultTodos: []todo.Todo{
				{
					ID:    1,
					Title: "Learn Go",
				},
				{
					ID:    2,
					Title: "Read Book",
					Done:  true,
				},
				{
					ID:    3,
					Title: "Learn Testing",
				},
			},
			wantedCustomTodos: []todo.Todo{
				{
					ID:    10,
					Title: "Fix Bug",
				},
				{
					ID:    11,
					Title: "Code Review",
					Done:  true,
				},
			},
		},
		{
			name:         "保留 Flag-like Argument",
			args:         []string{"--file", "work.json", "add", "--help"},
			wantedStdout: "12. --help 添加成功\n",
			addToDefault: false,
			wantedDefaultTodos: []todo.Todo{
				{
					ID:    1,
					Title: "Learn Go",
				},
				{
					ID:    2,
					Title: "Read Book",
					Done:  true,
				},
			},
			wantedCustomTodos: []todo.Todo{
				{
					ID:    10,
					Title: "Fix Bug",
				},
				{
					ID:    11,
					Title: "Code Review",
					Done:  true,
				},
				{
					ID:    12,
					Title: "--help",
				},
			},
		},
		{
			name:         "自訂檔案不存在",
			args:         []string{"--file", "work.json", "add", "New Task"},
			noInitCustom: true,
			wantedStdout: "1. New Task 添加成功\n",
			addToDefault: false,
			wantedDefaultTodos: []todo.Todo{
				{
					ID:    1,
					Title: "Learn Go",
				},
				{
					ID:    2,
					Title: "Read Book",
					Done:  true,
				},
			},
			wantedCustomTodos: []todo.Todo{
				{
					ID:    1,
					Title: "New Task",
				},
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			defaultPath := filepath.Join(t.TempDir(), "default.json")
			defaultTodos := []todo.Todo{
				{
					ID:    1,
					Title: "Learn Go",
				},
				{
					ID:    2,
					Title: "Read Book",
					Done:  true,
				},
			}
			writeTestTodos(t, defaultPath, defaultTodos)

			customPath := filepath.Join(t.TempDir(), "work.json")
			customTodos := []todo.Todo{
				{
					ID:    10,
					Title: "Fix Bug",
				},
				{
					ID:    11,
					Title: "Code Review",
					Done:  true,
				},
			}
			if !tt.noInitCustom {
				writeTestTodos(t, customPath, customTodos)
			}

			var stdout bytes.Buffer
			var stderr bytes.Buffer

			for i := range tt.args {
				if strings.Contains(tt.args[i], "work.json") {
					tt.args[i] = strings.ReplaceAll(tt.args[i], "work.json", customPath)
				}
			}

			exitCode := runAppWithPath(tt.args, &stdout, &stderr, defaultPath)
			if exitCode != 0 {
				t.Fatalf("expected exit code 0, got %d", exitCode)
			}

			if stderr.String() != "" {
				t.Errorf("unexpected error: %s", stderr.String())
			}

			if stdout.String() != tt.wantedStdout {
				t.Errorf("expected %s, got %s", tt.wantedStdout, stdout.String())
			}

			got := readTestTodos(t, defaultPath)

			if tt.addToDefault {
				if len(got) != len(tt.wantedDefaultTodos) {
					t.Fatalf("expected %d, got %d", len(tt.wantedDefaultTodos), len(got))
				}
				if got[len(got)-1].CreatedAt.IsZero() {
					t.Errorf("unexpected createdAt %v", time.Time{})
				}
				got[len(got)-1].CreatedAt = time.Time{}
			}
			if !slices.Equal(got, tt.wantedDefaultTodos) {
				t.Errorf("expected %+v, got %+v", tt.wantedDefaultTodos, got)
			}

			got = readTestTodos(t, customPath)
			if !tt.addToDefault {
				if len(got) != len(tt.wantedCustomTodos) {
					t.Fatalf("expected %d, got %d", len(tt.wantedCustomTodos), len(got))
				}
				if got[len(got)-1].CreatedAt.IsZero() {
					t.Errorf("unexpected createdAt %v", time.Time{})
				}

				got[len(got)-1].CreatedAt = time.Time{}
			}

			if !slices.Equal(got, tt.wantedCustomTodos) {
				t.Errorf("expected %+v, got %+v", tt.wantedCustomTodos, got)
			}
		})
	}
}

func TestRunApp_GlobalFlags_Error(t *testing.T) {
	tests := []struct {
		name         string
		args         []string
		wantedStderr string
	}{
		{
			name:         "--file",
			args:         []string{"--file"},
			wantedStderr: "flag needs an argument: -file\n",
		},
		{
			name:         "--file= list",
			args:         []string{"--file=", "list"},
			wantedStderr: "file path cannot be empty\n",
		},
		{
			name:         "--unknown list",
			args:         []string{"--unknown", "list"},
			wantedStderr: "flag provided but not defined: -unknown\n",
		},
		{
			name:         "--file work.json --help",
			args:         []string{"--file", "work.json", "--help"},
			wantedStderr: "--file and --help cannot be used together\n",
		},
		{
			name:         "--help --file work.json",
			args:         []string{"--help", "--file", "work.json"},
			wantedStderr: "--file and --help cannot be used together\n",
		},
		{
			name:         "--file work.json",
			args:         []string{"--file", "work.json"},
			wantedStderr: "missing command\n",
		},
		{
			name:         "list --file work.json",
			args:         []string{"list", "--file", "work.json"},
			wantedStderr: "too many arguments\n",
		},
		{
			name:         "-- --help",
			args:         []string{"--", "--help"},
			wantedStderr: "unknown command\n",
		},
		{
			name:         "--file work.json -- --help",
			args:         []string{"--file", "work.json", "--", "--help"},
			wantedStderr: "unknown command\n",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			defaultPath := filepath.Join(t.TempDir(), "default.json")
			defaultTodos := []todo.Todo{
				{
					ID:    1,
					Title: "Learn Go",
				},
				{
					ID:    2,
					Title: "Read Book",
					Done:  true,
				},
			}
			writeTestTodos(t, defaultPath, defaultTodos)

			customPath := filepath.Join(t.TempDir(), "work.json")
			customTodos := []todo.Todo{
				{
					ID:    10,
					Title: "Fix Bug",
				},
				{
					ID:    11,
					Title: "Code Review",
					Done:  true,
				},
			}
			writeTestTodos(t, customPath, customTodos)

			var stdout bytes.Buffer
			var stderr bytes.Buffer

			for i := range tt.args {
				if strings.Contains(tt.args[i], "work.json") {
					tt.args[i] = strings.ReplaceAll(tt.args[i], "work.json", customPath)
				}
			}

			exitCode := runAppWithPath(tt.args, &stdout, &stderr, defaultPath)
			if exitCode != 1 {
				t.Fatalf("expected exit code 1, got %d", exitCode)
			}

			if stdout.String() != "" {
				t.Errorf("unexpected message: %s", stdout.String())
			}

			if stderr.String() != tt.wantedStderr {
				t.Errorf("expected error %s, got %s", tt.wantedStderr, stderr.String())
			}

			gotDefaultTodos := readTestTodos(t, defaultPath)
			if !slices.Equal(gotDefaultTodos, defaultTodos) {
				t.Errorf("expected %+v, got %+v", defaultTodos, gotDefaultTodos)
			}

			gotcustomTodos := readTestTodos(t, customPath)
			if !slices.Equal(gotcustomTodos, customTodos) {
				t.Errorf("expected %+v, got %+v", customTodos, gotcustomTodos)
			}
		})
	}
}

func TestRunAppWithPath_InvalidPersistedData_List(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "todos.json")
	originalData := []byte(`[
		{
			"id": 1,
			"title": "Learn Go",
			"done": false,
			"priority": 0
		},
		{
			"id": 0,
			"title": "Write tests",
			"done": false,
			"priority": 0
		}
	]`)
	args := []string{"list"}
	err := os.WriteFile(path, originalData, 0644)
	if err != nil {
		t.Fatal(err)
	}

	var stdout bytes.Buffer
	var stderr bytes.Buffer
	exitCode := runAppWithPath(args, &stdout, &stderr, path)

	if exitCode != 1 {
		t.Errorf("expected 1, got %d", exitCode)
	}
	if stdout.String() != "" {
		t.Errorf("expected '', got %q", stdout.String())
	}
	gotErr := stderr.String()

	for _, want := range []string{
		"validate " + path + " failed:",
		"invalid todo collection:",
		"index 1: invalid todo: id: must be positive",
	} {
		if !strings.Contains(gotErr, want) {
			t.Errorf("expected stderr to contain %q, got %q", want, gotErr)
		}
	}

	actualData, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}

	if !bytes.Equal(originalData, actualData) {
		t.Errorf("expected %q, got %q", originalData, actualData)
	}
}

func TestRunAppWithPath_InvalidPersistedData_WriteOperations(t *testing.T) {
	tests := []struct {
		name string
		args []string
	}{
		{
			name: "add",
			args: []string{"add", "Learn Go"},
		},
		{
			name: "done",
			args: []string{"done", "1"},
		},
		{
			name: "delete",
			args: []string{"delete", "1"},
		},
	}

	originalData := []byte(`[
		{
			"id": 1,
			"title": "Learn Go",
			"done": false,
			"priority": 0
		},
		{
			"id": 0,
			"title": "Write tests",
			"done": false,
			"priority": 0
		}
	]`)

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			dir := t.TempDir()
			path := filepath.Join(dir, "todos.json")
			err := os.WriteFile(path, originalData, 0644)
			if err != nil {
				t.Fatal(err)
			}

			var stdout bytes.Buffer
			var stderr bytes.Buffer
			exitCode := runAppWithPath(tt.args, &stdout, &stderr, path)

			if exitCode != 1 {
				t.Errorf("expected 1, got %d", exitCode)
			}
			if stdout.String() != "" {
				t.Errorf("expected '', got %q", stdout.String())
			}
			gotErr := stderr.String()

			for _, want := range []string{
				"validate " + path + " failed:",
				"invalid todo collection:",
				"index 1: invalid todo: id: must be positive",
			} {
				if !strings.Contains(gotErr, want) {
					t.Errorf("expected stderr to contain %q, got %q", want, gotErr)
				}
			}

			actualData, err := os.ReadFile(path)
			if err != nil {
				t.Fatal(err)
			}

			if !bytes.Equal(originalData, actualData) {
				t.Errorf("expected %q, got %q", originalData, actualData)
			}
		})
	}
}

func TestRunAppWithPath_Done(t *testing.T) {
	initialTodos := []todo.Todo{
		{ID: 1, Title: "Learn Go", Priority: todo.PriorityLow},
		{ID: 2, Title: "Write Tests", Priority: todo.PriorityLow},
		{ID: 3, Title: "Review Code", Done: true, Priority: todo.PriorityLow},
	}

	expectedTodos := []todo.Todo{
		{ID: 1, Title: "Learn Go", Priority: todo.PriorityLow},
		{ID: 2, Title: "Write Tests", Done: true, Priority: todo.PriorityLow},
		{ID: 3, Title: "Review Code", Done: true, Priority: todo.PriorityLow},
	}

	dir := t.TempDir()
	path := filepath.Join(dir, "todos.json")
	writeTestTodos(t, path, initialTodos)

	var stdout bytes.Buffer
	var stderr bytes.Buffer

	args := []string{"done", "2"}
	exitCode := runAppWithPath(args, &stdout, &stderr, path)

	if exitCode != 0 {
		t.Errorf("expected 0, got %d", exitCode)
	}

	got := readTestTodos(t, path)

	if !slices.Equal(expectedTodos, got) {
		t.Errorf("expected %v, got %v", expectedTodos, got)

	}
	if got, want := stdout.String(), "2 已完成\n"; got != want {
		t.Errorf("expected %q, got %q", want, got)
	}
	if got := stderr.String(); got != "" {
		t.Errorf("unexpected stderr: %q", got)
	}
}

func TestRunAppWithPath_Delete(t *testing.T) {
	initialTodos := []todo.Todo{
		{ID: 1, Title: "Learn Go", Priority: todo.PriorityLow},
		{ID: 2, Title: "Write Tests", Priority: todo.PriorityLow},
		{ID: 3, Title: "Review Code", Done: true, Priority: todo.PriorityLow},
	}

	expectedTodos := []todo.Todo{
		{ID: 1, Title: "Learn Go", Priority: todo.PriorityLow},
		{ID: 3, Title: "Review Code", Done: true, Priority: todo.PriorityLow},
	}

	dir := t.TempDir()
	path := filepath.Join(dir, "todos.json")
	writeTestTodos(t, path, initialTodos)

	var stdout bytes.Buffer
	var stderr bytes.Buffer

	args := []string{"delete", "2"}
	exitCode := runAppWithPath(args, &stdout, &stderr, path)

	if exitCode != 0 {
		t.Errorf("expected 0, got %d", exitCode)
	}

	got := readTestTodos(t, path)

	if !slices.Equal(expectedTodos, got) {
		t.Errorf("expected %v, got %v", expectedTodos, got)

	}
	if got, want := stdout.String(), "2 刪除成功\n"; got != want {
		t.Errorf("expected %q, got %q", want, got)
	}
	if got := stderr.String(); got != "" {
		t.Errorf("unexpected stderr: %q", got)
	}

}

func TestRunAppWithPath_Add_WithDueDate(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "todos.json")
	initialTodos := []todo.Todo{
		{ID: 1, Title: "Learn Go"},
	}
	writeTestTodos(t, path, initialTodos)

	args := []string{"add", "Write Tests", "--due", "2027-01-10"}
	var stdout bytes.Buffer
	var stderr bytes.Buffer

	exitCode := runAppWithPath(args, &stdout, &stderr, path)
	if exitCode != 0 {
		t.Errorf("expected 0, got %d", exitCode)
	}
	wantStdout := "2. Write Tests 添加成功\n"
	if stdout.String() != wantStdout {
		t.Errorf("expected %q, got %q", wantStdout, stdout.String())
	}
	if stderr.String() != "" {
		t.Errorf("unexpected error: %q", stderr.String())
	}

	got := readTestTodos(t, path)

	if len(got) != 2 {
		t.Fatalf("expected 2, got %d", len(got))
	}
	if got[0] != initialTodos[0] {
		t.Errorf("expected %v, got %v", initialTodos[0], got[0])
	}
	want := todo.Todo{
		ID:      2,
		Title:   "Write Tests",
		DueDate: "2027-01-10",
	}
	if got[1].CreatedAt.IsZero() {
		t.Errorf("unexpected createdAt %v", time.Time{})
	}
	got[1].CreatedAt = time.Time{}
	if got[1] != want {
		t.Errorf("expected %v, got %v", want, got[1])
	}
}

func TestRunAppWithPath_Add_InvalidDueDate(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "todos.json")
	initialTodos := []todo.Todo{
		{ID: 1, Title: "Learn Go"},
	}
	beforeData, err := json.Marshal(initialTodos)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, beforeData, 0644); err != nil {
		t.Fatal(err)
	}

	args := []string{"add", "Write Tests", "--due", "2027-02-29"}
	var stdout bytes.Buffer
	var stderr bytes.Buffer

	exitCode := runAppWithPath(args, &stdout, &stderr, path)
	if exitCode != 1 {
		t.Errorf("expected 1, got %d", exitCode)
	}
	if stdout.String() != "" {
		t.Errorf("unexpected stdout %q", stdout.String())
	}
	wantStderr := "create todo failed: invalid todo: due_date: invalid date\n"
	if stderr.String() != wantStderr {
		t.Errorf("expected: %q, got %q", wantStderr, stderr.String())
	}

	afterData, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}

	if !bytes.Equal(beforeData, afterData) {
		t.Errorf("expected %q, got %q", beforeData, afterData)
	}
}

func TestRunAppWithPath_List_WithDueDate(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "todos.json")
	initialTodos := []todo.Todo{
		{ID: 1, Title: "Learn Go", DueDate: "2027-01-10"},
		{ID: 2, Title: "Write Tests", Done: true},
		{ID: 3, Title: "Review Code", Done: true, DueDate: "2027-01-15"},
		{ID: 4, Title: "Read Docs"},
	}
	beforeData, err := json.Marshal(initialTodos)
	if err != nil {
		t.Fatal(err)
	}
	err = os.WriteFile(path, beforeData, 0644)
	if err != nil {
		t.Fatal(err)
	}

	var stdout bytes.Buffer
	var stderr bytes.Buffer
	args := []string{"list"}

	exitCode := runAppWithPath(args, &stdout, &stderr, path)
	if exitCode != 0 {
		t.Errorf("expected 0 got %d", exitCode)
	}
	wantStdout := "1. [ ] Learn Go (Due: 2027-01-10)\n2. [x] Write Tests\n3. [x] Review Code (Due: 2027-01-15)\n4. [ ] Read Docs\n"
	if stdout.String() != wantStdout {
		t.Errorf("expected %q, got %q", wantStdout, stdout.String())
	}
	if stderr.String() != "" {
		t.Errorf("unexpected error: %s", stderr.String())
	}

	afterData, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(beforeData, afterData) {
		t.Errorf("expected %q, got %q", beforeData, afterData)
	}
}

func TestRunAppWithPath_Search_WithDueDate(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "todos.json")
	initialTodos := []todo.Todo{
		{ID: 1, Title: "Learn Go", DueDate: "2027-01-10"},
		{ID: 2, Title: "Write Tests", DueDate: "2027-01-15"},
		{ID: 3, Title: "Learn Testing", Done: true, DueDate: "2027-01-20"},
		{ID: 4, Title: "Learn SQL"},
	}
	beforeData, err := json.Marshal(initialTodos)
	if err != nil {
		t.Fatal(err)
	}
	err = os.WriteFile(path, beforeData, 0644)
	if err != nil {
		t.Fatal(err)
	}

	var stdout bytes.Buffer
	var stderr bytes.Buffer
	args := []string{"search", "Learn"}

	exitCode := runAppWithPath(args, &stdout, &stderr, path)
	if exitCode != 0 {
		t.Errorf("expected 0 got %d", exitCode)
	}
	wantStdout := "1. [ ] Learn Go (Due: 2027-01-10)\n3. [x] Learn Testing (Due: 2027-01-20)\n4. [ ] Learn SQL\n"
	if stdout.String() != wantStdout {
		t.Errorf("expected %q, got %q", wantStdout, stdout.String())
	}
	if stderr.String() != "" {
		t.Errorf("unexpected error: %s", stderr.String())
	}

	afterData, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(beforeData, afterData) {
		t.Errorf("expected %q, got %q", beforeData, afterData)
	}
}
