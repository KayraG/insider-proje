package worker

import "errors"

var (
	ErrQueueFull = errors.New("job queue is full")
	ErrJobTimeout = errors.New("job processing timeout")
)
