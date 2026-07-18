package response

import (
	"errors"
	"fmt"

	"github.com/Autumn-27/ScopeSentry/internal/models"
)

var (
	ErrInvalidAction     = errors.New("invalid traffic response action")
	ErrInvalidTransition = errors.New("invalid traffic response status transition")
)

// ValidateAction rejects response commands outside the first supported scope.
func ValidateAction(action models.ResponseAction) error {
	switch action {
	case models.ActionBlockIP, models.ActionUnblockIP:
		return nil
	default:
		return fmt.Errorf("%w: %s", ErrInvalidAction, action)
	}
}

// ValidateTransition enforces the response execution state machine.
func ValidateTransition(from, to models.ResponseStatus) error {
	allowed := false
	switch from {
	case models.ResponseRequested:
		allowed = to == models.ResponseExecuting || to == models.ResponseFailed
	case models.ResponseExecuting:
		allowed = to == models.ResponseApplied || to == models.ResponseFailed || to == models.ResponseUnknown
	case models.ResponseFailed:
		allowed = to == models.ResponseExecuting
	case models.ResponseUnknown:
		allowed = to == models.ResponseApplied || to == models.ResponseFailed
	case models.ResponseApplied:
		allowed = false
	}
	if !allowed {
		return fmt.Errorf("%w: %s -> %s", ErrInvalidTransition, from, to)
	}
	return nil
}

// CanRetry reports whether a failed execution may explicitly retry.
func CanRetry(status models.ResponseStatus) bool {
	return status == models.ResponseFailed
}

// NeedsReconciliation reports whether the engine result must be queried or
// manually checked before another execution decision is made.
func NeedsReconciliation(status models.ResponseStatus) bool {
	return status == models.ResponseUnknown
}

// CanExecute protects confirmed and uncertain results from blind replay.
func CanExecute(status models.ResponseStatus) bool {
	return status == models.ResponseRequested || status == models.ResponseFailed
}
