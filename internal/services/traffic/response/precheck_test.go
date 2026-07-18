package response

import (
	"context"
	"errors"
	"math"
	"net/netip"
	"testing"

	"github.com/Autumn-27/ScopeSentry/internal/models"
	responserepo "github.com/Autumn-27/ScopeSentry/internal/repositories/traffic/response"
)

func TestPrecheckEngineBlockSID(t *testing.T) {
	sid, err := EngineBlockSID(23)
	if err != nil || sid != 1100000023 {
		t.Fatalf("sid = %d, err = %v", sid, err)
	}
}

func TestPrecheckEngineBlockSIDRejectsOverflow(t *testing.T) {
	if _, err := EngineBlockSID(uint64(math.MaxUint32) - engineBlockSIDBase + 1); !errors.Is(err, ErrSIDOverflow) {
		t.Fatalf("error = %v, want ErrSIDOverflow", err)
	}
}

func TestPrecheckRejectsExistingActiveBlock(t *testing.T) {
	repository := &precheckRepository{record: &models.BlockRecord{ID: 7, Active: true}}
	matcher := &precheckWhitelistMatcher{}
	checker := NewPrechecker(repository, matcher)

	err := checker.PrecheckBlock(context.Background(), netip.MustParseAddr("192.0.2.1"))
	if !errors.Is(err, ErrAlreadyBlocked) || matcher.calls != 0 {
		t.Fatalf("error = %v, matcher calls = %d", err, matcher.calls)
	}
}

func TestPrecheckRejectsInternalAssetWhitelist(t *testing.T) {
	repository := &precheckRepository{err: responserepo.ErrNotFound}
	matcher := &precheckWhitelistMatcher{matchedCategory: models.WhitelistInternalAssetIP}
	checker := NewPrechecker(repository, matcher)

	err := checker.PrecheckBlock(context.Background(), netip.MustParseAddr("192.0.2.1"))
	if !errors.Is(err, ErrResponseWhitelistConflict) {
		t.Fatalf("error = %v, want ErrResponseWhitelistConflict", err)
	}
	assertProtectedCategories(t, matcher.categories)
}

func TestPrecheckRejectsMonitoredRangeWhitelist(t *testing.T) {
	repository := &precheckRepository{err: responserepo.ErrNotFound}
	matcher := &precheckWhitelistMatcher{matchedCategory: models.WhitelistMonitoredIPRange}
	checker := NewPrechecker(repository, matcher)

	err := checker.PrecheckBlock(context.Background(), netip.MustParseAddr("192.0.2.1"))
	if !errors.Is(err, ErrResponseWhitelistConflict) {
		t.Fatalf("error = %v, want ErrResponseWhitelistConflict", err)
	}
}

func TestPrecheckAllowsTargetWithoutConflict(t *testing.T) {
	repository := &precheckRepository{err: responserepo.ErrNotFound}
	matcher := &precheckWhitelistMatcher{}
	checker := NewPrechecker(repository, matcher)

	if err := checker.PrecheckBlock(context.Background(), netip.MustParseAddr("192.0.2.1")); err != nil {
		t.Fatalf("PrecheckBlock returned error: %v", err)
	}
}

func TestPrecheckPropagatesLookupFailureWithoutAllowingExecution(t *testing.T) {
	repository := &precheckRepository{err: errors.New("database unavailable")}
	checker := NewPrechecker(repository, &precheckWhitelistMatcher{})
	if err := checker.PrecheckBlock(context.Background(), netip.MustParseAddr("192.0.2.1")); !errors.Is(err, ErrPrecheckUnavailable) {
		t.Fatalf("error = %v, want ErrPrecheckUnavailable", err)
	}
}

type precheckRepository struct {
	record *models.BlockRecord
	err    error
}

func (repository *precheckRepository) FindActiveByIP(context.Context, netip.Addr) (*models.BlockRecord, error) {
	return repository.record, repository.err
}

type precheckWhitelistMatcher struct {
	matchedCategory models.WhitelistCategory
	err             error
	calls           int
	categories      []models.WhitelistCategory
}

func (matcher *precheckWhitelistMatcher) MatchesIP(
	_ context.Context,
	_ netip.Addr,
	categories ...models.WhitelistCategory,
) (bool, error) {
	matcher.calls++
	matcher.categories = append([]models.WhitelistCategory(nil), categories...)
	if matcher.err != nil {
		return false, matcher.err
	}
	for _, category := range categories {
		if category == matcher.matchedCategory {
			return true, nil
		}
	}
	return false, nil
}

func assertProtectedCategories(t *testing.T, categories []models.WhitelistCategory) {
	t.Helper()
	if len(categories) != 2 || categories[0] != models.WhitelistInternalAssetIP || categories[1] != models.WhitelistMonitoredIPRange {
		t.Fatalf("categories = %#v", categories)
	}
}
