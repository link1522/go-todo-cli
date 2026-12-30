package todo

import (
	"errors"
	"fmt"
	"strings"
	"time"
)

type Todo struct {
	ID        int       `json:"id"`
	Title     string    `json:"title"`
	Done      bool      `json:"done"`
	Priority  Priority  `json:"priority"`
	CreatedAt time.Time `json:"created_at"`
	DueDate   Date      `json:"due_date,omitempty"`
}

func (todo *Todo) MarkDone() {
	todo.Done = true
}

func (todo *Todo) Matches(keyword string) bool {
	keyword = strings.ToLower(keyword)
	title := strings.ToLower(todo.Title)
	return strings.Contains(title, keyword)
}

func (todo *Todo) Validate() error {
	fieldErrors := []FieldError{}

	if todo.ID <= 0 {
		fieldErrors = append(fieldErrors, FieldError{
			Field:  "id",
			Value:  todo.ID,
			Reason: "must be positive",
		})
	}

	if strings.TrimSpace(todo.Title) == "" {
		fieldErrors = append(fieldErrors, FieldError{
			Field:  "title",
			Value:  todo.Title,
			Reason: "cannot be blank",
		})
	}

	if !todo.Priority.IsValid() {
		fieldErrors = append(fieldErrors, FieldError{
			Field:  "priority",
			Value:  todo.Priority,
			Reason: "invalid priority",
		})
	}

	if todo.DueDate != "" && !todo.DueDate.IsValid() {
		fieldErrors = append(fieldErrors, FieldError{
			Field:  "due_date",
			Value:  todo.DueDate,
			Reason: "invalid date",
		})
	}

	if len(fieldErrors) == 0 {
		return nil
	}

	return &ValidationError{
		Errors: fieldErrors,
	}
}

func NewTodo(id int, title string, dueDate Date) (Todo, error) {
	todo := Todo{
		ID:        id,
		Title:     title,
		Done:      false,
		Priority:  PriorityLow,
		CreatedAt: time.Now(),
		DueDate:   dueDate,
	}

	if err := todo.Validate(); err != nil {
		return Todo{}, err
	}

	return todo, nil
}

func AddTodo(todos []Todo, title string, id int, dueDate Date) ([]Todo, error) {
	todo, err := NewTodo(id, title, dueDate)
	if err != nil {
		return todos, err
	}

	return append(todos, todo), nil
}

func CompleteTodo(todos []Todo, id int) bool {
	for i, item := range todos {
		if id == item.ID {
			todos[i].MarkDone()
			return true
		}
	}
	return false
}

func DeleteTodo(todos []Todo, id int) ([]Todo, error) {
	for i, item := range todos {
		if id == item.ID {
			return append(todos[:i], todos[i+1:]...), nil
		}
	}
	return todos, &TodoNotFoundError{ID: id}
}

func GetNextID(todos []Todo) int {
	maxID := 0
	for _, item := range todos {
		if item.ID > maxID {
			maxID = item.ID
		}
	}
	return maxID + 1
}

func SearchTodos(todos []Todo, keyword string) []Todo {
	foundTodos := []Todo{}

	for _, item := range todos {
		if item.Matches(keyword) {
			foundTodos = append(foundTodos, item)
		}
	}

	return foundTodos
}

var ErrTodoNotFound = errors.New("todo not found")

type TodoNotFoundError struct {
	ID int
}

func (e *TodoNotFoundError) Error() string {
	return fmt.Sprintf("todo with ID %d not found", e.ID)
}

func (e *TodoNotFoundError) Unwrap() error {
	return ErrTodoNotFound
}

var ErrInvalidTodo = errors.New("invalid todo")

type FieldError struct {
	Field  string
	Value  any
	Reason string
}

type ValidationError struct {
	Errors []FieldError
}

func (e *ValidationError) Error() string {
	fieldErrors := make([]string, 0, len(e.Errors))
	for _, err := range e.Errors {
		msg := fmt.Sprintf("%s: %s", err.Field, err.Reason)
		fieldErrors = append(fieldErrors, msg)
	}

	resultMsg := ErrInvalidTodo.Error()
	if len(fieldErrors) > 0 {
		resultMsg += ": "
	}

	return resultMsg + strings.Join(fieldErrors, "; ")
}

func (e *ValidationError) Unwrap() error {
	return ErrInvalidTodo
}

type Priority int

const (
	PriorityLow Priority = iota
	PriorityMedium
	PriorityHigh
)

func (p Priority) IsValid() bool {
	return p >= PriorityLow && p <= PriorityHigh
}

type Date string

func (d Date) IsValid() bool {
	_, err := time.Parse("2006-01-02", string(d))
	return err == nil
}
