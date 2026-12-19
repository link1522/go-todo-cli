package todo

import (
	"errors"
	"fmt"
	"slices"
	"strings"
)

type Service struct {
	todos []Todo
	repo  TodoRepository
}

// NewService creates a Service without a repository.
// initial must contain only valid Todos.
func NewService(initial []Todo) *Service {
	return &Service{todos: slices.Clone(initial)}
}

func NewServiceWithRepository(repo TodoRepository) (*Service, error) {
	if repo == nil {
		return nil, errors.New("repository cannot be nil")
	}

	todos, err := repo.Load()
	if err != nil {
		return nil, err
	}

	err = validateTodoCollection(todos)
	if err != nil {
		return nil, fmt.Errorf("validate repository todos: %w", err)
	}

	return &Service{todos: slices.Clone(todos), repo: repo}, nil
}

func (s *Service) Add(title string) (Todo, error) {
	id := GetNextID(s.todos)
	todo, err := NewTodo(id, title)
	if err != nil {
		return Todo{}, fmt.Errorf("create todo failed: %w", err)
	}

	s.todos = append(s.todos, todo)
	return todo, nil
}

func (s *Service) List() []Todo {
	return slices.Clone(s.todos)
}

func (s *Service) Complete(id int) error {
	found := CompleteTodo(s.todos, id)
	if !found {
		return &TodoNotFoundError{ID: id}
	}
	return nil
}

func (s *Service) Delete(id int) error {
	updated, err := DeleteTodo(s.todos, id)
	if err != nil {
		return err
	}
	s.todos = updated
	return nil
}

func (s *Service) Search(keyword string) []Todo {
	return SearchTodos(s.todos, keyword)
}

func (s *Service) Save() error {
	if s.repo == nil {
		return errors.New("this service does not have repository")
	}

	err := s.repo.Save(slices.Clone(s.todos))
	if err != nil {
		return err
	}
	return nil
}

func (s *Service) AddAndSave(title string) (Todo, error) {
	if s.repo == nil {
		return Todo{}, errors.New("repository not exists")
	}

	id := GetNextID(s.todos)
	newTodo, err := NewTodo(id, title)
	if err != nil {
		return Todo{}, fmt.Errorf("create todo failed: %w", err)
	}

	candidate := slices.Clone(s.todos)
	candidate = append(candidate, newTodo)

	err = s.repo.Save(slices.Clone(candidate))
	if err != nil {
		return Todo{}, fmt.Errorf("save todos failed: %w", err)
	}

	s.todos = candidate

	return newTodo, nil
}

func (s *Service) CompleteAndSave(id int) error {
	if s.repo == nil {
		return errors.New("repository not exists")
	}

	candidate := slices.Clone(s.todos)

	found := CompleteTodo(candidate, id)
	if !found {
		return &TodoNotFoundError{ID: id}
	}

	err := s.repo.Save(slices.Clone(candidate))
	if err != nil {
		return fmt.Errorf("save todos failed: %w", err)
	}

	s.todos = candidate

	return nil
}

func (s *Service) DeleteAndSave(id int) error {
	if s.repo == nil {
		return errors.New("repository not exists")
	}

	candidate := slices.Clone(s.todos)

	updated, err := DeleteTodo(candidate, id)
	if err != nil {
		return fmt.Errorf("delete todos failed: %w", err)
	}

	err = s.repo.Save(slices.Clone(updated))
	if err != nil {
		return fmt.Errorf("save todos failed: %w", err)
	}

	s.todos = updated

	return nil
}

// IndexedTodoValidationError associates a Todo validation
// error with its zero-based slice index.
// Err must not be nil.
type IndexedTodoValidationError struct {
	Index int
	Err   *ValidationError
}

// CollectionValidationError aggregates validation errors
// from multiple Todos.
// Errors must contain only non-nil validation errors.
type CollectionValidationError struct {
	Errors []IndexedTodoValidationError
}

func (e *CollectionValidationError) Error() string {
	var msg strings.Builder
	msg.WriteString("invalid todo collection:")
	for _, err := range e.Errors {
		msg.WriteString("\n")
		fmt.Fprintf(&msg, "index %d: %v", err.Index, err.Err)
	}
	return msg.String()
}

func (e *CollectionValidationError) Unwrap() []error {
	if len(e.Errors) == 0 {
		return nil
	}

	errs := make([]error, 0, len(e.Errors))
	for _, err := range e.Errors {
		errs = append(errs, err.Err)
	}
	return errs
}

func validateTodoCollection(todos []Todo) error {
	errs := &CollectionValidationError{}
	for i, todo := range todos {
		err := todo.Validate()
		if err == nil {
			continue
		}

		var validationError *ValidationError
		if !errors.As(err, &validationError) {
			return fmt.Errorf("validate todo at index %d: unexpected validation error: %w", i, err)
		}
		if validationError == nil {
			return fmt.Errorf("validate todo at index %d: nil ValidationError", i)
		}

		errs.Errors = append(errs.Errors, IndexedTodoValidationError{
			Index: i,
			Err:   validationError,
		})
	}

	if len(errs.Errors) == 0 {
		return nil
	}
	return errs
}
