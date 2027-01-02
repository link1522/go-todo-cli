package todo

import (
	"cmp"
	"errors"
	"slices"
)

type SortField string
type SortOrder string

const (
	SortFieldPriority SortField = "priority"
)

const (
	SortOrderAsc  SortOrder = "asc"
	SortOrderDesc SortOrder = "desc"
)

func SortTodos(todos []Todo, field SortField, order SortOrder) ([]Todo, error) {
	if field != SortFieldPriority {
		return todos, errors.New("only support priority field")
	}

	if (order != SortOrderDesc) && (order != SortOrderAsc) {
		return todos, errors.New("sort order should be 'desc' or 'asc'")
	}

	sorted := slices.Clone(todos)

	slices.SortStableFunc(sorted, func(a, b Todo) int {
		if order == SortOrderAsc {
			return cmp.Compare(a.Priority, b.Priority)
		}

		return cmp.Compare(b.Priority, a.Priority)
	})

	return sorted, nil
}
