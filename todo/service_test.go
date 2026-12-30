package todo

import (
	"errors"
	"reflect"
	"slices"
	"testing"
	"time"
)

func TestTodoService_NextID(t *testing.T) {
	initial := []Todo{
		{ID: 7, Title: "aaaa"},
	}
	service := NewService(initial)

	wantedNextId := 8
	wantedNextTitle := "bbbb"
	next, err := service.Add(wantedNextTitle, Date(""))
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if next.ID != wantedNextId {
		t.Errorf("expected id %d, got %d", wantedNextId, next.ID)
	}

	list := service.List()
	if len(list) != 2 {
		t.Fatalf("expected length of list is 2, but got %d", len(list))
	}

	last := len(list) - 1
	if list[last].ID != wantedNextId {
		t.Errorf("expected id %d, got %d", wantedNextId, list[last].ID)
	}
	if list[last].Title != wantedNextTitle {
		t.Errorf("expected title %s, got %s", wantedNextTitle, list[last].Title)
	}
}

func TestTodoService_NotModifyInitialTodos(t *testing.T) {
	initial := []Todo{
		{ID: 7, Title: "aaaa"},
	}
	service := NewService(initial)

	initial[0].ID = 999

	list := service.List()
	if list[0].ID != 7 {
		t.Error("initial slice cannot be modify")
	}
}

func TestTodoService_ListNotModifyTodos(t *testing.T) {
	initial := []Todo{
		{ID: 7, Title: "aaaa"},
	}
	service := NewService(initial)

	list := service.List()
	list[0].ID = 999

	list2 := service.List()

	if list2[0].ID != 7 {
		t.Error("list should not modify todos in service")
	}
}

func TestTodoService_Complete(t *testing.T) {
	service := NewService([]Todo{{ID: 1, Title: "aaaa"}})
	err := service.Complete(1)

	if err != nil {
		t.Fatalf("got error %v", err)
	}

	list := service.List()

	if !list[0].Done {
		t.Error("todo should be done")
	}
}

func TestTodoService_CompleteNotFound(t *testing.T) {
	service := NewService([]Todo{{ID: 1, Title: "aaaa"}})
	completeId := 99
	err := service.Complete(completeId)

	if !errors.Is(err, ErrTodoNotFound) {
		t.Errorf("expected %v, got %v", ErrTodoNotFound, err)
	}

	var notFoundErr *TodoNotFoundError
	if !errors.As(err, &notFoundErr) {
		t.Fatalf("expected %v, got %v", notFoundErr, err)
	}

	if notFoundErr.ID != completeId {
		t.Errorf("expected %d, got %d", completeId, notFoundErr.ID)
	}
}

func TestTodoService_CompleteAlreadyDone(t *testing.T) {
	service := NewService([]Todo{{ID: 1, Title: "aaaa", Done: true}})
	err := service.Complete(1)

	if err != nil {
		t.Fatalf("got error %v", err)
	}

	list := service.List()

	if !list[0].Done {
		t.Error("todo should be done")
	}
}

func TestTodoService_Delete(t *testing.T) {
	service := NewService([]Todo{
		{ID: 1, Title: "aaaa"},
		{ID: 2, Title: "bbbb"},
		{ID: 3, Title: "cccc"},
	})
	err := service.Delete(2)

	if err != nil {
		t.Fatalf("got error %v", err)
	}

	got := service.List()
	wanted := []Todo{
		{ID: 1, Title: "aaaa"},
		{ID: 3, Title: "cccc"},
	}

	if !slices.Equal(got, wanted) {
		t.Errorf("expected %v, got %v", wanted, got)
	}
}

