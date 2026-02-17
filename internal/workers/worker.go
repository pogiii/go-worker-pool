package workers

import (
	"log"
	"time"

	"github.com/pogiii/go-worker-pool/internal/queue"
	"github.com/pogiii/go-worker-pool/internal/tasks"
)

type Worker[T any] struct {
	id string
}

func NewWorker[T any](id string) Worker[T] {
	return Worker[T]{id: id}
}

func (w *Worker[T]) Start(q *queue.SafeQueue[*tasks.Task[T]]) {
	// get from queue.
	for {
		task, err := q.Dequeue()

		if err == queue.ErrEmptyQueue {
			log.Printf("[worker %s] queue empty, waiting...", w.id)
			time.Sleep(5 * time.Second)
			continue
		}

		switch task.TaskType {
		case tasks.TaskTypeLogData:
			tasks.LogDataHandler(task)
		default:
			log.Printf("[worker %s] unknown task type: %s", w.id, task.TaskType)
		}
	}
}
