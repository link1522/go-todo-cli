package storage

import (
	"bytes"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"slices"
	"testing"
	"todo-cli/todo"
)

func TestJSONRepository(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "todos.json")

	jsonRepo := NewJSONRepository(path)

	todos := []todo.Todo{
		{ID: 1, Title: "aaaa"},
		{ID: 2, Title: "bbbb"},
	}

	err := jsonRepo.Save(todos)
	if err != nil {
		t.Fatalf("got error: %v", err)
	}

	got, err := jsonRepo.Load()
	if err != nil {
		t.Fatalf("Load() failed: %v", err)
	}

	if !slices.Equal(todos, got) {
		t.Errorf("expected %v, got %v", todos, got)
	}
}

func TestJSONRepository_DifferentPath(t *testing.T) {
	dir := t.TempDir()
	path1 := filepath.Join(dir, "todos1.json")
	path2 := filepath.Join(dir, "todos2.json")

	jsonRepo1 := NewJSONRepository(path1)

	todos1 := []todo.Todo{
		{ID: 1, Title: "aaaa"},
		{ID: 2, Title: "bbbb"},
	}

	err := jsonRepo1.Save(todos1)
	if err != nil {
		t.Fatalf("got error: %v", err)
	}

	got, err := jsonRepo1.Load()
	if err != nil {
		t.Fatalf("Load() failed: %v", err)
	}

	if !slices.Equal(todos1, got) {
		t.Errorf("expected %v, got %v", todos1, got)
	}

	jsonRepo2 := NewJSONRepository(path2)

	todos2 := []todo.Todo{
		{ID: 3, Title: "cccc"},
		{ID: 4, Title: "dddd"},
	}

	err = jsonRepo2.Save(todos2)
	if err != nil {
		t.Fatalf("got error: %v", err)
	}

	got, err = jsonRepo2.Load()
	if err != nil {
		t.Fatalf("Load() failed: %v", err)
	}

	if !slices.Equal(todos2, got) {
		t.Errorf("expected %v, got %v", todos2, got)
	}

	got1, err := jsonRepo1.Load()
	if err != nil {
		t.Fatalf("Load repo1 failed: %v", err)
	}

	if !slices.Equal(todos1, got1) {
		t.Errorf("repo1 expected %v, got %v", todos1, got1)
	}
}

func assertCollectionValidationError(
	t *testing.T,
	err error,
	want []todo.IndexedTodoValidationError,
) {
	t.Helper()

	if err == nil {
		t.Fatal("expected validation error, got nil")
	}

	if !errors.Is(err, todo.ErrInvalidTodo) {
		t.Errorf("expected %v, got %v", todo.ErrInvalidTodo, err)
	}

	var collectionValidationError *todo.CollectionValidationError
	if !errors.As(err, &collectionValidationError) {
		t.Fatalf("expected %v, got %v", collectionValidationError, err)
	}
	if collectionValidationError == nil {
		t.Fatal("collectionValidationError should not be nil")
	}
	if len(want) != len(collectionValidationError.Errors) {
		t.Fatalf("expected %d, got %d", len(want), len(collectionValidationError.Errors))
	}

	for i, wantIndexedErr := range want {
		gotIndexedErr := collectionValidationError.Errors[i]

		if wantIndexedErr.Index != gotIndexedErr.Index {
			t.Errorf("errors[%d].Index: want %d, got %d", i, wantIndexedErr.Index, gotIndexedErr.Index)
		}

		if gotIndexedErr.Err == nil {
			t.Fatalf("collectionValidationError.Errors[%d] should not be nil", i)
		}
		if wantIndexedErr.Err == nil {
			t.Fatalf("want.Errors[%d] should not be nil", i)
		}

		if !slices.Equal(wantIndexedErr.Err.Errors, gotIndexedErr.Err.Errors) {
			t.Errorf("expected %v, got %v", wantIndexedErr.Err.Errors, gotIndexedErr.Err.Errors)
		}
	}
}

