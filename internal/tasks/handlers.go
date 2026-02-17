package tasks

import (
	"fmt"
	"log"
	"time"
)

func LogDataHandler[T any](task *Task[T]) error {
	if task.TaskType != TaskTypeLogData {
		return fmt.Errorf("task type mismatch: got %s wanted %s", task.TaskType, TaskTypeLogData)
	}

	task.Status = TaskStatusRunning
	task.UpdatedAt = time.Now()

	log.Printf("Processing task %s: %v", task.Id, task.Data)

	time.Sleep(1 * time.Second)

	log.Printf("%v", task.Data)

	time.Sleep(1 * time.Second)

	task.Status = TaskStatusCompleted
	task.UpdatedAt = time.Now()

	log.Printf("Task %s completed", task.Id)

	return nil
}
