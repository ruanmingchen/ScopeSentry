package control

import (
	"context"
	"database/sql"
	"errors"
	"regexp"
	"testing"

	"github.com/DATA-DOG/go-sqlmock"
)

func TestRepositoryListProtocolsAndParameterizedUpdate(t *testing.T) {
	repository, mock, closeDB := newControlMockRepository(t)
	defer closeDB()

	mock.ExpectQuery(regexp.QuoteMeta("SELECT id, `index`, name, status FROM agreement_config ORDER BY `index`, id")).
		WillReturnRows(sqlmock.NewRows([]string{"id", "index", "name", "status"}).
			AddRow(uint64(1), 10, "http", 1))
	protocols, err := repository.ListProtocols(context.Background())
	if err != nil || len(protocols) != 1 || protocols[0].Name != "http" || !protocols[0].Enabled {
		t.Fatalf("protocols = %#v, err = %v", protocols, err)
	}

	mock.ExpectExec(regexp.QuoteMeta("UPDATE agreement_config SET status = ? WHERE name = ?")).
		WithArgs(0, "http' OR 1=1 --").
		WillReturnResult(sqlmock.NewResult(0, 1))
	if err := repository.UpdateProtocolStatus(context.Background(), "http' OR 1=1 --", false); err != nil {
		t.Fatalf("UpdateProtocolStatus returned error: %v", err)
	}
	assertControlExpectations(t, mock)
}

func TestRepositoryUpdateProtocolStatusRequiresOneRow(t *testing.T) {
	repository, mock, closeDB := newControlMockRepository(t)
	defer closeDB()
	mock.ExpectExec("UPDATE agreement_config").WithArgs(1, "missing").WillReturnResult(sqlmock.NewResult(0, 0))

	err := repository.UpdateProtocolStatus(context.Background(), "missing", true)
	if !errors.Is(err, ErrWriteConflict) {
		t.Fatalf("error = %v, want ErrWriteConflict", err)
	}
	assertControlExpectations(t, mock)
}

