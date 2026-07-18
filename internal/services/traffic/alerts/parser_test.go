package alerts

import (
	"strings"
	"testing"

	"github.com/Autumn-27/ScopeSentry/internal/models"
	alertsrepo "github.com/Autumn-27/ScopeSentry/internal/repositories/traffic/alerts"
)

func TestParseTransactionHTTP(t *testing.T) {
	record := alertsrepo.TransactionRecord{
		TxID:           7,
		TrafficLogType: 8,
		Content: `{"type":8,"data":[{"method":"POST","host":"example.test","uri":"/login",` +
			`"status_code":"204","req_header":"Content-Type: application/json","req_body":"{\"user\":\"alice\"}",` +
			`"rsp_header":"Content-Length: 0","rsp_body":"","username":"alice"}]}`,
	}

	got := ParseTransaction(record)
	if got.Application != "HTTP" || got.HTTP == nil {
		t.Fatalf("unexpected parsed HTTP transaction: %+v", got)
	}
	if got.HTTP.Method != "POST" || got.HTTP.Host != "example.test" || got.HTTP.URI != "/login" {
		t.Fatalf("unexpected HTTP request fields: %+v", got.HTTP)
	}
	if got.HTTP.StatusCode != "204" || got.HTTP.Username != "alice" {
		t.Fatalf("unexpected HTTP response fields: %+v", got.HTTP)
	}
}

func TestParseTransactionHTTPWithoutResponse(t *testing.T) {
	got := ParseTransaction(alertsrepo.TransactionRecord{
		TrafficLogType: 8,
		Content:        `{"data":{"method":"GET","host":"example.test","uri":"/pending"}}`,
	})
	if got.HTTP == nil || got.HTTP.Method != "GET" {
		t.Fatalf("unexpected HTTP evidence: %+v", got.HTTP)
	}
	if got.HTTP.StatusCode != "" || got.HTTP.ResponseHeaders != "" || got.HTTP.ResponseBody != "" {
		t.Fatalf("missing response should stay empty: %+v", got.HTTP)
	}
}

func TestParseTransactionDNS(t *testing.T) {
	got := ParseTransaction(alertsrepo.TransactionRecord{
		TxID:           11,
		TrafficLogType: 6,
		Content: `{"data":[{"query_domain":"example.test","query_type":"A","resp_code":0,` +
			`"answers":[{"address":"192.0.2.1"},"192.0.2.2","192.0.2.1"]}]}`,
	})
	if got.Application != "DNS" || got.DNS == nil {
		t.Fatalf("unexpected DNS evidence: %+v", got)
	}
	if got.DNS.QueryDomain != "example.test" || got.DNS.QueryType != "A" || got.DNS.ResponseCode != "0" {
		t.Fatalf("unexpected DNS fields: %+v", got.DNS)
	}
	want := []string{"192.0.2.1", "192.0.2.2"}
	if strings.Join(got.DNS.Answers, ",") != strings.Join(want, ",") {
		t.Fatalf("answers were not stably deduplicated: %v", got.DNS.Answers)
	}
}

func TestMergeDNSEvidenceCombinesSplitRequestAndResponse(t *testing.T) {
	primary := ParseTransaction(alertsrepo.TransactionRecord{
		TxID:           20,
		TrafficLogType: 6,
		Content:        `{"data":{"query_domain":"example.test","query_type":"AAAA"}}`,
	})
	candidates := []alertsrepo.TransactionRecord{
		{TxID: 19, TrafficLogType: 6, Content: `{"data":{"answer_ip":["2001:db8::1","2001:db8::1"]}}`},
		{TxID: 30, TrafficLogType: 6, Content: `{"data":{"query_domain":"example.test","resp_code":0,"answer_ip":"2001:db8::2"}}`},
		{TxID: 21, TrafficLogType: 6, Content: `{"data":{"query_domain":"other.test","answer_ip":"192.0.2.99"}}`},
	}

	got := MergeDNSEvidence(primary, candidates)
	if got.Status != models.EvidenceFoundMerged || got.DNS == nil {
		t.Fatalf("unexpected merge status: %+v", got)
	}
	want := []string{"2001:db8::1", "2001:db8::2"}
	if strings.Join(got.DNS.Answers, ",") != strings.Join(want, ",") {
		t.Fatalf("unexpected merged answers: %v", got.DNS.Answers)
	}
	if got.DNS.ResponseCode != "0" {
		t.Fatalf("expected response code from matching candidate: %+v", got.DNS)
	}
}

func TestMergeDNSEvidenceKeepsFoundWhenNothingAdded(t *testing.T) {
	primary := ParseTransaction(alertsrepo.TransactionRecord{
		TxID:           20,
		TrafficLogType: 6,
		Content:        `{"data":{"query_domain":"example.test","answer_ip":"192.0.2.1"}}`,
	})
	got := MergeDNSEvidence(primary, []alertsrepo.TransactionRecord{
		{TxID: 40, TrafficLogType: 6, Content: `{"data":{"query_domain":"other.test","answer_ip":"192.0.2.2"}}`},
	})
	if got.Status != models.EvidenceFound {
		t.Fatalf("unexpected merge status: %s", got.Status)
	}
}

func TestParseTransactionMalformedJSONKeepsBoundedRawSummary(t *testing.T) {
	content := "{not-json" + strings.Repeat("x", maxRawSummaryBytes*2)
	got := ParseTransaction(alertsrepo.TransactionRecord{TrafficLogType: 8, Content: content})
	if got.HTTP != nil || got.DNS != nil {
		t.Fatalf("malformed JSON must not produce structured evidence: %+v", got)
	}
	if len(got.RawSummary) > maxRawSummaryBytes+len(truncationMarker) || !strings.Contains(got.RawSummary, truncationMarker) {
		t.Fatalf("raw summary was not safely truncated: length=%d", len(got.RawSummary))
	}
}

func TestParseTransactionEmptyContent(t *testing.T) {
	got := ParseTransaction(alertsrepo.TransactionRecord{TrafficLogType: 8})
	if got.HTTP != nil || got.DNS != nil || got.RawSummary != "" {
		t.Fatalf("empty transaction should remain empty: %+v", got)
	}
}

func TestParseTransactionTruncatesOversizedBodyAndHeaders(t *testing.T) {
	body := strings.Repeat("b", maxBodySummaryBytes*2)
	header := strings.Repeat("h", maxHeaderSummaryBytes*2)
	content := `{"data":{"method":"POST","req_header":"` + header + `","req_body":"` + body +
		`","rsp_header":"` + header + `","rsp_body":"` + body + `"}}`
	got := ParseTransaction(alertsrepo.TransactionRecord{TrafficLogType: 8, Content: content})
	if got.HTTP == nil {
		t.Fatal("expected HTTP evidence")
	}
	for name, value := range map[string]string{
		"request headers":  got.HTTP.RequestHeaders,
		"request body":     got.HTTP.RequestBody,
		"response headers": got.HTTP.ResponseHeaders,
		"response body":    got.HTTP.ResponseBody,
	} {
		if !strings.Contains(value, truncationMarker) {
			t.Fatalf("%s was not marked as truncated", name)
		}
	}
	if len(got.HTTP.RequestBody) > maxBodySummaryBytes+len(truncationMarker) {
		t.Fatalf("request body exceeded limit: %d", len(got.HTTP.RequestBody))
	}
	if len(got.HTTP.RequestHeaders) > maxHeaderSummaryBytes+len(truncationMarker) {
		t.Fatalf("request headers exceeded limit: %d", len(got.HTTP.RequestHeaders))
	}
}
