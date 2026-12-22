package storage

import (
	"bytes"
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
        "priority": 2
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
	if len(collectionValidationError.Errors) != 2 {
		t.Fatalf("expected 2, got %d", len(collectionValidationError.Errors))
	}

	firstErr := collectionValidationError.Errors[0]
	secondErr := collectionValidationError.Errors[1]

	if firstErr.Index != 1 {
		t.Errorf("expected 1, got %d", firstErr.Index)
	}
	if secondErr.Index != 3 {
		t.Errorf("expected 3, got %d", secondErr.Index)
	}
	if firstErr.Err == nil {
		t.Fatalf("err should not be nil")
	}
	if secondErr.Err == nil {
		t.Fatalf("err should not be nil")
	}

	wantFirstFieldErrs := []todo.FieldError{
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
	}
	if !slices.Equal(wantFirstFieldErrs, firstErr.Err.Errors) {
		t.Errorf("expected %v, got %v", wantFirstFieldErrs, firstErr.Err.Errors)
	}

	wantSecondFieldErrs := []todo.FieldError{
		{
			Field:  "id",
			Value:  -1,
			Reason: "must be positive",
		},
	}
	if !slices.Equal(wantSecondFieldErrs, secondErr.Err.Errors) {
		t.Errorf("expected %v, got %v", wantSecondFieldErrs, secondErr.Err.Errors)
	}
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
		{ID: 3, Title: "Write tests"},
		{ID: -1, Title: "Read documentation"},
	}

	err = jsonRepo.Save(invalidTodos)
	if err == nil {
		t.Fatal("expected validation error")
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
	if len(collectionValidationError.Errors) != 2 {
		t.Fatalf("expected 2, got %d", len(collectionValidationError.Errors))
	}

	firstErr := collectionValidationError.Errors[0]
	secondErr := collectionValidationError.Errors[1]

	if firstErr.Index != 1 {
		t.Errorf("expected 1, got %d", firstErr.Index)
	}
	if secondErr.Index != 3 {
		t.Errorf("expected 3, got %d", secondErr.Index)
	}
	if firstErr.Err == nil {
		t.Fatalf("err should not be nil")
	}
	if secondErr.Err == nil {
		t.Fatalf("err should not be nil")
	}

	wantFirstFieldErrs := []todo.FieldError{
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
	}
	if !slices.Equal(wantFirstFieldErrs, firstErr.Err.Errors) {
		t.Errorf("expected %v, got %v", wantFirstFieldErrs, firstErr.Err.Errors)
	}

	wantSecondFieldErrs := []todo.FieldError{
		{
			Field:  "id",
			Value:  -1,
			Reason: "must be positive",
		},
	}
	if !slices.Equal(wantSecondFieldErrs, secondErr.Err.Errors) {
		t.Errorf("expected %v, got %v", wantSecondFieldErrs, secondErr.Err.Errors)
	}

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
		{ID: 3, Title: "Write tests"},
		{ID: -1, Title: "Read documentation"},
	}

	err := jsonRepo.Save(invalidTodos)
	if err == nil {
		t.Fatal("expected validation error")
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
	if len(collectionValidationError.Errors) != 2 {
		t.Fatalf("expected 2, got %d", len(collectionValidationError.Errors))
	}

	firstErr := collectionValidationError.Errors[0]
	secondErr := collectionValidationError.Errors[1]

	if firstErr.Index != 1 {
		t.Errorf("expected 1, got %d", firstErr.Index)
	}
	if secondErr.Index != 3 {
		t.Errorf("expected 3, got %d", secondErr.Index)
	}
	if firstErr.Err == nil {
		t.Fatalf("err should not be nil")
	}
	if secondErr.Err == nil {
		t.Fatalf("err should not be nil")
	}

	wantFirstFieldErrs := []todo.FieldError{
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
	}
	if !slices.Equal(wantFirstFieldErrs, firstErr.Err.Errors) {
		t.Errorf("expected %v, got %v", wantFirstFieldErrs, firstErr.Err.Errors)
	}

	wantSecondFieldErrs := []todo.FieldError{
		{
			Field:  "id",
			Value:  -1,
			Reason: "must be positive",
		},
	}
	if !slices.Equal(wantSecondFieldErrs, secondErr.Err.Errors) {
		t.Errorf("expected %v, got %v", wantSecondFieldErrs, secondErr.Err.Errors)
	}

	_, err = os.Stat(path)
	if !errors.Is(err, os.ErrNotExist) {
		t.Error("todos.json should not be created")
	}
}
