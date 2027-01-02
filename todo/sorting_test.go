package todo

import (
	"slices"
	"testing"
)

func TestSortTodos_Priority(t *testing.T) {
	tests := []struct {
		name        string
		sortOrder   SortOrder
		wantIDOrder []int
	}{
		{
			name:        "Priority ASC",
			sortOrder:   SortOrderAsc,
			wantIDOrder: []int{2, 4, 1, 3},
		},
		{
			name:        "Priority DESC",
			sortOrder:   SortOrderDesc,
			wantIDOrder: []int{1, 3, 4, 2},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			todos := []Todo{
				{
					ID:       1,
					Title:    "A",
					Priority: PriorityHigh,
				},
				{
					ID:       2,
					Title:    "B",
					Priority: PriorityLow,
				},
				{
					ID:       3,
					Title:    "C",
					Priority: PriorityHigh,
				},
				{
					ID:       4,
					Title:    "D",
					Priority: PriorityMedium,
				},
			}
			original := slices.Clone(todos)
			got, err := SortTodos(todos, SortFieldPriority, tt.sortOrder)
			if err != nil {
				t.Fatal(err)
			}

			if len(got) != len(tt.wantIDOrder) {
				t.Fatalf("expected %d todos, got %d",
					len(tt.wantIDOrder), len(got))
			}
			for i, todo := range got {
				if todo.ID != tt.wantIDOrder[i] {
					t.Errorf("expected %d, got %d", tt.wantIDOrder[i], todo.ID)
				}
			}

			if !slices.Equal(todos, original) {
				t.Error("initial todos should not be modified")
			}
		})
	}
}

func TestSortTodos_InvalidParameters(t *testing.T) {
	tests := []struct {
		name  string
		field SortField
		order SortOrder
	}{
		{
			name:  "invalid field",
			field: SortField("title"),
			order: SortOrderAsc,
		},
		{
			name:  "invalid order",
			field: SortFieldPriority,
			order: SortOrder("random"),
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			todos := []Todo{
				{ID: 1, Priority: PriorityLow},
			}
			original := slices.Clone(todos)

			_, err := SortTodos(
				todos,
				tt.field,
				tt.order,
			)

			if err == nil {
				t.Fatal("expected error, got nil")
			}

			if !slices.Equal(todos, original) {
				t.Error("input slice should not be modified")
			}
		})
	}
}
