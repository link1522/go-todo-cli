package todo

import (
	"encoding/json"
	"errors"
	"fmt"
	"reflect"
	"slices"
	"testing"
	"time"
)

func TestAddTodo(t *testing.T) {
	tests := []struct {
		name    string
		todos   []Todo
		title   string
		dueDate Date
		id      int
		wantLen int
	}{
		{
			name:    "add todo to empty list",
			todos:   []Todo{},
			title:   "item 1",
			id:      1,
			wantLen: 1,
		},
		{
			name: "add todo to existing list",
			todos: []Todo{
				{
					ID:    1,
					Title: "item 1",
					Done:  false,
				},
			},
			title:   "item 2",
			id:      2,
			wantLen: 2,
		},
		{
			name:    "add todo with due date",
			todos:   []Todo{},
			title:   "Learn Go",
			dueDate: Date("2027-01-10"),
			id:      1,
			wantLen: 1,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := AddTodo(tt.todos, tt.title, tt.id, tt.dueDate)
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}

			if len(got) != tt.wantLen {
				t.Fatalf("expected %d todos, got %d", tt.wantLen, len(got))
			}

			last := got[len(got)-1]

			if last.ID != tt.id {
				t.Errorf("expected ID %d, got %d", tt.id, last.ID)
			}

			if last.Title != tt.title {
				t.Errorf("expected Title %s, got %s", tt.title, last.Title)
			}

			if last.Done {
				t.Errorf("expected Done false, got true")
			}

			if last.DueDate != tt.dueDate {
				t.Errorf("expected DueDate %s, got %s", tt.dueDate, last.DueDate)
			}

			for i, original := range tt.todos {
				actual := got[i]

				if actual != original {
					t.Errorf("todo at index %d changed: expected %+v, got %+v", i, original, actual)
				}
			}
		})
	}
}

func TestDeleteTodo(t *testing.T) {
	tests := []struct {
		name      string
		todos     []Todo
		deleteID  int
		want      []Todo
		wantFound bool
	}{
		{
			name: "delete first",
			todos: []Todo{
				{ID: 1, Title: "A", Done: false},
				{ID: 2, Title: "B", Done: false},
				{ID: 3, Title: "C", Done: false},
			},
			deleteID: 1,
			want: []Todo{
				{ID: 2, Title: "B", Done: false},
				{ID: 3, Title: "C", Done: false},
			},
			wantFound: true,
		},
		{
			name: "delete middle",
			todos: []Todo{
				{ID: 1, Title: "A", Done: false},
				{ID: 2, Title: "B", Done: false},
				{ID: 3, Title: "C", Done: false},
			},
			deleteID: 2,
			want: []Todo{
				{ID: 1, Title: "A", Done: false},
				{ID: 3, Title: "C", Done: false},
			},
			wantFound: true,
		},
		{
			name: "delete last",
			todos: []Todo{
				{ID: 1, Title: "A", Done: false},
				{ID: 2, Title: "B", Done: false},
				{ID: 3, Title: "C", Done: false},
			},
			deleteID: 3,
			want: []Todo{
				{ID: 1, Title: "A", Done: false},
				{ID: 2, Title: "B", Done: false},
			},
			wantFound: true,
		},
		{
			name: "delete not found",
			todos: []Todo{
				{ID: 1, Title: "A", Done: false},
				{ID: 2, Title: "B", Done: false},
				{ID: 3, Title: "C", Done: false},
			},
			deleteID: 99,
			want: []Todo{
				{ID: 1, Title: "A", Done: false},
				{ID: 2, Title: "B", Done: false},
				{ID: 3, Title: "C", Done: false},
			},
			wantFound: false,
		},
		{
			name:      "delete empty slice",
			todos:     []Todo{},
			deleteID:  1,
			want:      []Todo{},
			wantFound: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := DeleteTodo(tt.todos, tt.deleteID)

			if tt.wantFound {
				if err != nil {
					t.Fatalf("unexpected error: %v", err)
				}
			} else {
				var notFoundErr *TodoNotFoundError

				if !errors.As(err, &notFoundErr) {
					t.Fatalf("expected TodoNotFoundError, got %v", err)
				}

				if notFoundErr.ID != tt.deleteID {
					t.Errorf("expected ID %d, got %d", tt.deleteID, notFoundErr.ID)
				}
			}

			if !slices.Equal(got, tt.want) {
				t.Errorf("expected %+v, got %+v", tt.want, got)
			}
		})
	}
}

