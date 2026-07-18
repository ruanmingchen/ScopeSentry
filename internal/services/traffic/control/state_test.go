package control

import (
	"errors"
	"reflect"
	"testing"

	"github.com/go-playground/validator/v10"

	"github.com/Autumn-27/ScopeSentry/internal/constants"
	"github.com/Autumn-27/ScopeSentry/internal/models"
)

func TestStateApplyStatusValues(t *testing.T) {
	tests := map[models.ApplyStatus]string{
		models.ApplySubmitted: "SUBMITTED",
		models.ApplyApplied:   "APPLIED",
		models.ApplyFailed:    "FAILED",
		models.ApplyUnknown:   "UNKNOWN",
	}

	for status, want := range tests {
		if got := string(status); got != want {
			t.Fatalf("status %q = %q, want %q", status, got, want)
		}
	}
}

func TestStateControlRequestMetaRequiresRequestAndIdempotencyKeys(t *testing.T) {
	validate := validator.New()
	for _, meta := range []models.ControlRequestMeta{
		{},
		{RequestID: "request-1"},
		{IdempotencyKey: "idempotency-1"},
	} {
		if err := validate.Struct(meta); err == nil {
			t.Fatalf("expected validation error for %#v", meta)
		}
	}

	if err := validate.Struct(models.ControlRequestMeta{
		RequestID:      "request-1",
		IdempotencyKey: "idempotency-1",
	}); err != nil {
		t.Fatalf("valid metadata rejected: %v", err)
	}
}

func TestStateOnlyAppliedIsSuccessful(t *testing.T) {
	for _, status := range []models.ApplyStatus{
		models.ApplySubmitted,
		models.ApplyFailed,
		models.ApplyUnknown,
		models.ApplyStatus("UNRECOGNIZED"),
	} {
		if status.Successful() {
			t.Fatalf("status %q must not be successful", status)
		}
	}

	if !models.ApplyApplied.Successful() {
		t.Fatal("APPLIED must be successful")
	}
}

func TestStateDuplicateActionReturnsOriginalResult(t *testing.T) {
	existing := models.ControlResult{
		RequestID:     "request-1",
		ActionDigest:  "sha256:one",
		DesiredStatus: "enabled",
		AppliedStatus: "enabled",
		ApplyStatus:   models.ApplyApplied,
		Message:       "applied",
	}

	got, err := models.ReplayControlResult(existing, "sha256:one")
	if err != nil {
		t.Fatalf("ReplayResult returned error: %v", err)
	}
	if !reflect.DeepEqual(got, existing) {
		t.Fatalf("ReplayResult = %#v, want %#v", got, existing)
	}
}

func TestStateDuplicateKeyWithDifferentActionConflicts(t *testing.T) {
	_, err := models.ReplayControlResult(models.ControlResult{ActionDigest: "sha256:one"}, "sha256:two")
	if !errors.Is(err, models.ErrIdempotencyConflict) {
		t.Fatalf("ReplayResult error = %v, want ErrIdempotencyConflict", err)
	}
}

func TestStateTrafficControlPermissionsAreSuperAdminOnly(t *testing.T) {
	superAdmin := constants.RolePermissions[constants.RoleSuperAdmin]
	admin := constants.RolePermissions[constants.RoleAdmin]

	for _, permission := range []string{
		constants.PermissionTrafficManage,
		constants.PermissionTrafficImport,
	} {
		if !containsPermission(superAdmin, permission) {
			t.Fatalf("super_admin missing %q", permission)
		}
		if containsPermission(admin, permission) {
			t.Fatalf("admin must not receive %q", permission)
		}
	}
}

func containsPermission(permissions []string, permission string) bool {
	for _, candidate := range permissions {
		if candidate == permission {
			return true
		}
	}
	return false
}
