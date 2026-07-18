package response

import (
	"errors"
	"testing"

	"github.com/Autumn-27/ScopeSentry/internal/constants"
	"github.com/Autumn-27/ScopeSentry/internal/models"
)

func TestStateContractValues(t *testing.T) {
	actions := map[models.ResponseAction]string{
		models.ActionBlockIP:   "BLOCK_IP",
		models.ActionUnblockIP: "UNBLOCK_IP",
	}
	for action, want := range actions {
		if string(action) != want {
			t.Fatalf("action = %q, want %q", action, want)
		}
	}

	statuses := map[models.ResponseStatus]string{
		models.ResponseRequested: "REQUESTED",
		models.ResponseExecuting: "EXECUTING",
		models.ResponseApplied:   "APPLIED",
		models.ResponseFailed:    "FAILED",
		models.ResponseUnknown:   "UNKNOWN",
	}
	for status, want := range statuses {
		if string(status) != want {
			t.Fatalf("status = %q, want %q", status, want)
		}
	}
}

func TestStateAcceptsSupportedActions(t *testing.T) {
	for _, action := range []models.ResponseAction{
		models.ActionBlockIP,
		models.ActionUnblockIP,
	} {
		if err := ValidateAction(action); err != nil {
			t.Fatalf("ValidateAction(%q) returned error: %v", action, err)
		}
	}
}

func TestStateRejectsUnsupportedAction(t *testing.T) {
	if err := ValidateAction(models.ResponseAction("BLOCK_CIDR")); !errors.Is(err, ErrInvalidAction) {
		t.Fatalf("ValidateAction error = %v, want ErrInvalidAction", err)
	}
}

func TestStateAllowsLifecycleTransitions(t *testing.T) {
	transitions := []struct {
		from models.ResponseStatus
		to   models.ResponseStatus
	}{
		{models.ResponseRequested, models.ResponseExecuting},
		{models.ResponseRequested, models.ResponseFailed},
		{models.ResponseExecuting, models.ResponseApplied},
		{models.ResponseExecuting, models.ResponseFailed},
		{models.ResponseExecuting, models.ResponseUnknown},
		{models.ResponseFailed, models.ResponseExecuting},
		{models.ResponseUnknown, models.ResponseApplied},
		{models.ResponseUnknown, models.ResponseFailed},
	}

	for _, transition := range transitions {
		if err := ValidateTransition(transition.from, transition.to); err != nil {
			t.Errorf("ValidateTransition(%q, %q) returned error: %v", transition.from, transition.to, err)
		}
	}
}

func TestStateFailedCanRetry(t *testing.T) {
	if !CanRetry(models.ResponseFailed) {
		t.Fatal("FAILED response must be retryable")
	}
	for _, status := range []models.ResponseStatus{
		models.ResponseRequested,
		models.ResponseExecuting,
		models.ResponseApplied,
		models.ResponseUnknown,
	} {
		if CanRetry(status) {
			t.Fatalf("status %q must not be directly retryable", status)
		}
	}
}

func TestStateUnknownRequiresReconciliation(t *testing.T) {
	if !NeedsReconciliation(models.ResponseUnknown) {
		t.Fatal("UNKNOWN response must require reconciliation")
	}
	if NeedsReconciliation(models.ResponseApplied) {
		t.Fatal("APPLIED response must not require reconciliation")
	}
}

func TestStateAppliedCannotExecuteAgain(t *testing.T) {
	if CanExecute(models.ResponseApplied) {
		t.Fatal("APPLIED response must not execute again")
	}
	if !CanExecute(models.ResponseRequested) {
		t.Fatal("REQUESTED response must be executable")
	}
	if !CanExecute(models.ResponseFailed) {
		t.Fatal("FAILED response must be executable as a retry")
	}
}

func TestStateRejectsInvalidTransitions(t *testing.T) {
	transitions := []struct {
		from models.ResponseStatus
		to   models.ResponseStatus
	}{
		{models.ResponseApplied, models.ResponseExecuting},
		{models.ResponseUnknown, models.ResponseExecuting},
		{models.ResponseRequested, models.ResponseApplied},
		{models.ResponseStatus("INVALID"), models.ResponseExecuting},
		{models.ResponseRequested, models.ResponseStatus("INVALID")},
	}

	for _, transition := range transitions {
		if err := ValidateTransition(transition.from, transition.to); !errors.Is(err, ErrInvalidTransition) {
			t.Errorf("ValidateTransition(%q, %q) error = %v, want ErrInvalidTransition", transition.from, transition.to, err)
		}
	}
}

func TestStateTrafficRespondPermissionIsSuperAdminOnly(t *testing.T) {
	if !hasPermission(constants.RolePermissions[constants.RoleSuperAdmin], constants.PermissionTrafficRespond) {
		t.Fatal("super_admin missing traffic:respond")
	}
	for _, role := range []string{constants.RoleAdmin, constants.RoleUser, constants.RoleGuest} {
		if hasPermission(constants.RolePermissions[role], constants.PermissionTrafficRespond) {
			t.Fatalf("role %q must not receive traffic:respond", role)
		}
	}
}

func hasPermission(permissions []string, want string) bool {
	for _, permission := range permissions {
		if permission == want {
			return true
		}
	}
	return false
}