func TestDeleteTodo_MutatesInput(t *testing.T) {
	todos := []Todo{
		{ID: 1, Title: "A"},
		{ID: 2, Title: "B"},
		{ID: 3, Title: "C"},
	}

	before := slices.Clone(todos)

	_, err := DeleteTodo(todos, 2)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if slices.Equal(todos, before) {
		t.Error("expected input slice elements to change")
	}
}

func TestDeleteTodo_ClonePreservesOriginal(t *testing.T) {
	original := []Todo{
		{ID: 1, Title: "A"},
		{ID: 2, Title: "B"},
		{ID: 3, Title: "C"},
	}

	before := slices.Clone(original)

	updated, err := DeleteTodo(slices.Clone(original), 2)

	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	expectedUpdated := []Todo{
		{ID: 1, Title: "A"},
		{ID: 3, Title: "C"},
	}
	if !slices.Equal(updated, expectedUpdated) {
		t.Errorf("expected %+v, got %+v", expectedUpdated, updated)
	}

	if !slices.Equal(original, before) {
		t.Error("original should be the same with before")
	}
}

func TestCompleteTodo(t *testing.T) {
	tests := []struct {
		name      string
		todos     []Todo
		id        int
		wantFound bool
		want      []Todo
	}{
		{
			name: "complete existing todo",
			todos: []Todo{
				{ID: 1, Title: "A"},
				{ID: 2, Title: "B"},
			},
			id:        2,
			wantFound: true,
			want: []Todo{
				{ID: 1, Title: "A"},
				{ID: 2, Title: "B", Done: true},
			},
		},
		{
			name: "complete not exist todo",
			todos: []Todo{
				{ID: 1, Title: "A"},
				{ID: 2, Title: "B"},
			},
			id:        3,
			wantFound: false,
			want: []Todo{
				{ID: 1, Title: "A"},
				{ID: 2, Title: "B"},
			},
		},
		{
			name: "complete todo already done",
			todos: []Todo{
				{ID: 1, Title: "A"},
				{ID: 2, Title: "B", Done: true},
			},
			id:        2,
			wantFound: true,
			want: []Todo{
				{ID: 1, Title: "A"},
				{ID: 2, Title: "B", Done: true},
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// TODO 1: 呼叫 CompleteTodo
			found := CompleteTodo(tt.todos, tt.id)

			// TODO 2: 驗證 bool 回傳值
			if found != tt.wantFound {
				t.Errorf("expected %t, got %t", tt.wantFound, found)
			}

			// TODO 3: 使用 slices.Equal
			// 驗證 tt.todos 與 tt.want
			if !slices.Equal(tt.todos, tt.want) {
				t.Errorf("expected %+v, got %+v", tt.want, tt.todos)
			}
		})
	}
}

func TestGetNextID(t *testing.T) {
	tests := []struct {
		name  string
		todos []Todo
		want  int
	}{
		{
			name:  "empty todos",
			todos: []Todo{},
			want:  1,
		},
		{
			name: "consecutive IDs",
			todos: []Todo{
				{ID: 1, Title: "A"},
				{ID: 2, Title: "B"},
				{ID: 3, Title: "C"},
			},
			want: 4,
		},
		{
			name: "non-consecutive IDs",
			todos: []Todo{
				{ID: 1, Title: "A"},
				{ID: 3, Title: "B"},
				{ID: 5, Title: "C"},
			},
			want: 6,
		},
		{
			name: "random order todos",
			todos: []Todo{
				{ID: 8, Title: "A"},
				{ID: 2, Title: "B"},
				{ID: 5, Title: "C"},
			},
			want: 9,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			nextID := GetNextID(tt.todos)

			if nextID != tt.want {
				t.Errorf("expected %d, got %d", tt.want, nextID)
			}
		})
	}
}

