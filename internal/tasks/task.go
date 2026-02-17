package tasks

import "time"

type TaskStatus string

const (
	TaskStatusPending   TaskStatus = "pending"
	TaskStatusRunning   TaskStatus = "running"
	TaskStatusCompleted TaskStatus = "completed"
	TaskStatusFailed    TaskStatus = "failed"
)

type TaskType string

const (
	TaskTypeLogData TaskType = "log_data"
)

type Task[T any] struct {
	Id        string
	TaskType  TaskType
	Data      T
	CreatedAt time.Time
	UpdatedAt time.Time
	Status    TaskStatus
}

type TaskHandler interface {
	Run(task *Task[any]) error
}

func NewTask[T any](id string, taskType TaskType, data T) *Task[T] {
	return &Task[T]{
		Id:        id,
		TaskType:  taskType,
		Data:      data,
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
		Status:    TaskStatusPending,
	}
}
