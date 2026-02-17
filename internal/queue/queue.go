package queue

import "sync"

type SafeQueue[T any] struct {
	items []T
	mu    sync.RWMutex
}

func NewSafeQueue[T any]() *SafeQueue[T] {
	return &SafeQueue[T]{
		items: make([]T, 0),
	}
}

func (q *SafeQueue[T]) Enqueue(item T) {
	q.mu.Lock()
	defer q.mu.Unlock()

	q.items = append(q.items, item)
}

func (q *SafeQueue[T]) Dequeue() (T, error) {

	q.mu.Lock()
	defer q.mu.Unlock()

	if len(q.items) == 0 {
		var zero T
		return zero, ErrEmptyQueue
	}

	item := q.items[0]
	q.items = q.items[1:]

	return item, nil
}

func (q *SafeQueue[T]) Count() int {
	q.mu.RLock()
	defer q.mu.RUnlock()

	return len(q.items)
}