func TestSearchTodos(t *testing.T) {
	tests := []struct {
		name    string
		todos   []Todo
		keyword string
		want    []Todo
	}{
		{
			name: "full keyword search",
			todos: []Todo{
				{ID: 1, Title: "Apple"},
				{ID: 2, Title: "Banana"},
				{ID: 3, Title: "Cake"},
			},
			keyword: "Banana",
			want:    []Todo{{ID: 2, Title: "Banana"}},
		},
		{
			name: "partial keyword search",
			todos: []Todo{
				{ID: 1, Title: "Apple"},
				{ID: 2, Title: "Banana"},
				{ID: 3, Title: "Cake"},
			},
			keyword: "Ban",
			want:    []Todo{{ID: 2, Title: "Banana"}},
		},
		{
			name: "case insensitive keyword search",
			todos: []Todo{
				{ID: 1, Title: "Apple"},
				{ID: 2, Title: "Banana"},
				{ID: 3, Title: "Cake"},
			},
			keyword: "bAnAnA",
			want:    []Todo{{ID: 2, Title: "Banana"}},
		},
		{
			name: "not found",
			todos: []Todo{
				{ID: 1, Title: "Apple"},
				{ID: 2, Title: "Banana"},
				{ID: 3, Title: "Cake"},
			},
			keyword: "Juice",
			want:    []Todo{},
		},
		{
			name: "search empty string",
			todos: []Todo{
				{ID: 1, Title: "Apple"},
				{ID: 2, Title: "Banana"},
				{ID: 3, Title: "Cake"},
			},
			keyword: "",
			want: []Todo{
				{ID: 1, Title: "Apple"},
				{ID: 2, Title: "Banana"},
				{ID: 3, Title: "Cake"},
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			found := SearchTodos(tt.todos, tt.keyword)

			if !slices.Equal(found, tt.want) {
				t.Errorf("expected %+v, got %+v", tt.want, found)
			}
		})
	}
}

func TestSearchTodos_DoesNotMutateInput(t *testing.T) {
	original := []Todo{
		{ID: 1, Title: "Learn Go"},
		{ID: 2, Title: "Learn Python"},
		{ID: 3, Title: "Read Book"},
	}

	before := slices.Clone(original)

	// TODO 1:
	// 搜尋 "Learn"
	// 將結果存入 found
	found := SearchTodos(original, "Learn")

	// TODO 2:
	// 驗證搜尋結果包含 ID 1、ID 2
	// 並確認結果順序正確
	want := []Todo{
		{ID: 1, Title: "Learn Go"},
		{ID: 2, Title: "Learn Python"},
	}
	if !slices.Equal(found, want) {
		t.Errorf("expected %+v, got %+v", want, found)
	}

	// TODO 3:
	// 使用 slices.Equal
	// 驗證 original 與 before 相同
	if !slices.Equal(original, before) {
		t.Error("original should be the same with before")
	}
}

func TestTodoNotFoundError_Error(t *testing.T) {
	err := &TodoNotFoundError{ID: 999}

	got := err.Error()
	want := "todo with ID 999 not found"

	if got != want {
		t.Errorf("expect message: %s, got: %s", want, got)
	}
}

func TestTodoNotFoundError(t *testing.T) {
	deleteID := 99
	_, err := DeleteTodo([]Todo{}, deleteID)

	if !errors.Is(err, ErrTodoNotFound) {
		t.Error("error must be ErrTodoNotFound")
	}

	var notFoundErr *TodoNotFoundError
	if !errors.As(err, &notFoundErr) {
		t.Fatal("error must be TodoNotFoundError")
	}

	if notFoundErr.ID != deleteID {
		t.Errorf("delete id must be %d", deleteID)
	}
}

func TestTodoNotFoundErrorWrapped(t *testing.T) {
	deleteID := 99
	_, err := DeleteTodo([]Todo{}, deleteID)
	wrappedErr := fmt.Errorf("delete operation failed: %w", err)

	if !errors.Is(wrappedErr, ErrTodoNotFound) {
		t.Error("error must be ErrTodoNotFound")
	}

	var notFoundErr *TodoNotFoundError
	if !errors.As(wrappedErr, &notFoundErr) {
		t.Fatal("error must be TodoNotFoundError")
	}

	if notFoundErr.ID != deleteID {
		t.Errorf("delete id must be %d", deleteID)
	}
}

func TestTodo_MarkDone(t *testing.T) {
	todo := Todo{
		ID:    1,
		Title: "test",
		Done:  false,
	}

	todo.MarkDone()

	if !todo.Done {
		t.Error("todo must be marked done")
	}
}

func TestNewTodo(t *testing.T) {
	id := 1
	title := "test"
	dueDate := Date("2026-02-05")
	todo, err := NewTodo(id, title, dueDate)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if todo.ID != id {
		t.Errorf("expected ID: %d, got %d", id, todo.ID)
	}

	if todo.Title != title {
		t.Errorf("expected title: %s, got %s", title, todo.Title)
	}

	if todo.Done {
		t.Error("todo.Done must be false")
	}

	if todo.DueDate != dueDate {
		t.Errorf("expected %v, got %v", dueDate, todo.DueDate)
	}
}

