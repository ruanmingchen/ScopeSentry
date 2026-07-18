package alerts

import (
	"strings"

	"github.com/Autumn-27/ScopeSentry/internal/models"
	alertsrepo "github.com/Autumn-27/ScopeSentry/internal/repositories/traffic/alerts"
)

func MergeDNSEvidence(primary ParsedTransaction, candidates []alertsrepo.TransactionRecord) ParsedTransaction {
	if primary.DNS == nil || strings.TrimSpace(primary.DNS.QueryDomain) == "" {
		return primary
	}

	merged := primary
	dns := *primary.DNS
	dns.Answers = append([]string(nil), primary.DNS.Answers...)
	merged.DNS = &dns
	changed := false
	for _, candidateRecord := range candidates {
		candidate := ParseTransaction(candidateRecord)
		if candidate.DNS == nil || !matchesDNSCandidate(primary, candidate) {
			continue
		}
		before := len(merged.DNS.Answers)
		merged.DNS.Answers = mergeStable(merged.DNS.Answers, candidate.DNS.Answers)
		if len(merged.DNS.Answers) > before {
			changed = true
		}
		if merged.DNS.QueryType == "" && candidate.DNS.QueryType != "" {
			merged.DNS.QueryType = candidate.DNS.QueryType
			changed = true
		}
		if merged.DNS.ResponseCode == "" && candidate.DNS.ResponseCode != "" {
			merged.DNS.ResponseCode = candidate.DNS.ResponseCode
			changed = true
		}
	}
	if changed {
		merged.Status = models.EvidenceFoundMerged
	}
	return merged
}

func matchesDNSCandidate(primary, candidate ParsedTransaction) bool {
	candidateDomain := strings.TrimSpace(candidate.DNS.QueryDomain)
	if candidateDomain != "" {
		return strings.EqualFold(primary.DNS.QueryDomain, candidateDomain)
	}
	return adjacentTransactionID(primary.TransactionID, candidate.TransactionID)
}

func adjacentTransactionID(left, right uint64) bool {
	if left == 0 || right == 0 {
		return false
	}
	if left > right {
		return left-right <= 1
	}
	return right-left <= 1
}

func (parsed ParsedTransaction) TrafficEvidence() models.TrafficEvidence {
	return models.TrafficEvidence{
		Status:      parsed.Status,
		Application: parsed.Application,
		HTTP:        parsed.HTTP,
		DNS:         parsed.DNS,
		RawSummary:  parsed.RawSummary,
	}
}
