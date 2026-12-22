package services

import (
	"context"
	"errors"
	"testing"

	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"realm1-task-api/models"
)

type fakeTaskRepository struct {
	created models.Task
}

func (f *fakeTaskRepository) Create(_ context.Context, task models.Task) error {
	f.created = task
	return nil
}

func (f *fakeTaskRepository) GetAll(context.Context, primitive.ObjectID) ([]models.Task, error) {
	return nil, nil
}

func (f *fakeTaskRepository) GetByID(context.Context, primitive.ObjectID, primitive.ObjectID) (models.Task, error) {
	return models.Task{}, nil
}

func (f *fakeTaskRepository) Update(context.Context, primitive.ObjectID, primitive.ObjectID, bson.M) (models.Task, error) {
	return models.Task{}, nil
}

func (f *fakeTaskRepository) Delete(context.Context, primitive.ObjectID, primitive.ObjectID) (bool, error) {
	return false, nil
}

func TestTaskServiceCreate(t *testing.T) {
	repository := &fakeTaskRepository{}
	service := NewTaskService(repository)
	userID := primitive.NewObjectID().Hex()

	task, err := service.Create(context.Background(), userID, models.CreateTaskRequest{
		Title:       "  Learn Go  ",
		Description: " Backend practice ",
	})
	if err != nil {
		t.Fatalf("Create returned an unexpected error: %v", err)
	}
	if task.Title != "Learn Go" || task.Description != "Backend practice" {
		t.Fatalf("Create did not trim fields: %+v", task)
	}
	if repository.created.ID != task.ID {
		t.Fatal("task was not passed to the repository")
	}
}

func TestTaskServiceCreateRejectsInvalidInput(t *testing.T) {
	tests := []struct {
		name    string
		userID  string
		title   string
		wantErr error
	}{
		{name: "empty title", userID: primitive.NewObjectID().Hex(), title: "   ", wantErr: ErrTitleRequired},
		{name: "invalid user id", userID: "not-an-object-id", title: "Valid title", wantErr: ErrInvalidID},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			service := NewTaskService(&fakeTaskRepository{})
			_, err := service.Create(context.Background(), test.userID, models.CreateTaskRequest{Title: test.title})
			if !errors.Is(err, test.wantErr) {
				t.Fatalf("expected error %v, got %v", test.wantErr, err)
			}
		})
	}
}

func TestValidateCreateTaskRequest(t *testing.T) {
	tests := []struct {
		name    string
		request models.CreateTaskRequest
		wantErr bool
	}{
		{name: "valid title", request: models.CreateTaskRequest{Title: "Read Go docs"}},
		{name: "empty title", request: models.CreateTaskRequest{Title: ""}, wantErr: true},
		{name: "spaces only", request: models.CreateTaskRequest{Title: "   "}, wantErr: true},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			err := ValidateCreateTaskRequest(test.request)
			if (err != nil) != test.wantErr {
				t.Fatalf("ValidateCreateTaskRequest() error = %v, wantErr %v", err, test.wantErr)
			}
		})
	}
}

func TestFieldErrorSupportsErrorsAsAndIs(t *testing.T) {
	wrapped := errors.New("outer context")
	field := &FieldError{Field: "title", Message: "is required", Cause: ErrTitleRequired}
	err := errors.Join(wrapped, field)

	var target *FieldError
	if !errors.As(err, &target) {
		t.Fatal("errors.As did not find FieldError")
	}
	if target.Field != "title" {
		t.Fatalf("unexpected field: %s", target.Field)
	}
	if !errors.Is(err, ErrTitleRequired) {
		t.Fatal("errors.Is did not find ErrTitleRequired")
	}
}