func TestRepositoryListEngines(t *testing.T) {
	repository, mock, closeDB := newControlMockRepository(t)
	defer closeDB()

	mock.ExpectQuery("SELECT status FROM self_response_policy").
		WithArgs("accused_default_blocking_policy").
		WillReturnRows(sqlmock.NewRows([]string{"status"}).AddRow(1))
	mock.ExpectQuery("SELECT ru\\.type, ru\\.is_open FROM ruleupdate ru").
		WithArgs(1, 3).
		WillReturnRows(sqlmock.NewRows([]string{"type", "is_open"}).AddRow(1, 1).AddRow(3, 0))
	mock.ExpectQuery("SELECT name, status FROM global_config").
		WithArgs("css_injection", "foreign_ip", "js_injection").
		WillReturnRows(sqlmock.NewRows([]string{"name", "status"}).
			AddRow("css_injection", 1).
			AddRow("foreign_ip", 0).
			AddRow("js_injection", 1))

	engines, err := repository.ListEngines(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if len(engines) != 6 {
		t.Fatalf("engine count = %d, want 6: %#v", len(engines), engines)
	}
	if engines[0].ID != "block-engine" || !engines[0].Enabled || engines[1].Writable {
		t.Fatalf("unexpected engine mapping: %#v", engines)
	}
	assertControlExpectations(t, mock)
}

func TestRepositoryUpdateEngineStatusUsesFixedBinding(t *testing.T) {
	repository, mock, closeDB := newControlMockRepository(t)
	defer closeDB()
	mock.ExpectExec(regexp.QuoteMeta("UPDATE global_config SET status = ? WHERE name = ?")).
		WithArgs(1, "js_injection").
		WillReturnResult(sqlmock.NewResult(0, 1))

	if err := repository.UpdateEngineStatus(context.Background(), "js-injection-engine", true); err != nil {
		t.Fatal(err)
	}
	assertControlExpectations(t, mock)
}

func TestRepositoryUpdateEngineStatusRejectsUnknownBinding(t *testing.T) {
	repository, _, closeDB := newControlMockRepository(t)
	defer closeDB()
	if err := repository.UpdateEngineStatus(context.Background(), "../../other", true); !errors.Is(err, ErrUnsupportedEngine) {
		t.Fatalf("error = %v, want ErrUnsupportedEngine", err)
	}
}

func TestRepositorySearchAndFindRulesUseParameterizedSIDAndKeyword(t *testing.T) {
	repository, mock, closeDB := newControlMockRepository(t)
	defer closeDB()
	enabled := true

	mock.ExpectQuery("(?s)SELECT COUNT\\(1\\) FROM api_suricata_rule WHERE 1 = 1.*status = \\?.*CAST\\(sid AS CHAR\\) LIKE \\?").
		WithArgs(1, "%dns%", "%dns%", "%dns%").
		WillReturnRows(sqlmock.NewRows([]string{"total"}).AddRow(1))
	mock.ExpectQuery("(?s)SELECT id, source, sid, gid, suricata_detail, status FROM api_suricata_rule WHERE 1 = 1.*ORDER BY sid, id LIMIT \\? OFFSET \\?").
		WithArgs(1, "%dns%", "%dns%", "%dns%", 20, 0).
		WillReturnRows(sqlmock.NewRows([]string{"id", "source", "sid", "gid", "detail", "status"}).
			AddRow(uint64(7), "custom", uint64(2100010), uint64(1), "alert dns", 1))

	rules, total, err := repository.SearchRules(context.Background(), RuleQuery{PageSize: 20, Keyword: "dns", Enabled: &enabled})
	if err != nil || total != 1 || len(rules) != 1 || rules[0].SID != 2100010 {
		t.Fatalf("rules = %#v, total = %d, err = %v", rules, total, err)
	}

	mock.ExpectQuery("(?s)SELECT id, source, sid, gid, suricata_detail, status FROM api_suricata_rule WHERE sid = \\? ORDER BY id LIMIT 1").
		WithArgs(uint64(2100010)).
		WillReturnRows(sqlmock.NewRows([]string{"id", "source", "sid", "gid", "detail", "status"}).
			AddRow(uint64(7), "custom", uint64(2100010), uint64(1), "alert dns", 1))
	rule, err := repository.FindRule(context.Background(), 2100010)
	if err != nil || rule.SID != 2100010 {
		t.Fatalf("rule = %#v, err = %v", rule, err)
	}
	assertControlExpectations(t, mock)
}

func TestRepositoryFindRuleReturnsNotFound(t *testing.T) {
	repository, mock, closeDB := newControlMockRepository(t)
	defer closeDB()
	mock.ExpectQuery("FROM api_suricata_rule WHERE sid = \\?").WithArgs(uint64(99)).WillReturnError(sql.ErrNoRows)

	_, err := repository.FindRule(context.Background(), 99)
	if !errors.Is(err, ErrNotFound) {
		t.Fatalf("error = %v, want ErrNotFound", err)
	}
	assertControlExpectations(t, mock)
}

func TestRepositoryUpdateRuleStatusRequiresOneRow(t *testing.T) {
	repository, mock, closeDB := newControlMockRepository(t)
	defer closeDB()
	mock.ExpectExec(regexp.QuoteMeta("UPDATE api_suricata_rule SET status = ? WHERE sid = ?")).
		WithArgs(0, uint64(2100010)).WillReturnResult(sqlmock.NewResult(0, 0))

	err := repository.UpdateRuleStatus(context.Background(), 2100010, false)
	if !errors.Is(err, ErrWriteConflict) {
		t.Fatalf("error = %v, want ErrWriteConflict", err)
	}
	assertControlExpectations(t, mock)
}

func TestRepositoryPublishConfigRequiresOneExistingRow(t *testing.T) {
	repository, mock, closeDB := newControlMockRepository(t)
	defer closeDB()
	mock.ExpectExec(regexp.QuoteMeta("UPDATE cp_to_engine_conf SET update_time = UNIX_TIMESTAMP() WHERE infoType = ?")).
		WithArgs("ips_snort").WillReturnResult(sqlmock.NewResult(0, 1))

	if err := repository.PublishConfig(context.Background(), "ips_snort", []byte(`{"enabled":true}`)); err != nil {
		t.Fatal(err)
	}
	assertControlExpectations(t, mock)
}

func TestRepositoryPublishConfigReturnsDatabaseError(t *testing.T) {
	repository, mock, closeDB := newControlMockRepository(t)
	defer closeDB()
	databaseErr := errors.New("publish unavailable")
	mock.ExpectExec("UPDATE cp_to_engine_conf").WithArgs("rules_open").WillReturnError(databaseErr)

	err := repository.PublishConfig(context.Background(), "rules_open", []byte(`{}`))
	if !errors.Is(err, databaseErr) {
		t.Fatalf("error = %v, want database error", err)
	}
	assertControlExpectations(t, mock)
}

func TestRepositoryInsertAuditReturnsDatabaseError(t *testing.T) {
	repository, mock, closeDB := newControlMockRepository(t)
	defer closeDB()
	databaseErr := errors.New("audit unavailable")
	mock.ExpectExec("INSERT INTO audit").
		WithArgs("operator", "流量规则启停", "SID 2100010", "失败").
		WillReturnError(databaseErr)

	err := repository.InsertAudit(context.Background(), AuditRecord{
		UserName: "operator", Operation: "流量规则启停", Content: "SID 2100010", Status: "失败",
	})
	if !errors.Is(err, databaseErr) {
		t.Fatalf("error = %v, want database error", err)
	}
	assertControlExpectations(t, mock)
}

func newControlMockRepository(t *testing.T) (*SQLRepository, sqlmock.Sqlmock, func()) {
	t.Helper()
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatal(err)
	}
	return New(db), mock, func() { _ = db.Close() }
}

func assertControlExpectations(t *testing.T, mock sqlmock.Sqlmock) {
	t.Helper()
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Fatal(err)
	}
}