func TestTodo_Matches(t *testing.T) {
	todo := Todo{
		ID:    1,
		Title: "Learn Go",
	}

	if !todo.Matches("Learn Go") {
		t.Error("'Learn Go' must be matched")
	}

	if !todo.Matches("Learn") {
		t.Error("'Learn' must be matched")
	}

	if !todo.Matches("LEARN") {
		t.Error("'LEARN' must be matched")
	}

	if todo.Matches("Python") {
		t.Error("'Python' must not be matched")
	}

	if !todo.Matches("") {
		t.Error("''(empty string) must be matched")
	}
}

func TestPriority_IsValid(t *testing.T) {
	tests := []struct {
		name        string
		priorityNum int
		wantValid   bool
	}{
		{
			name:        "Low",
			priorityNum: 0,
			wantValid:   true,
		},
		{
			name:        "Medium",
			priorityNum: 1,
			wantValid:   true,
		},
		{
			name:        "High",
			priorityNum: 2,
			wantValid:   true,
		},
		{
			name:        "-1",
			priorityNum: -1,
		},
		{
			name:        "3",
			priorityNum: 3,
		},
		{
			name:        "999",
			priorityNum: 999,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			priority := Priority(tt.priorityNum)

			if got := priority.IsValid(); got != tt.wantValid {
				t.Errorf("IsValid() = %t, want %t", got, tt.wantValid)
			}
		})
	}
}

func TestNewTodo_DefaultPriority(t *testing.T) {
	todo, err := NewTodo(1, "test", Date(""))
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if todo.Priority != PriorityLow {
		t.Errorf("default priority should be %d", PriorityLow)
	}
}

func TestTodo_ZeroValuePriority(t *testing.T) {
	var todo Todo

	if todo.Priority != PriorityLow {
		t.Errorf("expected PriorityLow, got %d", todo.Priority)
	}
}

func TestValidationError_Error(t *testing.T) {
	tests := []struct {
		name            string
		validationError *ValidationError
		wantedMsg       string
	}{
		{
			name:            "NilErrors",
			validationError: &ValidationError{},
			wantedMsg:       "invalid todo",
		},
		{
			name:            "EmptyErrors",
			validationError: &ValidationError{Errors: []FieldError{}},
			wantedMsg:       "invalid todo",
		},
		{
			name: "SingleFieldError",
			validationError: &ValidationError{
				Errors: []FieldError{
					{
						Field:  "priority",
						Value:  Priority(-1),
						Reason: "invalid priority",
					},
				},
			},
			wantedMsg: "invalid todo: priority: invalid priority",
		},
		{
			name: "MultipleFieldErrors",
			validationError: &ValidationError{
				Errors: []FieldError{
					{
						Field:  "id",
						Value:  -1,
						Reason: "must be positive",
					},
					{
						Field:  "title",
						Value:  "",
						Reason: "cannot be blank",
					},
					{
						Field:  "priority",
						Value:  Priority(-1),
						Reason: "invalid priority",
					},
				},
			},
			wantedMsg: "invalid todo: id: must be positive; title: cannot be blank; priority: invalid priority",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			errMsg := tt.validationError.Error()
			if tt.wantedMsg != errMsg {
				t.Errorf("expected msg: %q, got %q", tt.wantedMsg, errMsg)
			}
		})
	}
}

func TestValidationError_Is(t *testing.T) {
	tests := []struct {
		name     string
		err      error
		target   error
		expected bool
	}{
		{
			name:     "*ValidationError is ErrInvalidTodo",
			err:      &ValidationError{},
			target:   ErrInvalidTodo,
			expected: true,
		},
		{
			name:     "*ValidationError is not ErrTodoNotFound",
			err:      &ValidationError{},
			target:   ErrTodoNotFound,
			expected: false,
		},
		{
			name:     "Wrapped ValidationError is ErrInvalidTodo",
			err:      fmt.Errorf("service failed: %w", &ValidationError{}),
			target:   ErrInvalidTodo,
			expected: true,
		},
		{
			name:     "Wrapped ValidationError is not ErrTodoNotFound",
			err:      fmt.Errorf("service failed: %w", &ValidationError{}),
			target:   ErrTodoNotFound,
			expected: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := errors.Is(tt.err, tt.target); got != tt.expected {
				t.Errorf("errors.Is(%v, %v) = %t, want %t",
					tt.err, tt.target, got, tt.expected)
			}
		})
	}
}

