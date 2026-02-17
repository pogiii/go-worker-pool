package main

import (
	"log"
	"strconv"
	"sync"

	"github.com/pogiii/go-worker-pool/internal/queue"
	"github.com/pogiii/go-worker-pool/internal/tasks"
	"github.com/pogiii/go-worker-pool/internal/workers"
)

func main() {

	// To demo a worker pool, we'll create some demo data and tasks.
	// to process.

	demoData := []string{
		"Hello, world!",
		"This is a test",
		"This is another test",
		"This is a third test",
		"This is a fourth test",
		"This is a fifth test",
		"This is a sixth test",
		"This is a seventh test",
		"This is a eighth test",
		"This is a ninth test",
		"This is a tenth test",
		"This is a eleventh test",
		"This is a twelfth test",
		"This is a thirteenth test",
		"This is a fourteenth test",
		"This is a fifteenth test",
		"This is a sixteenth test",
		"This is a seventeenth test",
		"This is a eighteenth test",
		"This is a nineteenth test",
		"This is a twentieth test",
	}

	q := queue.NewSafeQueue[*tasks.Task[string]]()

	for index, data := range demoData {
		task := tasks.NewTask(strconv.Itoa(index), tasks.TaskTypeLogData, data)
		q.Enqueue(task)
	}

	log.Printf("Queue count: %d", q.Count())

	log.Printf("Starting workers")

	const workerCount = 5

	wg := sync.WaitGroup{}

	for i := 0; i < workerCount; i++ {
		wg.Add(1)
		worker := workers.NewWorker[string](strconv.Itoa(i))
		go func() {
			defer wg.Done()

			worker.Start(q)
		}()
	}

	wg.Wait()
}
