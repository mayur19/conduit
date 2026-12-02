// Package notimpl marks features that are planned but not built yet. Every
// error names the task in docs/TASKS.md that will remove it.
package notimpl

import (
	"errors"
	"fmt"
)

// Error reports a missing feature and the task that covers it.
type Error struct {
	Task string
	What string
}

func (e *Error) Error() string {
	return fmt.Sprintf("not implemented: %s (task %s)", e.What, e.Task)
}

// New returns a not-implemented error for task.
func New(task, what string) error { return &Error{Task: task, What: what} }

// Is reports whether err is, or wraps, a not-implemented error.
func Is(err error) bool {
	var e *Error
	return errors.As(err, &e)
}

// Task returns the task named by err, or "" if err is not a not-implemented error.
func Task(err error) string {
	var e *Error
	if errors.As(err, &e) {
		return e.Task
	}
	return ""
}
