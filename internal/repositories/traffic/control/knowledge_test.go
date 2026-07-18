package control

import (
	"context"
	"regexp"
	"testing"
	"time"

	"github.com/DATA-DOG/go-sqlmock"
)

func TestKnowledgeRepositoryListsUpdatesAndDeletesPackages(t *testing.T) {
	repository, mock, closeDB := newControlMockRepository(t)
	defer closeDB()
	updatedAt := time.Date(2026, 7, 18, 12, 0, 0, 0, time.UTC)

	mock.ExpectQuery("SELECT id, filename, type, is_open, rule_num, status, updatetime, user_name, `desc` FROM ruleupdate").
		WillReturnRows(sqlmock.NewRows([]string{"id", "filename", "type", "is_open", "rule_num", "status", "updatetime", "user_name", "desc"}).
			AddRow(uint64(1), "pkg.rules", 3, 1, 20, "applied", updatedAt, "operator", "rules"))
	packages, err := repository.ListPackages(context.Background())
	if err != nil || len(packages) != 1 || packages[0].Filename != "pkg.rules" || !packages[0].Enabled {
		t.Fatalf("packages=%#v err=%v", packages, err)
	}

	mock.ExpectExec(regexp.QuoteMeta("UPDATE ruleupdate SET is_open = ?, updatetime = NOW() WHERE id = ?")).
		WithArgs(0, uint64(1)).WillReturnResult(sqlmock.NewResult(0, 1))
	if err := repository.UpdatePackageStatus(context.Background(), 1, false); err != nil {
		t.Fatal(err)
	}

	mock.ExpectExec(regexp.QuoteMeta("DELETE FROM ruleupdate WHERE id = ?")).
		WithArgs(uint64(1)).WillReturnResult(sqlmock.NewResult(0, 1))
	if err := repository.DeletePackage(context.Background(), 1); err != nil {
		t.Fatal(err)
	}
	assertControlExpectations(t, mock)
}

func TestKnowledgeRepositoryUpsertsSuricataRulesTransactionally(t *testing.T) {
	repository, mock, closeDB := newControlMockRepository(t)
	defer closeDB()
	mock.ExpectBegin()
	mock.ExpectExec("UPDATE api_suricata_rule SET source = \\?, gid = \\?, suricata_detail = \\?, status = \\? WHERE sid = \\?").
		WithArgs("upload", uint64(1), "alert dns", 1, uint64(2100010)).
		WillReturnResult(sqlmock.NewResult(0, 0))
	mock.ExpectExec("INSERT INTO api_suricata_rule").
		WithArgs("upload", uint64(2100010), uint64(1), "alert dns", 1).
		WillReturnResult(sqlmock.NewResult(7, 1))
	mock.ExpectExec("UPDATE api_suricata_rule SET source = \\?, gid = \\?, suricata_detail = \\?, status = \\? WHERE sid = \\?").
		WithArgs("upload", uint64(1), "alert http", 0, uint64(2100011)).
		WillReturnResult(sqlmock.NewResult(0, 1))
	mock.ExpectCommit()

	err := repository.UpsertSuricataRules(context.Background(), []SuricataRuleRecord{
		{Source: "upload", SID: 2100010, GID: 1, Detail: "alert dns", Enabled: true},
		{Source: "upload", SID: 2100011, GID: 1, Detail: "alert http", Enabled: false},
	})
	if err != nil {
		t.Fatal(err)
	}
	assertControlExpectations(t, mock)
}

func TestKnowledgeRepositoryInsertsSlIntelBatch(t *testing.T) {
	repository, mock, closeDB := newControlMockRepository(t)
	defer closeDB()
	mock.ExpectExec("(?s)INSERT INTO SlIntel .* VALUES \\(\\?, \\?, \\?, \\?, \\?, \\?, \\?, \\?, \\?, \\?, \\?, \\?\\), \\(\\?, \\?, \\?, \\?, \\?, \\?, \\?, \\?, \\?, \\?, \\?, \\?\\)").
		WithArgs(
			"high", "a.example", "intel-a", "2026-07-18", "domain", "in", "80", "provider", "detail", "90", "source", "T1001",
			"low", "192.0.2.1", "intel-b", "2026-07-18", "ip", "out", "443", "provider", "detail", "50", "source", "T1002",
		).
		WillReturnResult(sqlmock.NewResult(1, 2))

	err := repository.InsertSlIntelBatch(context.Background(), []SlIntelRecord{
		{RiskLevel: "high", ThreatList: "a.example", InfoName: "intel-a", Time: "2026-07-18", InfoType: "domain", InfoDirection: "in", PortList: "80", Provider: "provider", Detail: "detail", Confidence: "90", Source: "source", MitreAttack: "T1001"},
		{RiskLevel: "low", ThreatList: "192.0.2.1", InfoName: "intel-b", Time: "2026-07-18", InfoType: "ip", InfoDirection: "out", PortList: "443", Provider: "provider", Detail: "detail", Confidence: "50", Source: "source", MitreAttack: "T1002"},
	})
	if err != nil {
		t.Fatal(err)
	}
	assertControlExpectations(t, mock)
}

func TestKnowledgeRepositoryCountsInsertsAndRestoresTempRules(t *testing.T) {
	repository, mock, closeDB := newControlMockRepository(t)
	defer closeDB()
	mock.ExpectQuery("SELECT COUNT\\(1\\) FROM temp_rule WHERE is_delete = 0 AND is_open = 1").
		WillReturnRows(sqlmock.NewRows([]string{"count"}).AddRow(99))
	count, err := repository.CountActiveTempRules(context.Background())
	if err != nil || count != 99 {
		t.Fatalf("count=%d err=%v", count, err)
	}

	mock.ExpectExec("INSERT INTO temp_rule").
		WithArgs("a.example", "domain", "443", "temporary").
		WillReturnResult(sqlmock.NewResult(10, 1))
	id, err := repository.InsertTempRule(context.Background(), TempRuleRecord{Info: "a.example", Protocol: "domain", Port: "443", Remark: "temporary"})
	if err != nil || id != 10 {
		t.Fatalf("id=%d err=%v", id, err)
	}

	mock.ExpectExec("UPDATE temp_rule SET is_delete = 0, is_open = 1, upgrade_time = NOW\\(\\) WHERE id = \\? AND is_delete = 1").
		WithArgs(uint64(10)).WillReturnResult(sqlmock.NewResult(0, 1))
	if err := repository.RestoreTempRule(context.Background(), 10); err != nil {
		t.Fatal(err)
	}
	assertControlExpectations(t, mock)
}