func TestTodoService_DeleteNotFound(t *testing.T) {
	service := NewService([]Todo{{ID: 1, Title: "aaaa"}})
	deleteId := 99
	err := service.Delete(deleteId)

	if !errors.Is(err, ErrTodoNotFound) {
		t.Errorf("expected error %v, got %v", ErrTodoNotFound, err)
	}

	var notFoundErr *TodoNotFoundError
	if !errors.As(err, &notFoundErr) {
		t.Fatalf("expected error %v, got %v", notFoundErr, err)
	}

	if notFoundErr.ID != deleteId {
		t.Errorf("expected %d, got %d", deleteId, notFoundErr.ID)
	}

	wanted := []Todo{{ID: 1, Title: "aaaa"}}
	got := service.List()
	if !slices.Equal(wanted, got) {
		t.Errorf("expected %v, got %v", wanted, got)
	}
}

func TestTodoService_Search(t *testing.T) {
	service := NewService([]Todo{
		{ID: 1, Title: "Learn Go"},
		{ID: 2, Title: "Learn JS"},
		{ID: 3, Title: "Learn Rust"},
	})

	got1 := service.Search("Learn Go")
	wanted1 := []Todo{{ID: 1, Title: "Learn Go"}}
	if !slices.Equal(wanted1, got1) {
		t.Errorf("expected %v, got %v", wanted1, got1)
	}

	got2 := service.Search("Learn")
	wanted2 := []Todo{
		{ID: 1, Title: "Learn Go"},
		{ID: 2, Title: "Learn JS"},
		{ID: 3, Title: "Learn Rust"},
	}
	if !slices.Equal(wanted2, got2) {
		t.Errorf("expected %v, got %v", wanted2, got2)
	}

	got3 := service.Search("LEARN")
	wanted3 := []Todo{
		{ID: 1, Title: "Learn Go"},
		{ID: 2, Title: "Learn JS"},
		{ID: 3, Title: "Learn Rust"},
	}
	if !slices.Equal(wanted3, got3) {
		t.Errorf("expected %v, got %v", wanted3, got3)
	}

	got4 := service.Search("Python")
	wanted4 := []Todo{}
	if !slices.Equal(wanted4, got4) {
		t.Errorf("expected %v, got %v", wanted4, got4)
	}

	list := service.List()
	originalList := []Todo{
		{ID: 1, Title: "Learn Go"},
		{ID: 2, Title: "Learn JS"},
		{ID: 3, Title: "Learn Rust"},
	}
	if !slices.Equal(list, originalList) {
		t.Errorf("expected %v, got %v", originalList, list)
	}
}

func TestTodoService_SearchOwnership(t *testing.T) {
	service := NewService([]Todo{{ID: 1, Title: "Learn Go"}})

	matched := service.Search("Learn")
	matched[0].Title = "Learn TS"

	got := service.List()
	wanted := []Todo{{ID: 1, Title: "Learn Go"}}

	if !slices.Equal(got, wanted) {
		t.Errorf("expected %v, got %v", wanted, got)
	}
}

type fakeRepository struct {
	todos     []Todo
	loadError error
	saveError error
	saveCalls int
}

func (r *fakeRepository) Load() ([]Todo, error) {
	if r.loadError != nil {
		return nil, r.loadError
	}
	return r.todos, nil
}

func (r *fakeRepository) Save(todos []Todo) error {
	r.saveCalls++
	if r.saveError != nil {
		return r.saveError
	}
	r.todos = todos
	return nil
}

func TestTodoService_WithRepo(t *testing.T) {
	initTodos := []Todo{
		{ID: 1, Title: "aaaa"},
		{ID: 2, Title: "bbbb"},
	}
	fakeRepo := fakeRepository{todos: initTodos}
	service, err := NewServiceWithRepository(&fakeRepo)
	if err != nil {
		t.Fatalf("got error: %v", err)
	}

	got := service.List()
	if !slices.Equal(initTodos, got) {
		t.Errorf("expected %v, got %v", initTodos, got)
	}

	_, err = service.Add("cccc", Date(""))
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	err = service.Save()
	if err != nil {
		t.Errorf("got error: %v", err)
	}

	todosFromRepo, err := fakeRepo.Load()
	if err != nil {
		t.Fatal(err)
	}

	if len(todosFromRepo) != 3 {
		t.Fatal("length of todos from repository should be 3")
	}
	if todosFromRepo[2].CreatedAt.IsZero() {
		t.Errorf("unexpected createdAt %v", time.Time{})
	}

	got = slices.Clone(todosFromRepo)
	got[2].CreatedAt = time.Time{}

	wanted := []Todo{
		{ID: 1, Title: "aaaa"},
		{ID: 2, Title: "bbbb"},
		{ID: 3, Title: "cccc"},
	}

	if !slices.Equal(wanted, got) {
		t.Errorf("expected %v, got %v", wanted, got)
	}
}

