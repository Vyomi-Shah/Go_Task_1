package services

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"go.mongodb.org/mongo-driver/mongo"
	"realm1-task-api/models"
	"realm1-task-api/repositories"
)

var ErrInvalidID = errors.New("invalid task or user ID")
var ErrTitleRequired = errors.New("title is required")
var ErrNoUpdateFields = errors.New("at least one field is required")
var ErrTaskNotFound = errors.New("task not found")

type FieldError struct {
	Field   string
	Message string
	Cause   error
}

func (e *FieldError) Error() string {
	return e.Field + ": " + e.Message
}

func (e *FieldError) Unwrap() error {
	return e.Cause
}

func ValidateCreateTaskRequest(request models.CreateTaskRequest) error {
	if strings.TrimSpace(request.Title) == "" {
		return &FieldError{Field: "title", Message: "is required", Cause: ErrTitleRequired}
	}
	return nil
}

type TaskService interface {
	Create(ctx context.Context, userID string, request models.CreateTaskRequest) (models.Task, error)
	GetAll(ctx context.Context, userID string) ([]models.Task, error)
	GetByID(ctx context.Context, taskID string, userID string) (models.Task, error)
	Update(ctx context.Context, taskID string, userID string, request models.UpdateTaskRequest) (models.Task, error)
	Delete(ctx context.Context, taskID string, userID string) error
}

type taskService struct {
	repository repositories.TaskRepository
}

func NewTaskService(repository repositories.TaskRepository) TaskService {
	return &taskService{repository: repository}
}

func parseIDs(taskID string, userID string) (primitive.ObjectID, primitive.ObjectID, error) {
	taskObjectID, err := primitive.ObjectIDFromHex(taskID)
	if err != nil {
		return primitive.NilObjectID, primitive.NilObjectID, ErrInvalidID
	}

	userObjectID, err := primitive.ObjectIDFromHex(userID)
	if err != nil {
		return primitive.NilObjectID, primitive.NilObjectID, ErrInvalidID
	}

	return taskObjectID, userObjectID, nil
}

func (s *taskService) Create(ctx context.Context, userID string, request models.CreateTaskRequest) (models.Task, error) {
	userObjectID, err := primitive.ObjectIDFromHex(userID)
	if err != nil {
		return models.Task{}, ErrInvalidID
	}

	if err := ValidateCreateTaskRequest(request); err != nil {
		return models.Task{}, fmt.Errorf("validate create task: %w", err)
	}
	title := strings.TrimSpace(request.Title)

	now := time.Now()
	task := models.Task{
		ID:          primitive.NewObjectID(),
		UserID:      userObjectID,
		Title:       title,
		Description: strings.TrimSpace(request.Description),
		Completed:   false,
		CreatedAt:   now,
		UpdatedAt:   now,
	}

	if err := s.repository.Create(ctx, task); err != nil {
		return models.Task{}, err
	}
	return task, nil
}

func (s *taskService) GetAll(ctx context.Context, userID string) ([]models.Task, error) {
	userObjectID, err := primitive.ObjectIDFromHex(userID)
	if err != nil {
		return nil, ErrInvalidID
	}
	return s.repository.GetAll(ctx, userObjectID)
}

func (s *taskService) GetByID(ctx context.Context, taskID string, userID string) (models.Task, error) {
	taskObjectID, userObjectID, err := parseIDs(taskID, userID)
	if err != nil {
		return models.Task{}, err
	}

	task, err := s.repository.GetByID(ctx, taskObjectID, userObjectID)
	if err == mongo.ErrNoDocuments {
		return models.Task{}, ErrTaskNotFound
	}
	return task, err
}

func (s *taskService) Update(ctx context.Context, taskID string, userID string, request models.UpdateTaskRequest) (models.Task, error) {
	taskObjectID, userObjectID, err := parseIDs(taskID, userID)
	if err != nil {
		return models.Task{}, err
	}

	updates := bson.M{}
	if request.Title != nil {
		title := strings.TrimSpace(*request.Title)
		if title == "" {
			return models.Task{}, fmt.Errorf("validate update task: %w", &FieldError{Field: "title", Message: "cannot be empty", Cause: ErrTitleRequired})
		}
		updates["title"] = title
	}
	if request.Description != nil {
		updates["description"] = strings.TrimSpace(*request.Description)
	}
	if request.Completed != nil {
		updates["completed"] = *request.Completed
	}
	if len(updates) == 0 {
		return models.Task{}, ErrNoUpdateFields
	}

	updates["updated_at"] = time.Now()
	task, err := s.repository.Update(ctx, taskObjectID, userObjectID, updates)
	if err == mongo.ErrNoDocuments {
		return models.Task{}, ErrTaskNotFound
	}
	return task, err
}

func (s *taskService) Delete(ctx context.Context, taskID string, userID string) error {
	taskObjectID, userObjectID, err := parseIDs(taskID, userID)
	if err != nil {
		return err
	}

	deleted, err := s.repository.Delete(ctx, taskObjectID, userObjectID)
	if err != nil {
		return err
	}
	if !deleted {
		return ErrTaskNotFound
	}
	return nil
}
