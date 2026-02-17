package queue

import "fmt"

type QueueError struct {
	code    string
	message string
}

func (e QueueError) Error() string {
	return fmt.Sprintf("[code: %s] queue error: %s", e.code, e.message)
}

func (e QueueError) Code() string {
	return e.code
}

const EMPTY_QUEUE_CODE = "0001"
const EMPTY_QUEUE_MESSAGE = "Queue is empty."

var ErrEmptyQueue = QueueError{code: EMPTY_QUEUE_CODE, message: EMPTY_QUEUE_MESSAGE}