func TestTodoService_WithNilRepo(t *testing.T) {
	_, err := NewServiceWithRepository(nil)

	if err == nil {
		t.Errorf("expected error when passing nil repository")
	}
}

func TestTodoService_WithRepoLoadFailed(t *testing.T) {
	// Arrange
	loadErr := errors.New("load failed")
	fakeRepo := fakeRepository{
		loadError: loadErr,
	}

	// Act
	service, err := NewServiceWithRepository(&fakeRepo)

	// Assert
	if service != nil {
		t.Fatal("service should be nil")
	}
	if err == nil {
		t.Fatal("expected error")
	}
	if !errors.Is(err, loadErr) {
		t.Errorf("expected %v, got %v", loadErr, err)
	}
}

func TestTodoService_WithRepoSaveFailed(t *testing.T) {
	initTodos := []Todo{
		{ID: 1, Title: "aaaa"},
		{ID: 2, Title: "bbbb"},
	}
	fakeRepo := fakeRepository{todos: initTodos, saveError: errors.New("Save failed")}
	service, err := NewServiceWithRepository(&fakeRepo)
	if err != nil {
		t.Fatalf("got error: %v", err)
	}

	err = service.Save()
	if err == nil {
		t.Errorf("expected error when saving failed")
	}
}

func TestTodoService_MissRepo(t *testing.T) {
	service := NewService([]Todo{
		{ID: 1, Title: "aaaa"},
		{ID: 2, Title: "bbbb"},
	})

	err := service.Save()

	if err == nil {
		t.Error("expected error when missing repository")
	}

	_, err = service.AddAndSave("cccc", Date(""))

	if err == nil {
		t.Error("expected error when missing repository")
	}
}

func TestTodoService_ModifyLoadedTodos(t *testing.T) {
	initTodos := []Todo{
		{ID: 1, Title: "aaaa"},
		{ID: 2, Title: "bbbb"},
	}
	fakeRepo := fakeRepository{todos: initTodos}
	service, err := NewServiceWithRepository(&fakeRepo)
	if err != nil {
		t.Fatalf("got error: %v", err)
	}

	todos := service.List()
	todos[0].Title = "test"

	got := service.List()
	if !slices.Equal(initTodos, got) {
		t.Errorf("expected %v, got %v", initTodos, got)
	}
}

func TestTodoService_AddAndSave(t *testing.T) {
	initTodos := []Todo{
		{ID: 1, Title: "aaaa"},
		{ID: 2, Title: "bbbb"},
	}
	wantedTodo := Todo{
		ID:       3,
		Title:    "cccc",
		Done:     false,
		Priority: PriorityLow,
		DueDate:  Date("2026-05-05"),
	}
	fakeRepo := fakeRepository{todos: initTodos}
	service, err := NewServiceWithRepository(&fakeRepo)
	if err != nil {
		t.Fatalf("got error: %v", err)
	}

	newTodo, err := service.AddAndSave("cccc", Date("2026-05-05"))
	if err != nil {
		t.Fatal(err)
	}
	if newTodo.CreatedAt.IsZero() {
		t.Errorf("unexpected createdAt %v", time.Time{})
	}

	gotTodo := newTodo
	gotTodo.CreatedAt = time.Time{}

	if gotTodo != wantedTodo {
		t.Errorf("expected %v, got %v", wantedTodo, gotTodo)
	}

	wanted := append(slices.Clone(initTodos), wantedTodo)
	todosFromService := service.List()
	if len(todosFromService) != 3 {
		t.Fatal("length of todos should be 3")
	}
	if todosFromService[2].CreatedAt.IsZero() {
		t.Errorf("unexpected createdAt %v", time.Time{})
	}

	got := todosFromService
	got[2].CreatedAt = time.Time{}

	if !slices.Equal(wanted, got) {
		t.Errorf("expected %v, got %v", wanted, got)
	}

	todosFromRepo, err := service.repo.Load()
	if err != nil {
		t.Fatalf("got error %v", err)
	}

	if len(todosFromRepo) != 3 {
		t.Fatal("length of todos should be 3")
	}
	if todosFromRepo[2].CreatedAt.IsZero() {
		t.Errorf("unexpected createdAt %v", time.Time{})
	}

	got = slices.Clone(todosFromRepo)
	got[2].CreatedAt = time.Time{}

	if !slices.Equal(wanted, got) {
		t.Errorf("expected %v, got %v", wanted, got)
	}

	if fakeRepo.saveCalls != 1 {
		t.Errorf("expected 1, got %d", fakeRepo.saveCalls)
	}
}

