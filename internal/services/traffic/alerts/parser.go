package alerts

import (
	"bytes"
	"encoding/json"
	"fmt"
	"strings"
	"unicode/utf8"

	"github.com/Autumn-27/ScopeSentry/internal/models"
	alertsrepo "github.com/Autumn-27/ScopeSentry/internal/repositories/traffic/alerts"
)

const (
	maxHeaderSummaryBytes = 4096
	maxBodySummaryBytes   = 4096
	maxRawSummaryBytes    = 2048
	truncationMarker      = "...[truncated]"
)

type ParsedTransaction struct {
	TransactionID uint64
	Status        models.TrafficEvidenceStatus
	Application   string
	HTTP          *models.TrafficHTTPEvidence
	DNS           *models.TrafficDNSEvidence
	RawSummary    string
}

func ParseTransaction(record alertsrepo.TransactionRecord) ParsedTransaction {
	parsed := ParsedTransaction{
		TransactionID: record.TxID,
		Status:        models.EvidenceNoL7,
		Application:   trafficLogTypeText(record.TrafficLogType),
	}
	content := strings.TrimSpace(record.Content)
	if content == "" {
		return parsed
	}

	decoder := json.NewDecoder(bytes.NewBufferString(content))
	decoder.UseNumber()
	var root map[string]any
	if err := decoder.Decode(&root); err != nil {
		parsed.RawSummary = truncateSummary(content, maxRawSummaryBytes)
		return parsed
	}
	if value, ok := integerValue(root["type"]); ok {
		parsed.Application = trafficLogTypeText(value)
	}

	for _, item := range transactionItems(root) {
		fillHTTP(&parsed, item)
		fillDNS(&parsed, item)
	}
	if parsed.HTTP != nil || parsed.DNS != nil {
		parsed.Status = models.EvidenceFound
	} else {
		parsed.RawSummary = truncateSummary(content, maxRawSummaryBytes)
	}
	return parsed
}

func transactionItems(root map[string]any) []map[string]any {
	raw, ok := root["data"]
	if !ok {
		return []map[string]any{root}
	}
	switch data := raw.(type) {
	case map[string]any:
		return []map[string]any{data}
	case []any:
		items := make([]map[string]any, 0, len(data))
		for _, value := range data {
			if item, ok := value.(map[string]any); ok {
				items = append(items, item)
			}
		}
		return items
	default:
		return nil
	}
}

func fillHTTP(parsed *ParsedTransaction, item map[string]any) {
	method := textValue(item["method"])
	host := textValue(item["host"])
	uri := textValue(item["uri"])
	statusCode := textValue(item["status_code"])
	requestHeaders := summaryValue(item["req_header"], maxHeaderSummaryBytes)
	requestBody := summaryValue(item["req_body"], maxBodySummaryBytes)
	responseHeaders := summaryValue(item["rsp_header"], maxHeaderSummaryBytes)
	responseBody := summaryValue(item["rsp_body"], maxBodySummaryBytes)
	username := textValue(item["username"])
	if method == "" && host == "" && uri == "" && statusCode == "" && requestHeaders == "" &&
		requestBody == "" && responseHeaders == "" && responseBody == "" && username == "" {
		return
	}
	if parsed.HTTP == nil {
		parsed.HTTP = &models.TrafficHTTPEvidence{}
	}
	setIfNotEmpty(&parsed.HTTP.Method, method)
	setIfNotEmpty(&parsed.HTTP.Host, host)
	setIfNotEmpty(&parsed.HTTP.URI, uri)
	setIfNotEmpty(&parsed.HTTP.StatusCode, statusCode)
	setIfNotEmpty(&parsed.HTTP.RequestHeaders, requestHeaders)
	setIfNotEmpty(&parsed.HTTP.RequestBody, requestBody)
	setIfNotEmpty(&parsed.HTTP.ResponseHeaders, responseHeaders)
	setIfNotEmpty(&parsed.HTTP.ResponseBody, responseBody)
	setIfNotEmpty(&parsed.HTTP.Username, username)
}

