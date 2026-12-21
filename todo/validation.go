package todo

import (
	"errors"
	"fmt"
	"strings"
)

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

// ValidateTodoCollection validates all Todos in the collection.
// It returns nil if all Todos are valid.
// Invalid Todos are reported in a CollectionValidationError
// with their original zero-based slice indices.
func ValidateTodoCollection(todos []Todo) error {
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