func TestTodoService_AddAndSaveFailed(t *testing.T) {
	initTodos := []Todo{
		{ID: 1, Title: "aaaa"},
		{ID: 2, Title: "bbbb"},
	}
	saveError := errors.New("save failed")
	fakeRepo := fakeRepository{
		todos:     initTodos,
		saveError: saveError,
	}
	service, err := NewServiceWithRepository(&fakeRepo)
	if err != nil {
		t.Fatalf("got error: %v", err)
	}

	beforeService := service.List()
	beforeRepo := slices.Clone(fakeRepo.todos)

	todo, err := service.AddAndSave("cccc", Date(""))
	if err == nil {
		t.Error("expect got error when saving failed")
	}
	if !errors.Is(err, saveError) {
		t.Errorf("expected error %v, got %v", saveError, err)
	}
	if errors.Is(err, ErrInvalidTodo) {
		t.Errorf("unexpected validation error: %v", err)
	}

	defaultTodo := Todo{}
	if defaultTodo != todo {
		t.Errorf("expected %v, got %v", defaultTodo, todo)
	}

	got := service.List()
	if !slices.Equal(beforeService, got) {
		t.Errorf("expected %v, got %v", beforeService, got)
	}

	gotByRepo, err := service.repo.Load()
	if err != nil {
		t.Fatalf("got error %v", err)
	}
	if !slices.Equal(beforeRepo, gotByRepo) {
		t.Errorf("expected %v, gotByRepo %v", beforeRepo, gotByRepo)
	}

	if fakeRepo.saveCalls != 1 {
		t.Errorf("expected 1, got %d", fakeRepo.saveCalls)
	}
}

func TestTodoService_AddAndSaveOwnership(t *testing.T) {
	repo := &fakeRepository{
		todos: []Todo{
			{ID: 1, Title: "Learn Go"},
		},
	}

	service, err := NewServiceWithRepository(repo)
	if err != nil {
		t.Fatal(err)
	}

	_, err = service.AddAndSave("Learn SQL", Date(""))
	if err != nil {
		t.Fatal(err)
	}

	repo.todos[0].Title = "Modified By Repository"

	got := service.List()

	if got[0].Title != "Learn Go" {
		t.Errorf("Service data was modified: %s", got[0].Title)
	}
}

func TestTodoService_CompleteAndSave(t *testing.T) {
	initTodos := []Todo{
		{ID: 1, Title: "aaaa"},
		{ID: 2, Title: "bbbb"},
	}
	fakeRepo := fakeRepository{todos: initTodos}
	service, err := NewServiceWithRepository(&fakeRepo)
	if err != nil {
		t.Fatalf("got error: %v", err)
	}

	err = service.CompleteAndSave(1)
	if err != nil {
		t.Errorf("got error: %v", err)
	}

	wanted := []Todo{
		{ID: 1, Title: "aaaa", Done: true},
		{ID: 2, Title: "bbbb"},
	}
	got := service.List()

	if !slices.Equal(wanted, got) {
		t.Errorf("expected %v, got %v", wanted, got)
	}

	gotByRepo, err := service.repo.Load()
	if err != nil {
		t.Fatalf("got error %v", err)
	}
	if !slices.Equal(wanted, gotByRepo) {
		t.Errorf("expected %v, got %v", wanted, gotByRepo)
	}
}