func TestValidationError_As(t *testing.T) {
	tests := []struct {
		name      string
		wantedErr *ValidationError
		gotErr    error
	}{
		{
			name: "DirectError",
			wantedErr: &ValidationError{
				Errors: []FieldError{
					{
						Field:  "id",
						Value:  -1,
						Reason: "must be positive",
					},
					{
						Field:  "title",
						Value:  "",
						Reason: "cannot be blank",
					},
					{
						Field:  "priority",
						Value:  Priority(-1),
						Reason: "invalid priority",
					},
				},
			},
			gotErr: &ValidationError{
				Errors: []FieldError{
					{
						Field:  "id",
						Value:  -1,
						Reason: "must be positive",
					},
					{
						Field:  "title",
						Value:  "",
						Reason: "cannot be blank",
					},
					{
						Field:  "priority",
						Value:  Priority(-1),
						Reason: "invalid priority",
					},
				},
			},
		},
		{
			name: "WrappedError",
			wantedErr: &ValidationError{
				Errors: []FieldError{
					{
						Field:  "id",
						Value:  -1,
						Reason: "must be positive",
					},
					{
						Field:  "title",
						Value:  "",
						Reason: "cannot be blank",
					},
					{
						Field:  "priority",
						Value:  Priority(-1),
						Reason: "invalid priority",
					},
				},
			},
			gotErr: fmt.Errorf("service error: %w", &ValidationError{
				Errors: []FieldError{
					{
						Field:  "id",
						Value:  -1,
						Reason: "must be positive",
					},
					{
						Field:  "title",
						Value:  "",
						Reason: "cannot be blank",
					},
					{
						Field:  "priority",
						Value:  Priority(-1),
						Reason: "invalid priority",
					},
				},
			}),
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var validationErr *ValidationError
			if !errors.As(tt.gotErr, &validationErr) {
				t.Fatal("cannot convert error to ValidationError")
			}

			if !reflect.DeepEqual(validationErr.Errors, tt.wantedErr.Errors) {
				t.Error("expected the original ValidationError")
			}
		})
	}

}