func TestJSONRepository_LoadInvalidTodos(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "todos.json")
	data := `[
    {
        "id": 1,
        "title": "Learn Go",
        "done": false,
        "priority": 0
    },
    {
        "id": 0,
        "title": "   ",
        "done": false,
        "priority": 99
    },
    {
        "id": 3,
        "title": "Write tests",
        "done": true,
        "priority": 2,
		"due_date": "2027-02-29"
    },
    {
        "id": -1,
        "title": "Read documentation",
        "done": false,
        "priority": 1
    }
]`
	if err := os.WriteFile(path, []byte(data), 0644); err != nil {
		t.Fatal(err)
	}

	jsonRepo := NewJSONRepository(path)

	_, err := jsonRepo.Load()

	assertCollectionValidationError(t, err, []todo.IndexedTodoValidationError{
		{
			Index: 1,
			Err: &todo.ValidationError{
				Errors: []todo.FieldError{
					{
						Field:  "id",
						Value:  0,
						Reason: "must be positive",
					},
					{
						Field:  "title",
						Value:  "   ",
						Reason: "cannot be blank",
					},
					{
						Field:  "priority",
						Value:  todo.Priority(99),
						Reason: "invalid priority",
					},
				},
			},
		},
		{
			Index: 2,
			Err: &todo.ValidationError{
				Errors: []todo.FieldError{
					{
						Field:  "due_date",
						Value:  todo.Date("2027-02-29"),
						Reason: "invalid date",
					},
				},
			},
		},
		{
			Index: 3,
			Err: &todo.ValidationError{
				Errors: []todo.FieldError{
					{
						Field:  "id",
						Value:  -1,
						Reason: "must be positive",
					},
				},
			},
		},
	})
}

func TestJSONRepository_SaveInvalidTodos_ExistingFile(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "todos.json")
	originalData := []byte(`[
		{
			"id": 10,
			"title": "Existing todo",
			"done": true,
			"priority": 2
		}
	]`)
	err := os.WriteFile(path, originalData, 0644)
	if err != nil {
		t.Fatal(err)
	}

	jsonRepo := NewJSONRepository(path)

	invalidTodos := []todo.Todo{
		{ID: 1, Title: "Learn Go"},
		{ID: 0, Title: "   ", Priority: todo.Priority(99)},
		{ID: 3, Title: "Write tests", DueDate: todo.Date("2027-02-29")},
		{ID: -1, Title: "Read documentation"},
	}

	err = jsonRepo.Save(invalidTodos)

	assertCollectionValidationError(t, err, []todo.IndexedTodoValidationError{
		{
			Index: 1,
			Err: &todo.ValidationError{
				Errors: []todo.FieldError{
					{
						Field:  "id",
						Value:  0,
						Reason: "must be positive",
					},
					{
						Field:  "title",
						Value:  "   ",
						Reason: "cannot be blank",
					},
					{
						Field:  "priority",
						Value:  todo.Priority(99),
						Reason: "invalid priority",
					},
				},
			},
		},
		{
			Index: 2,
			Err: &todo.ValidationError{
				Errors: []todo.FieldError{
					{
						Field:  "due_date",
						Value:  todo.Date("2027-02-29"),
						Reason: "invalid date",
					},
				},
			},
		},
		{
			Index: 3,
			Err: &todo.ValidationError{
				Errors: []todo.FieldError{
					{
						Field:  "id",
						Value:  -1,
						Reason: "must be positive",
					},
				},
			},
		},
	})

	actualData, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}

	if !bytes.Equal(originalData, actualData) {
		t.Errorf("file content changed:\nwant: %q\ngot:  %q",
			originalData, actualData)
	}
}