func TestTodoService_CompleteAndSave_IDNotFound(t *testing.T) {
	initTodos := []Todo{
		{ID: 1, Title: "aaaa"},
		{ID: 2, Title: "bbbb"},
	}
	fakeRepo := fakeRepository{todos: initTodos}
	service, err := NewServiceWithRepository(&fakeRepo)
	if err != nil {
		t.Fatalf("got error: %v", err)
	}

	targetID := 3
	err = service.CompleteAndSave(targetID)
	if !errors.Is(err, ErrTodoNotFound) {
		t.Errorf("expect error %v, got %v", ErrTodoNotFound, err)
	}
	var notFoundErr *TodoNotFoundError
	if !errors.As(err, &notFoundErr) {
		t.Fatalf("expected error %v, got %v", notFoundErr, err)
	}
	if notFoundErr.ID != targetID {
		t.Errorf("expected %d, got %d", targetID, notFoundErr.ID)
	}

	got := service.List()
	if !slices.Equal(initTodos, got) {
		t.Errorf("expected %v, got %v", initTodos, got)
	}

	gotByRepo, err := service.repo.Load()
	if err != nil {
		t.Fatalf("got error %v", err)
	}
	if !slices.Equal(initTodos, gotByRepo) {
		t.Errorf("expected %v, gotByRepo %v", initTodos, gotByRepo)
	}
}

func TestTodoService_CompleteAndSave_Failed(t *testing.T) {
	initTodos := []Todo{
		{ID: 1, Title: "aaaa"},
		{ID: 2, Title: "bbbb"},
	}
	saveError := errors.New("save failed")
	fakeRepo := fakeRepository{
		todos:     initTodos,
		saveError: saveError,
	}
	service, err := NewServiceWithRepository(&fakeRepo)
	if err != nil {
		t.Fatalf("got error: %v", err)
	}

	err = service.CompleteAndSave(1)
	if !errors.Is(err, saveError) {
		t.Error("expect got error when saving failed")
	}

	got := service.List()
	if !slices.Equal(initTodos, got) {
		t.Errorf("expected %v, got %v", initTodos, got)
	}

	gotByRepo, err := service.repo.Load()
	if err != nil {
		t.Fatalf("got error %v", err)
	}
	if !slices.Equal(initTodos, gotByRepo) {
		t.Errorf("expected %v, gotByRepo %v", initTodos, gotByRepo)
	}
}

func TestTodoService_CompleteAndSave_ServiceWithoutRepo(t *testing.T) {
	initTodos := []Todo{
		{ID: 1, Title: "aaaa"},
		{ID: 2, Title: "bbbb"},
	}
	service := NewService(initTodos)

	err := service.CompleteAndSave(1)
	if err == nil {
		t.Error("expect repository not exists error")
	}

	got := service.List()
	if !slices.Equal(initTodos, got) {
		t.Errorf("expected %v, got %v", initTodos, got)
	}
}

func TestTodoService_CompleteAndSave_AlreadyDone(t *testing.T) {
	initTodos := []Todo{
		{ID: 1, Title: "aaaa", Done: true},
		{ID: 2, Title: "bbbb"},
	}
	fakeRepo := fakeRepository{todos: initTodos}
	service, err := NewServiceWithRepository(&fakeRepo)
	if err != nil {
		t.Fatalf("got error: %v", err)
	}

	err = service.CompleteAndSave(1)
	if err != nil {
		t.Errorf("got error: %v", err)
	}

	wanted := []Todo{
		{ID: 1, Title: "aaaa", Done: true},
		{ID: 2, Title: "bbbb"},
	}
	got := service.List()

	if !slices.Equal(wanted, got) {
		t.Errorf("expected %v, got %v", wanted, got)
	}

	gotByRepo, err := service.repo.Load()
	if err != nil {
		t.Fatalf("got error %v", err)
	}
	if !slices.Equal(wanted, gotByRepo) {
		t.Errorf("expected %v, got %v", wanted, gotByRepo)
	}
}