func fillDNS(parsed *ParsedTransaction, item map[string]any) {
	queryDomain := textValue(item["query_domain"])
	queryType := textValue(item["query_type"])
	responseCode := textValue(item["resp_code"])
	answers := dnsAnswers(item)
	if queryDomain == "" && queryType == "" && responseCode == "" && len(answers) == 0 {
		return
	}
	if parsed.DNS == nil {
		parsed.DNS = &models.TrafficDNSEvidence{}
	}
	setIfNotEmpty(&parsed.DNS.QueryDomain, queryDomain)
	setIfNotEmpty(&parsed.DNS.QueryType, queryType)
	setIfNotEmpty(&parsed.DNS.ResponseCode, responseCode)
	parsed.DNS.Answers = mergeStable(parsed.DNS.Answers, answers)
}

func dnsAnswers(item map[string]any) []string {
	answers := make([]string, 0)
	if raw, ok := item["answers"].([]any); ok {
		for _, value := range raw {
			switch answer := value.(type) {
			case map[string]any:
				answers = appendIfText(answers, textValue(answer["address"]))
			default:
				answers = appendIfText(answers, textValue(answer))
			}
		}
	}
	if len(answers) == 0 {
		switch raw := item["answer_ip"].(type) {
		case []any:
			for _, value := range raw {
				answers = appendIfText(answers, textValue(value))
			}
		default:
			answers = appendIfText(answers, textValue(raw))
		}
	}
	return mergeStable(nil, answers)
}

func trafficLogTypeText(value int) string {
	switch value {
	case 6:
		return "DNS"
	case 4:
		return "SMTP"
	case 5:
		return "TLS"
	case 8:
		return "HTTP"
	case 11:
		return "FTP"
	case 46:
		return "STUN"
	case 3:
		return "UDP"
	case 31:
		return "SSH"
	case 0:
		return ""
	default:
		return fmt.Sprintf("TYPE-%d", value)
	}
}

func textValue(value any) string {
	switch typed := value.(type) {
	case nil:
		return ""
	case string:
		return strings.TrimSpace(typed)
	case json.Number:
		return typed.String()
	case float64, float32, int, int64, uint64, bool:
		return fmt.Sprint(typed)
	default:
		return ""
	}
}

func integerValue(value any) (int, bool) {
	text := textValue(value)
	if text == "" {
		return 0, false
	}
	var number int
	if _, err := fmt.Sscan(text, &number); err != nil {
		return 0, false
	}
	return number, true
}

func summaryValue(value any, limit int) string {
	if value == nil {
		return ""
	}
	if text, ok := value.(string); ok {
		return truncateSummary(text, limit)
	}
	encoded, err := json.Marshal(value)
	if err != nil {
		return ""
	}
	return truncateSummary(string(encoded), limit)
}

func truncateSummary(value string, limit int) string {
	if len(value) <= limit {
		return value
	}
	cut := limit
	for cut > 0 && !utf8.ValidString(value[:cut]) {
		cut--
	}
	return value[:cut] + truncationMarker
}

func setIfNotEmpty(target *string, value string) {
	if value != "" {
		*target = value
	}
}

func appendIfText(values []string, value string) []string {
	if value == "" {
		return values
	}
	return append(values, value)
}

func mergeStable(existing, incoming []string) []string {
	seen := make(map[string]struct{}, len(existing)+len(incoming))
	merged := make([]string, 0, len(existing)+len(incoming))
	for _, values := range [][]string{existing, incoming} {
		for _, value := range values {
			value = strings.TrimSpace(value)
			if value == "" {
				continue
			}
			if _, ok := seen[value]; ok {
				continue
			}
			seen[value] = struct{}{}
			merged = append(merged, value)
		}
	}
	return merged
}