func TestTodo_Validate(t *testing.T) {
	tests := []struct {
		name       string
		todo       Todo
		wantErrors []FieldError
	}{
		{
			name: "ValidLow",
			todo: Todo{
				ID:       1,
				Title:    "Go",
				Priority: PriorityLow,
			},
			wantErrors: []FieldError{},
		},
		{
			name: "ValidMedium",
			todo: Todo{
				ID:       1,
				Title:    "Go",
				Priority: PriorityMedium,
				Done:     true,
			},
			wantErrors: []FieldError{},
		},
		{
			name: "ValidHigh",
			todo: Todo{
				ID:       1,
				Title:    "Go",
				Priority: PriorityHigh,
			},
			wantErrors: []FieldError{},
		},
		{
			name: "ValidPaddedTitle",
			todo: Todo{
				ID:       1,
				Title:    " Go ",
				Priority: PriorityLow,
				Done:     true,
			},
			wantErrors: []FieldError{},
		},
		{
			name: "ZeroID",
			todo: Todo{
				ID:       0,
				Title:    "Go",
				Priority: PriorityLow,
			},
			wantErrors: []FieldError{
				{
					Field:  "id",
					Value:  0,
					Reason: "must be positive",
				},
			},
		},
		{
			name: "NegativeID",
			todo: Todo{
				ID:       -1,
				Title:    "Go",
				Priority: PriorityLow,
				Done:     true,
			},
			wantErrors: []FieldError{
				{
					Field:  "id",
					Value:  -1,
					Reason: "must be positive",
				},
			},
		},
		{
			name: "EmptyTitle",
			todo: Todo{
				ID:       1,
				Title:    "",
				Priority: PriorityLow,
			},
			wantErrors: []FieldError{
				{
					Field:  "title",
					Value:  "",
					Reason: "cannot be blank",
				},
			},
		},
		{
			name: "BlankTitle",
			todo: Todo{
				ID:       1,
				Title:    "     ",
				Priority: PriorityLow,
				Done:     true,
			},
			wantErrors: []FieldError{
				{
					Field:  "title",
					Value:  "     ",
					Reason: "cannot be blank",
				},
			},
		},
		{
			name: "WhitespaceTitle",
			todo: Todo{
				ID:       1,
				Title:    "\t\n",
				Priority: PriorityLow,
			},
			wantErrors: []FieldError{
				{
					Field:  "title",
					Value:  "\t\n",
					Reason: "cannot be blank",
				},
			},
		},
		{
			name: "BelowMinPriority",
			todo: Todo{
				ID:       1,
				Title:    "Go",
				Priority: -1,
				Done:     true,
			},
			wantErrors: []FieldError{
				{
					Field:  "priority",
					Value:  Priority(-1),
					Reason: "invalid priority",
				},
			},
		},
		{
			name: "AboveMaxPriority",
			todo: Todo{
				ID:       1,
				Title:    "Go",
				Priority: 3,
			},
			wantErrors: []FieldError{
				{
					Field:  "priority",
					Value:  Priority(3),
					Reason: "invalid priority",
				},
			},
		},
		{
			name: "MultipleErrors",
			todo: Todo{
				ID:       -1,
				Title:    "   ",
				Priority: 999,
			},
			wantErrors: []FieldError{
				{
					Field:  "id",
					Value:  -1,
					Reason: "must be positive",
				},
				{
					Field:  "title",
					Value:  "   ",
					Reason: "cannot be blank",
				},
				{
					Field:  "priority",
					Value:  Priority(999),
					Reason: "invalid priority",
				},
			},
		},
		{
			name: "EmptyDueDate",
			todo: Todo{
				ID:       1,
				Title:    "test",
				Priority: PriorityLow,
			},
			wantErrors: []FieldError{},
		},
		{
			name: "ValidDueDate",
			todo: Todo{
				ID:       1,
				Title:    "test",
				Priority: PriorityLow,
				DueDate:  "2027-01-01",
			},
			wantErrors: []FieldError{},
		},
		{
			name: "InvalidDueDate",
			todo: Todo{
				ID:       1,
				Title:    "test",
				Priority: PriorityLow,
				DueDate:  "2027-02-29",
			},
			wantErrors: []FieldError{
				{
					Field:  "due_date",
					Value:  Date("2027-02-29"),
					Reason: "invalid date",
				},
			},
		},
		{
			name: "PastDueDateAllowed",
			todo: Todo{
				ID:       1,
				Title:    "test",
				Priority: PriorityLow,
				DueDate:  "2000-02-20",
			},
			wantErrors: []FieldError{},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			before := tt.todo

			err := tt.todo.Validate()

			if before != tt.todo {
				t.Fatalf("todo before validate is %v, got %v", before, tt.todo)
			}

			if len(tt.wantErrors) == 0 {
				if err != nil {
					t.Fatalf("unexpected error: %v", err)
				}
			} else {
				if err == nil {
					t.Fatal("expected field errors")
				}

				if !errors.Is(err, ErrInvalidTodo) {
					t.Errorf("expected error: %v, got %v", ErrInvalidTodo, err)
				}

				var validationError *ValidationError
				if !errors.As(err, &validationError) {
					t.Fatalf("expected error: %v, got %v", validationError, err)
				}
				if validationError == nil {
					t.Fatalf("expected validationError is not nil")
				}

				if !reflect.DeepEqual(validationError.Errors, tt.wantErrors) {
					t.Errorf("expected %+v, got %+v", tt.wantErrors, validationError.Errors)
				}
			}
		})
	}
}