func TestTodoService_CompleteAndSave_Ownership(t *testing.T) {
	repo := &fakeRepository{
		todos: []Todo{
			{ID: 1, Title: "Learn Go"},
		},
	}
	service, err := NewServiceWithRepository(repo)
	if err != nil {
		t.Fatal(err)
	}

	err = service.CompleteAndSave(1)
	if err != nil {
		t.Fatal(err)
	}

	repo.todos[0].Done = false

	got := service.List()

	if !got[0].Done {
		t.Errorf("Service todo Done status was modified: %t", got[0].Done)
	}
}

func TestTodoService_DeleteAndSave(t *testing.T) {
	initTodos := []Todo{
		{ID: 1, Title: "aaaa"},
		{ID: 2, Title: "bbbb"},
		{ID: 3, Title: "cccc"},
	}
	fakeRepo := fakeRepository{todos: initTodos}
	service, err := NewServiceWithRepository(&fakeRepo)
	if err != nil {
		t.Fatalf("got error: %v", err)
	}

	err = service.DeleteAndSave(2)
	if err != nil {
		t.Errorf("got error: %v", err)
	}

	wanted := []Todo{
		{ID: 1, Title: "aaaa"},
		{ID: 3, Title: "cccc"},
	}
	got := service.List()

	if !slices.Equal(wanted, got) {
		t.Errorf("expected %v, got %v", wanted, got)
	}

	gotByRepo, err := service.repo.Load()
	if err != nil {
		t.Fatalf("got error %v", err)
	}
	if !slices.Equal(wanted, gotByRepo) {
		t.Errorf("expected %v, got %v", wanted, gotByRepo)
	}
}

func TestTodoService_DeleteAndSave_IDNotFound(t *testing.T) {
	initTodos := []Todo{
		{ID: 1, Title: "aaaa"},
		{ID: 2, Title: "bbbb"},
	}
	fakeRepo := fakeRepository{todos: initTodos}
	service, err := NewServiceWithRepository(&fakeRepo)
	if err != nil {
		t.Fatalf("got error: %v", err)
	}

	targetID := 99
	err = service.DeleteAndSave(targetID)
	if !errors.Is(err, ErrTodoNotFound) {
		t.Errorf("expect error %v, got %v", ErrTodoNotFound, err)
	}
	var notFoundErr *TodoNotFoundError
	if !errors.As(err, &notFoundErr) {
		t.Fatalf("expected error %v, got %v", notFoundErr, err)
	}
	if notFoundErr.ID != targetID {
		t.Errorf("expected %d, got %d", targetID, notFoundErr.ID)
	}

	got := service.List()
	if !slices.Equal(initTodos, got) {
		t.Errorf("expected %v, got %v", initTodos, got)
	}

	gotByRepo, err := service.repo.Load()
	if err != nil {
		t.Fatalf("got error %v", err)
	}
	if !slices.Equal(initTodos, gotByRepo) {
		t.Errorf("expected %v, gotByRepo %v", initTodos, gotByRepo)
	}
}

func TestTodoService_DeleteAndSave_SaveFailed(t *testing.T) {
	initTodos := []Todo{
		{ID: 1, Title: "aaaa"},
		{ID: 2, Title: "bbbb"},
	}
	saveError := errors.New("save failed")
	fakeRepo := fakeRepository{
		todos:     initTodos,
		saveError: saveError,
	}
	service, err := NewServiceWithRepository(&fakeRepo)
	if err != nil {
		t.Fatalf("got error: %v", err)
	}

	err = service.DeleteAndSave(1)
	if !errors.Is(err, saveError) {
		t.Error("expect got error when saving failed")
	}

	got := service.List()
	if !slices.Equal(initTodos, got) {
		t.Errorf("expected %v, got %v", initTodos, got)
	}

	gotByRepo, err := service.repo.Load()
	if err != nil {
		t.Fatalf("got error %v", err)
	}
	if !slices.Equal(initTodos, gotByRepo) {
		t.Errorf("expected %v, gotByRepo %v", initTodos, gotByRepo)
	}
}

