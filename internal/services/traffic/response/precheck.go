package response

import (
	"context"
	"errors"
	"fmt"
	"math"
	"net/netip"

	"github.com/Autumn-27/ScopeSentry/internal/models"
	responserepo "github.com/Autumn-27/ScopeSentry/internal/repositories/traffic/response"
)

const engineBlockSIDBase uint64 = 1100000000

var (
	ErrSIDOverflow               = errors.New("traffic response SID exceeds block_host capacity")
	ErrAlreadyBlocked            = errors.New("traffic response target is already blocked")
	ErrResponseWhitelistConflict = errors.New("traffic response target conflicts with a protected whitelist")
	ErrPrecheckUnavailable       = errors.New("traffic response precheck unavailable")
	ErrUnsupportedTarget         = errors.New("traffic response supports IPv4 targets only")
)

type activeBlockLookup interface {
	FindActiveByIP(context.Context, netip.Addr) (*models.BlockRecord, error)
}

type whitelistMatcher interface {
	MatchesIP(context.Context, netip.Addr, ...models.WhitelistCategory) (bool, error)
}

type Prechecker struct {
	repository activeBlockLookup
	whitelist  whitelistMatcher
}

func NewPrechecker(repository activeBlockLookup, whitelist whitelistMatcher) *Prechecker {
	return &Prechecker{repository: repository, whitelist: whitelist}
}

// EngineBlockSID centralizes the legacy cplane-compatible SID formula and
// enforces the existing unsigned INT column limit.
func EngineBlockSID(recordID uint64) (uint64, error) {
	if recordID > uint64(math.MaxUint32)-engineBlockSIDBase {
		return 0, ErrSIDOverflow
	}
	return recordID + engineBlockSIDBase, nil
}

// PrecheckBlock rejects duplicate and protected targets before any write or
// engine execution occurs.
func (checker *Prechecker) PrecheckBlock(ctx context.Context, ip netip.Addr) error {
	if !ip.IsValid() || !ip.Is4() {
		return ErrUnsupportedTarget
	}
	if checker == nil || checker.repository == nil || checker.whitelist == nil {
		return ErrPrecheckUnavailable
	}
	record, err := checker.repository.FindActiveByIP(ctx, ip)
	switch {
	case err == nil && record != nil:
		return ErrAlreadyBlocked
	case err == nil:
	case errors.Is(err, responserepo.ErrNotFound):
	default:
		return fmt.Errorf("%w: active block lookup", ErrPrecheckUnavailable)
	}
	matched, err := checker.whitelist.MatchesIP(
		ctx,
		ip,
		models.WhitelistInternalAssetIP,
		models.WhitelistMonitoredIPRange,
	)
	if err != nil {
		return fmt.Errorf("%w: whitelist lookup", ErrPrecheckUnavailable)
	}
	if matched {
		return ErrResponseWhitelistConflict
	}
	return nil
}