func TestNewTodo_Validation(t *testing.T) {
	tests := []struct {
		name       string
		id         int
		title      string
		dueDate    Date
		want       Todo
		wantErrors []FieldError
	}{
		{
			name:  "ValidTodo",
			id:    1,
			title: "Go",
			want: Todo{
				ID:       1,
				Title:    "Go",
				Done:     false,
				Priority: PriorityLow,
			},
		},
		{
			name:  "ValidPaddedTitle",
			id:    1,
			title: " Go ",
			want: Todo{
				ID:       1,
				Title:    " Go ",
				Done:     false,
				Priority: PriorityLow,
			},
		},
		{
			name:    "WithDueDate",
			id:      1,
			title:   "test",
			dueDate: Date("2026-05-05"),
			want: Todo{
				ID:       1,
				Title:    "test",
				Done:     false,
				Priority: PriorityLow,
				DueDate:  Date("2026-05-05"),
			},
		},
		{
			name:  "ZeroID",
			id:    0,
			title: "Go",
			want:  Todo{},
			wantErrors: []FieldError{
				{
					Field:  "id",
					Value:  0,
					Reason: "must be positive",
				},
			},
		},
		{
			name:  "NegativeID",
			id:    -1,
			title: "Go",
			want:  Todo{},
			wantErrors: []FieldError{
				{
					Field:  "id",
					Value:  -1,
					Reason: "must be positive",
				},
			},
		},
		{
			name:  "EmptyTitle",
			id:    1,
			title: "",
			want:  Todo{},
			wantErrors: []FieldError{
				{
					Field:  "title",
					Value:  "",
					Reason: "cannot be blank",
				},
			},
		},
		{
			name:  "BlankTitle",
			id:    1,
			title: "  ",
			want:  Todo{},
			wantErrors: []FieldError{
				{
					Field:  "title",
					Value:  "  ",
					Reason: "cannot be blank",
				},
			},
		},
		{
			name:  "MultipleErrors",
			id:    -1,
			title: "",
			want:  Todo{},
			wantErrors: []FieldError{
				{
					Field:  "id",
					Value:  -1,
					Reason: "must be positive",
				},
				{
					Field:  "title",
					Value:  "",
					Reason: "cannot be blank",
				},
			},
		},
		{
			name:    "InvalidDate",
			id:      1,
			title:   "test",
			dueDate: "2027-02-29",
			want:    Todo{},
			wantErrors: []FieldError{
				{
					Field:  "due_date",
					Value:  Date("2027-02-29"),
					Reason: "invalid date",
				},
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			todo, err := NewTodo(tt.id, tt.title, tt.dueDate)

			if len(tt.wantErrors) == 0 {
				if err != nil {
					t.Fatalf("unexpected error: %v", err)
				}

				if todo.CreatedAt.IsZero() {
					t.Errorf("unexpected createdAt %v", time.Time{})
				}
				got := todo
				got.CreatedAt = time.Time{}

				if got != tt.want {
					t.Errorf("expected %v, got %v", tt.want, got)
				}
			} else {
				if err == nil {
					t.Fatalf("expected error: %v", tt.wantErrors)
				}

				if todo != tt.want {
					t.Errorf("expected %v, got %v", tt.want, todo)
				}

				if !errors.Is(err, ErrInvalidTodo) {
					t.Errorf("expected %v, got %v", ErrInvalidTodo, err)
				}
				var validationError *ValidationError
				if !errors.As(err, &validationError) {
					t.Fatalf("expected %v, got %v", validationError, err)
				}
				if !reflect.DeepEqual(validationError.Errors, tt.wantErrors) {
					t.Errorf("expected %v, got %v", tt.wantErrors, validationError)
				}
			}
		})
	}
}

func TestAddTodo_Validation(t *testing.T) {
	tests := []struct {
		name       string
		id         int
		title      string
		dueDate    Date
		wantErrors []FieldError
	}{
		{
			name:  "InvalidID",
			id:    -1,
			title: "Go",
			wantErrors: []FieldError{
				{
					Field:  "id",
					Value:  -1,
					Reason: "must be positive",
				},
			},
		},
		{
			name:  "EmptyTitle",
			id:    3,
			title: "",
			wantErrors: []FieldError{
				{
					Field:  "title",
					Value:  "",
					Reason: "cannot be blank",
				},
			},
		},
		{
			name:  "BlankTitle",
			id:    3,
			title: "  ",
			wantErrors: []FieldError{
				{
					Field:  "title",
					Value:  "  ",
					Reason: "cannot be blank",
				},
			},
		},
		{
			name:  "MultipleErrors",
			id:    -1,
			title: "",
			wantErrors: []FieldError{
				{
					Field:  "id",
					Value:  -1,
					Reason: "must be positive",
				},
				{
					Field:  "title",
					Value:  "",
					Reason: "cannot be blank",
				},
			},
		},
		{
			name:    "InvalidDate",
			id:      1,
			title:   "test",
			dueDate: "2027-02-29",
			wantErrors: []FieldError{
				{
					Field:  "due_date",
					Value:  Date("2027-02-29"),
					Reason: "invalid date",
				},
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			todos := []Todo{
				{
					ID:    1,
					Title: "test",
				},
				{
					ID:    2,
					Title: "test 2",
				},
			}
			before := slices.Clone(todos)

			after, err := AddTodo(todos, tt.title, tt.id, tt.dueDate)
			if err == nil {
				t.Fatalf("expected error: %v", tt.wantErrors)
			}
			if !errors.Is(err, ErrInvalidTodo) {
				t.Errorf("expected %v, got %v", ErrInvalidTodo, err)
			}

			var validationError *ValidationError
			if !errors.As(err, &validationError) {
				t.Fatalf("expected %v, got %v", validationError, err)
			}
			if !reflect.DeepEqual(tt.wantErrors, validationError.Errors) {
				t.Errorf("expected %v, got %v", tt.wantErrors, validationError.Errors)
			}

			if !slices.Equal(before, after) {
				t.Errorf("expected %v, got %v", before, after)
			}

			if !slices.Equal(before, todos) {
				t.Errorf("expected %v, got %v", before, todos)
			}
		})
	}
}