func TestTodoService_DeleteAndSave_ServiceWithoutRepo(t *testing.T) {
	initTodos := []Todo{
		{ID: 1, Title: "aaaa"},
		{ID: 2, Title: "bbbb"},
	}
	service := NewService(initTodos)

	err := service.DeleteAndSave(1)
	if err == nil {
		t.Error("expect repository not exists error")
	}

	got := service.List()
	if !slices.Equal(initTodos, got) {
		t.Errorf("expected %v, got %v", initTodos, got)
	}
}

func TestTodoService_Add_Validation(t *testing.T) {
	tests := []struct {
		name       string
		title      string
		dueDate    Date
		wantErrors []FieldError
	}{
		{
			name:  "EmptyTitle",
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
			name:  "blankTitle",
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
			name:    "invalidDueDate",
			title:   "test",
			dueDate: Date("2027-02-29"),
			wantErrors: []FieldError{
				{
					Field:  "due_date",
					Value:  Date("2027-02-29"),
					Reason: "invalid date",
				},
			},
		},
	}

	defaultTodo := Todo{}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			initial := []Todo{
				{ID: 7, Title: "aaaa"},
			}
			service := NewService(initial)

			before := service.List()

			todo, err := service.Add(tt.title, tt.dueDate)
			if err == nil {
				t.Fatal("expected error")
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

			if todo != defaultTodo {
				t.Errorf("expected %v, got %v", defaultTodo, todo)
			}

			after := service.List()
			if !slices.Equal(before, after) {
				t.Errorf("expected %v, got %v", before, after)
			}
		})
	}
}

func TestTodoService_AddAndSave_Validation(t *testing.T) {
	tests := []struct {
		name       string
		title      string
		dueDate    Date
		wantErrors []FieldError
	}{
		{
			name:  "EmptyTitle",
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
			name:  "blankTitle",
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
			name:    "invalidDueDate",
			title:   "test",
			dueDate: Date("2027-02-29"),
			wantErrors: []FieldError{
				{
					Field:  "due_date",
					Value:  Date("2027-02-29"),
					Reason: "invalid date",
				},
			},
		},
	}

	defaultTodo := Todo{}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			initial := []Todo{
				{ID: 7, Title: "aaaa"},
			}
			fakeRepo := fakeRepository{todos: initial}
			service, err := NewServiceWithRepository(&fakeRepo)
			if err != nil {
				t.Fatal(err)
			}

			beforeService := service.List()
			beforeRepo := slices.Clone(fakeRepo.todos)

			todo, err := service.AddAndSave(tt.title, tt.dueDate)
			if err == nil {
				t.Fatal("expected error")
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

			if todo != defaultTodo {
				t.Errorf("expected %v, got %v", defaultTodo, todo)
			}

			list := service.List()
			if !slices.Equal(list, initial) {
				t.Errorf("expected %v, got %v", initial, list)
			}

			if !slices.Equal(beforeService, service.List()) {
				t.Errorf("expected %v, got %v", beforeService, service.List())
			}

			if !slices.Equal(beforeRepo, fakeRepo.todos) {
				t.Errorf("expected %v, got %v", beforeRepo, fakeRepo.todos)
			}

			if fakeRepo.saveCalls != 0 {
				t.Errorf("expected 0, got %d", fakeRepo.saveCalls)
			}
		})
	}
}