func TestJSONRepository_SaveInvalidTodos_MissingFile(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "todos.json")

	jsonRepo := NewJSONRepository(path)

	invalidTodos := []todo.Todo{
		{ID: 1, Title: "Learn Go"},
		{ID: 0, Title: "   ", Priority: todo.Priority(99)},
		{ID: 3, Title: "Write tests", DueDate: todo.Date("2027-02-29")},
		{ID: -1, Title: "Read documentation"},
	}

	err := jsonRepo.Save(invalidTodos)

	assertCollectionValidationError(t, err, []todo.IndexedTodoValidationError{
		{
			Index: 1,
			Err: &todo.ValidationError{
				Errors: []todo.FieldError{
					{
						Field:  "id",
						Value:  0,
						Reason: "must be positive",
					},
					{
						Field:  "title",
						Value:  "   ",
						Reason: "cannot be blank",
					},
					{
						Field:  "priority",
						Value:  todo.Priority(99),
						Reason: "invalid priority",
					},
				},
			},
		},
		{
			Index: 2,
			Err: &todo.ValidationError{
				Errors: []todo.FieldError{
					{
						Field:  "due_date",
						Value:  todo.Date("2027-02-29"),
						Reason: "invalid date",
					},
				},
			},
		},
		{
			Index: 3,
			Err: &todo.ValidationError{
				Errors: []todo.FieldError{
					{
						Field:  "id",
						Value:  -1,
						Reason: "must be positive",
					},
				},
			},
		},
	})

	_, err = os.Stat(path)
	if !errors.Is(err, os.ErrNotExist) {
		t.Error("todos.json should not be created")
	}
}

func TestJSONRepository_LoadLegacyJSON(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "todos.json")
	data := `[
	{
        "id": 1,
        "title": "Learn Go",
        "done": false
    },
    {
        "id": 2,
        "title": "Write tests",
        "done": true
    }
]`
	if err := os.WriteFile(path, []byte(data), 0644); err != nil {
		t.Fatal(err)
	}

	jsonRepo := NewJSONRepository(path)

	todos, err := jsonRepo.Load()
	if err != nil {
		t.Fatalf("unexpected error %v", err)
	}

	if len(todos) != 2 {
		t.Errorf("expected 2, got %d", len(todos))
	}

	want := []todo.Todo{
		{
			ID:       1,
			Title:    "Learn Go",
			Done:     false,
			Priority: todo.PriorityLow,
		},
		{
			ID:       2,
			Title:    "Write tests",
			Done:     true,
			Priority: todo.PriorityLow,
		},
	}
	if !slices.Equal(want, todos) {
		t.Errorf("expected %v, got %v", want, todos)
	}
}

func TestJSONRepository_LoadMalformedJSON(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "todos.json")
	data := `[
		{
			"id": 1,
			"title": "Learn Go",
			"done": false,
		}
	]`
	if err := os.WriteFile(path, []byte(data), 0644); err != nil {
		t.Fatal(err)
	}

	jsonRepo := NewJSONRepository(path)

	todos, err := jsonRepo.Load()
	if err == nil {
		t.Fatal("expected parse error, got nil")
	}

	var syntaxError *json.SyntaxError
	if !errors.As(err, &syntaxError) {
		t.Errorf("expected *json.SyntaxError, got %T: %v", err, err)
	}
	if errors.Is(err, todo.ErrInvalidTodo) {
		t.Error("error should not be invalid todo error")
	}

	if todos != nil {
		t.Errorf("expected nil, got %v", todos)
	}
}

func TestJSONRepository_LoadMissingFile(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "todos.json")

	jsonRepo := NewJSONRepository(path)

	todos, err := jsonRepo.Load()
	if err != nil {
		t.Fatalf("unexpected error %v", err)
	}

	if len(todos) != 0 {
		t.Errorf("expected 0, got %d", len(todos))
	}
	if todos == nil {
		t.Errorf("todos should not be nil")
	}

	_, err = os.Stat(path)
	if !errors.Is(err, os.ErrNotExist) {
		t.Errorf("expected os.ErrNotExist, got %v", err)
	}
}

func TestJSONRepository_DueDateRoundTrip(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "todos.json")
	jsonRepo := NewJSONRepository(path)

	want := []todo.Todo{
		{
			ID:      1,
			Title:   "Learn Go",
			DueDate: todo.Date("2027-01-10"),
		},
	}

	err := jsonRepo.Save(want)
	if err != nil {
		t.Fatal(err)
	}

	got, err := jsonRepo.Load()
	if err != nil {
		t.Fatal(err)
	}

	if !slices.Equal(want, got) {
		t.Errorf("expected %v, got %v", want, got)
	}
}