func TestNewTodo_CreatedAt(t *testing.T) {
	before := time.Now()
	todo, err := NewTodo(1, "test", Date(""))
	if err != nil {
		t.Fatal(err)
	}
	after := time.Now()

	if todo.CreatedAt.Before(before) {
		t.Errorf("should after %v, got %v", before, todo.CreatedAt)
	}

	if todo.CreatedAt.After(after) {
		t.Errorf("should before %v, got %v", after, todo.CreatedAt)
	}
}

func TestDate_Validation(t *testing.T) {
	tests := []struct {
		name      string
		value     string
		wantValid bool
	}{
		{
			name:      "valid date",
			value:     "2027-01-01",
			wantValid: true,
		},
		{
			name:  "empty",
			value: "",
		},
		{
			name:  "wrong month",
			value: "2027-13-01",
		},
		{
			name:  "wrong day",
			value: "2027-12-33",
		},
		{
			name:      "閏年合法日期",
			value:     "2028-02-29",
			wantValid: true,
		},
		{
			name:  "非閏年，不存在",
			value: "2027-02-29",
		},
		{
			name:  "日期格式錯誤",
			value: "2027/01/01",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			date := Date(tt.value)
			if tt.wantValid != date.IsValid() {
				t.Errorf("expected %t, got %t", tt.wantValid, date.IsValid())
			}
		})
	}
}

func TestTodo_MarshalJSON(t *testing.T) {
	tests := []struct {
		name        string
		todo        Todo
		hasDueDate  bool
		wantDueDate string
	}{
		{
			name: "with due date",
			todo: Todo{
				ID:      1,
				Title:   "test",
				DueDate: Date("2027-01-10"),
			},
			hasDueDate:  true,
			wantDueDate: "2027-01-10",
		},
		{
			name: "with empty due date",
			todo: Todo{
				ID:      1,
				Title:   "test",
				DueDate: "",
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			data, err := json.Marshal(tt.todo)
			if err != nil {
				t.Fatal(err)
			}

			var field map[string]json.RawMessage
			err = json.Unmarshal(data, &field)
			if err != nil {
				t.Fatal(err)
			}

			if _, exists := field["due_date"]; exists != tt.hasDueDate {
				t.Errorf("expected %v, got %v", tt.hasDueDate, exists)
			}

			if tt.hasDueDate {
				var gotDueDate string

				err := json.Unmarshal(field["due_date"], &gotDueDate)
				if err != nil {
					t.Fatal(err)
				}

				if gotDueDate != tt.wantDueDate {
					t.Errorf("expected %s, got %s", tt.wantDueDate, gotDueDate)
				}
			}
		})
	}
}

func TestTodo_UnmarshalJSON(t *testing.T) {
	tests := []struct {
		name        string
		input       string
		wantDueDate Date
	}{
		{
			name:        "WithDueDate",
			input:       `{"id":1,"title":"test","due_date":"2027-01-10"}`,
			wantDueDate: Date("2027-01-10"),
		},
		{
			name:        "LegacyWithoutDueDate",
			input:       `{"id":1,"title":"test"}`,
			wantDueDate: Date(""),
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var got Todo
			err := json.Unmarshal([]byte(tt.input), &got)
			if err != nil {
				t.Fatal(err)
			}

			if got.DueDate != tt.wantDueDate {
				t.Errorf("expected %v, got %v", tt.wantDueDate, got.DueDate)
			}
		})
	}

}