func TestNewServiceWithRepository_MultipleInvalidTodos(t *testing.T) {
	initTodos := []Todo{
		{ID: 1, Title: "aaaa"},
		{ID: -2, Title: " "},
		{ID: 3, Title: "bbbb"},
		{ID: -3, Title: "xxxx"},
	}
	fakeRepo := fakeRepository{todos: initTodos}
	service, err := NewServiceWithRepository(&fakeRepo)
	if service != nil {
		t.Fatalf("expected nil service, got %v", service)
	}
	if err == nil {
		t.Fatal("expected CollectionValidationError")
	}
	if fakeRepo.saveCalls != 0 {
		t.Errorf("expected 0, got %d", fakeRepo.saveCalls)
	}

	if !errors.Is(err, ErrInvalidTodo) {
		t.Errorf("expected ErrInvalidTodo, got %v", err)
	}

	var collectionValidationError *CollectionValidationError
	if !errors.As(err, &collectionValidationError) {
		t.Fatalf("expected CollectionValidationError, got %v", err)
	}

	if len(collectionValidationError.Errors) != 2 {
		t.Fatalf("expected length of errors: 2, got %d", len(collectionValidationError.Errors))
	}

	for _, item := range collectionValidationError.Errors {
		if item.Err == nil {
			t.Fatalf("expected non-nil ValidationError at index %d",
				item.Index)
		}
	}

	firstErr := collectionValidationError.Errors[0]
	if firstErr.Index != 1 {
		t.Errorf("expected 1, got %d", firstErr.Index)
	}
	wantFirstErrors := []FieldError{
		{
			Field:  "id",
			Value:  -2,
			Reason: "must be positive",
		},
		{
			Field:  "title",
			Value:  " ",
			Reason: "cannot be blank",
		},
	}
	if !reflect.DeepEqual(wantFirstErrors, firstErr.Err.Errors) {
		t.Errorf("expected %v, got %v", wantFirstErrors, firstErr.Err.Errors)
	}

	secondErr := collectionValidationError.Errors[1]
	if secondErr.Index != 3 {
		t.Errorf("expected 3, got %d", secondErr.Index)
	}
	wantSecondErrors := []FieldError{
		{
			Field:  "id",
			Value:  -3,
			Reason: "must be positive",
		},
	}
	if !reflect.DeepEqual(wantSecondErrors, secondErr.Err.Errors) {
		t.Errorf("expected %v, got %v", wantSecondErrors, secondErr.Err.Errors)
	}
}

func TestNewServiceWithRepository_EmptyTodos(t *testing.T) {
	// Arrange
	repo := &fakeRepository{
		todos: []Todo{},
	}

	// Act
	service, err := NewServiceWithRepository(repo)

	// Assert
	if err != nil {
		t.Fatal(err)
	}
	if service == nil {
		t.Fatal("service should not be nil")
	}

	list := service.List()
	if len(list) != 0 {
		t.Errorf("expected 0, got %d", len(list))
	}
}

func TestNewServiceWithRepository_Ownership(t *testing.T) {
	initTodos := []Todo{
		{ID: 1, Title: "Learn Go"},
	}
	fakeRepo := fakeRepository{todos: initTodos}
	service, err := NewServiceWithRepository(&fakeRepo)
	if err != nil {
		t.Fatal(err)
	}
	if service == nil {
		t.Fatal("service should not be nil")
	}

	fakeRepo.todos[0].Title = "Modified By Repository"
	list := service.List()

	want := []Todo{
		{ID: 1, Title: "Learn Go"},
	}
	if !slices.Equal(list, want) {
		t.Errorf("expected %v, got %v", want, list)
	}
}

func TestTodoService_Add_WithDueDate(t *testing.T) {
	initial := []Todo{}
	service := NewService(initial)

	got, err := service.Add("test", Date("2026-05-05"))
	if err != nil {
		t.Fatal(err)
	}
	if got.CreatedAt.IsZero() {
		t.Errorf("unexpected createdAt %v", time.Time{})
	}
	got.CreatedAt = time.Time{}

	want := Todo{
		ID:      1,
		Title:   "test",
		DueDate: Date("2026-05-05"),
	}
	if want != got {
		t.Errorf("expected %v, got %v", want, got)
	}

	gotList := service.List()
	if len(gotList) != 1 {
		t.Fatalf("expected 1, got %d", len(gotList))
	}
	got = gotList[0]
	if got.CreatedAt.IsZero() {
		t.Errorf("unexpected createdAt %v", time.Time{})
	}
	got.CreatedAt = time.Time{}
	if want != got {
		t.Errorf("expected %v, got %v", want, got)
	}
}
