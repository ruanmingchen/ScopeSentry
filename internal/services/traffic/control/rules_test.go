package control

import (
	"context"
	"testing"

	"github.com/Autumn-27/ScopeSentry/internal/models"
	"github.com/Autumn-27/ScopeSentry/internal/platform/trafficengine"
	controlrepo "github.com/Autumn-27/ScopeSentry/internal/repositories/traffic/control"
)

func TestRuleQueryAndFind(t *testing.T) {
	enabled := true
	repository := &fakeControlRepository{
		rules: []controlrepo.RuleRecord{{ID: 1, SID: 2100010, Detail: `alert dns (msg:"DNS alert"; priority:1;)`, Enabled: true}},
		rule:  &controlrepo.RuleRecord{ID: 1, SID: 2100010, Detail: `alert dns (msg:"DNS alert"; priority:1;)`, Enabled: true},
		total: 1,
	}
	service := NewRuleService(repository, &fakeRPCClient{}, NewIdempotency(&memoryIdempotencyStore{}))

	page, err := service.SearchRules(context.Background(), models.TrafficRuleSearchRequest{Page: 1, PageSize: 20, Keyword: "dns", Enabled: &enabled})
	if err != nil || page.Total != 1 || len(page.Rows) != 1 || page.Rows[0].Name != "DNS alert" || page.Rows[0].RiskLevel != "HIGH" {
		t.Fatalf("page=%#v err=%v", page, err)
	}
	rule, err := service.GetRule(context.Background(), 2100010)
	if err != nil || rule.SID != 2100010 {
		t.Fatalf("rule=%#v err=%v", rule, err)
	}
}

func TestRuleStatusAppliesThroughSuricataRPC(t *testing.T) {
	repository := &fakeControlRepository{}
	rpc := &fakeRPCClient{result: trafficengine.Result{Code: 200}}
	service := NewRuleService(repository, rpc, NewIdempotency(&memoryIdempotencyStore{}))

	result, err := service.UpdateRule(context.Background(), "operator", 2100010, statusRequest("request-1", "key-1", false))
	if err != nil {
		t.Fatal(err)
	}
	if result.ApplyStatus != models.ApplyApplied || result.AppliedStatus != "disabled" {
		t.Fatalf("result = %#v", result)
	}
	if repository.ruleUpdates != 1 || repository.publishCalls != 1 || rpc.path != trafficengine.PathSuricataRule {
		t.Fatalf("repo=%#v rpc.path=%q", repository, rpc.path)
	}
}
