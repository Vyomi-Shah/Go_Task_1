package handlers

import (
	"context"
	"errors"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
	"realm1-task-api/models"
	"realm1-task-api/services"
)

type TaskService interface {
	Create(ctx context.Context, userID string, request models.CreateTaskRequest) (models.Task, error)
	GetAll(ctx context.Context, userID string) ([]models.Task, error)
	GetByID(ctx context.Context, taskID string, userID string) (models.Task, error)
	Update(ctx context.Context, taskID string, userID string, request models.UpdateTaskRequest) (models.Task, error)
	Delete(ctx context.Context, taskID string, userID string) error
}

type TaskHandler struct {
	service TaskService
}

func NewTaskHandler(service services.TaskService) *TaskHandler {
	return &TaskHandler{service: service}
}

func taskResponse(c *gin.Context, status int, success bool, message string, data interface{}) {
	c.JSON(status, gin.H{
		"success": success,
		"message": message,
		"data":    data,
	})
}

func taskError(c *gin.Context, err error) {
	var fieldError *services.FieldError
	switch {
	case errors.Is(err, services.ErrInvalidID), errors.Is(err, services.ErrTitleRequired), errors.Is(err, services.ErrNoUpdateFields):
		data := interface{}(nil)
		if errors.As(err, &fieldError) {
			data = gin.H{"field": fieldError.Field, "error": fieldError.Message}
		}
		taskResponse(c, http.StatusBadRequest, false, err.Error(), data)
	case errors.Is(err, services.ErrTaskNotFound):
		taskResponse(c, http.StatusNotFound, false, services.ErrTaskNotFound.Error(), nil)
	default:
		taskResponse(c, http.StatusInternalServerError, false, "Could not complete task request", nil)
	}
}

func (h *TaskHandler) Create(c *gin.Context) {
	var request models.CreateTaskRequest
	if err := c.ShouldBindJSON(&request); err != nil {
		taskResponse(c, http.StatusBadRequest, false, "Invalid JSON request", nil)
		return
	}

	ctx, cancel := context.WithTimeout(c.Request.Context(), 5*time.Second)
	defer cancel()

	task, err := h.service.Create(ctx, c.GetString("user_id"), request)
	if err != nil {
		taskError(c, err)
		return
	}
	taskResponse(c, http.StatusCreated, true, "Task created", task)
}

func (h *TaskHandler) GetAll(c *gin.Context) {
	ctx, cancel := context.WithTimeout(c.Request.Context(), 5*time.Second)
	defer cancel()

	tasks, err := h.service.GetAll(ctx, c.GetString("user_id"))
	if err != nil {
		taskError(c, err)
		return
	}
	taskResponse(c, http.StatusOK, true, "Tasks found", tasks)
}

func (h *TaskHandler) GetByID(c *gin.Context) {
	ctx, cancel := context.WithTimeout(c.Request.Context(), 5*time.Second)
	defer cancel()

	task, err := h.service.GetByID(ctx, c.Param("id"), c.GetString("user_id"))
	if err != nil {
		taskError(c, err)
		return
	}
	taskResponse(c, http.StatusOK, true, "Task found", task)
}

func (h *TaskHandler) Update(c *gin.Context) {
	var request models.UpdateTaskRequest
	if err := c.ShouldBindJSON(&request); err != nil {
		taskResponse(c, http.StatusBadRequest, false, "Invalid JSON request", nil)
		return
	}

	ctx, cancel := context.WithTimeout(c.Request.Context(), 5*time.Second)
	defer cancel()

	task, err := h.service.Update(ctx, c.Param("id"), c.GetString("user_id"), request)
	if err != nil {
		taskError(c, err)
		return
	}
	taskResponse(c, http.StatusOK, true, "Task updated", task)
}

func (h *TaskHandler) Delete(c *gin.Context) {
	ctx, cancel := context.WithTimeout(c.Request.Context(), 5*time.Second)
	defer cancel()

	err := h.service.Delete(ctx, c.Param("id"), c.GetString("user_id"))
	if err != nil {
		taskError(c, err)
		return
	}
	taskResponse(c, http.StatusOK, true, "Task deleted", nil)
}
