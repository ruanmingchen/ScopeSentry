package whitelist

import (
	"context"
	"database/sql"
	"errors"
	"regexp"
	"testing"
	"time"

	"github.com/Autumn-27/ScopeSentry/internal/models"
	"github.com/DATA-DOG/go-sqlmock"
)

func TestRepositorySearchUsesPaginationAndParameterizedFilters(t *testing.T) {
	repository, mock, closeDB := newMockRepository(t)
	defer closeDB()
	query := models.WhitelistQuery{
		Page: 2, PageSize: 20, Keyword: "example' OR 1=1 --",
		Category: models.WhitelistTargetIntelligence, TargetType: models.WhitelistTargetDomain,
	}

	mock.ExpectQuery("(?s)SELECT COUNT\\(1\\) FROM strategy_white WHERE 1 = 1.*white_type = \\?.*threat_type = \\?.*ip_domain_url LIKE \\?").
		WithArgs(1, "domain", "%example' OR 1=1 --%", "%example' OR 1=1 --%", "%example' OR 1=1 --%").
		WillReturnRows(sqlmock.NewRows([]string{"total"}).AddRow(1))
	mock.ExpectQuery("(?s)SELECT id, ip_domain_url, user_name, create_time, threat_type, update_time, remark, threat_type_sub, white_type.*ORDER BY update_time DESC, id DESC LIMIT \\? OFFSET \\?").
		WithArgs(1, "domain", "%example' OR 1=1 --%", "%example' OR 1=1 --%", "%example' OR 1=1 --%", 20, 20).
		WillReturnRows(sqlmock.NewRows(recordColumns()).AddRow(
			uint64(7), "example.com", "operator", time.Date(2026, 7, 18, 1, 2, 3, 0, time.Local),
			"domain", time.Date(2026, 7, 18, 2, 3, 4, 0, time.Local), "remark", "no", 1,
		))

	rows, total, err := repository.Search(context.Background(), query)
	if err != nil || total != 1 || len(rows) != 1 || rows[0].ID != 7 || rows[0].ThreatTypeSub != "no" {
		t.Fatalf("rows = %#v, total = %d, err = %v", rows, total, err)
	}
	assertExpectations(t, mock)
}

func TestRepositoryFindByIDReturnsNotFound(t *testing.T) {
	repository, mock, closeDB := newMockRepository(t)
	defer closeDB()
	mock.ExpectQuery("FROM strategy_white WHERE id = \\?").WithArgs(uint64(99)).WillReturnError(sql.ErrNoRows)

	_, err := repository.FindByID(context.Background(), 99)
	if !errors.Is(err, ErrNotFound) {
		t.Fatalf("error = %v, want ErrNotFound", err)
	}
	assertExpectations(t, mock)
}

func TestRepositoryFindOverlapsUsesScopeAndExcludesID(t *testing.T) {
	repository, mock, closeDB := newMockRepository(t)
	defer closeDB()
	excludeID := uint64(12)
	mock.ExpectQuery("(?s)FROM strategy_white WHERE white_type = \\? AND threat_type = \\? AND id <> \\? ORDER BY id").
		WithArgs(1, "ip", excludeID).
		WillReturnRows(sqlmock.NewRows(recordColumns()).AddRow(
			uint64(13), "192.0.2.0/24", nil, nil, "ip", nil, nil, "dst", 1,
		))

	rows, err := repository.FindOverlaps(context.Background(), NormalizedTarget{WhiteType: 1, ThreatType: "ip"}, &excludeID)
	if err != nil || len(rows) != 1 || rows[0].Value != "192.0.2.0/24" {
		t.Fatalf("rows = %#v, err = %v", rows, err)
	}
	assertExpectations(t, mock)
}

func TestRepositoryCRUDUsesExplicitIDAndAffectedRowChecks(t *testing.T) {
	repository, mock, closeDB := newMockRepository(t)
	defer closeDB()
	record := Record{Value: "192.0.2.1", UserName: "operator", ThreatType: "ip", Remark: "remark", ThreatTypeSub: "dst", WhiteType: 1}

	mock.ExpectExec("INSERT INTO strategy_white").
		WithArgs(record.Value, record.UserName, record.ThreatType, record.Remark, record.ThreatTypeSub, record.WhiteType).
		WillReturnResult(sqlmock.NewResult(41, 1))
	id, err := repository.Create(context.Background(), record)
	if err != nil || id != 41 {
		t.Fatalf("id = %d, err = %v", id, err)
	}

	mock.ExpectExec("UPDATE strategy_white SET").
		WithArgs(record.Value, record.UserName, record.ThreatType, record.Remark, record.ThreatTypeSub, record.WhiteType, uint64(41)).
		WillReturnResult(sqlmock.NewResult(0, 1))
	if err := repository.Update(context.Background(), 41, record); err != nil {
		t.Fatal(err)
	}

	mock.ExpectExec(regexp.QuoteMeta("DELETE FROM strategy_white WHERE id = ?")).
		WithArgs(uint64(41)).WillReturnResult(sqlmock.NewResult(0, 0))
	if err := repository.Delete(context.Background(), 41); !errors.Is(err, ErrWriteConflict) {
		t.Fatalf("delete error = %v, want ErrWriteConflict", err)
	}
	assertExpectations(t, mock)
}

func TestRepositoryPublishUsesFixedExistingInfoType(t *testing.T) {
	repository, mock, closeDB := newMockRepository(t)
	defer closeDB()

	mock.ExpectQuery("SELECT id FROM cp_to_engine_conf WHERE infoType = \\? ORDER BY id LIMIT 1").
		WithArgs(PublishGlobalWhiteList).
		WillReturnRows(sqlmock.NewRows([]string{"id"}).AddRow(uint64(5)))
	mock.ExpectExec(regexp.QuoteMeta("UPDATE cp_to_engine_conf SET update_time = UNIX_TIMESTAMP() WHERE id = ? AND infoType = ?")).
		WithArgs(uint64(5), PublishGlobalWhiteList).
		WillReturnResult(sqlmock.NewResult(0, 1))

	if err := repository.Publish(context.Background(), PublishRecord{InfoType: PublishGlobalWhiteList}); err != nil {
		t.Fatal(err)
	}
	assertExpectations(t, mock)
}

func TestRepositoryPublishRejectsUnknownInfoType(t *testing.T) {
	repository, _, closeDB := newMockRepository(t)
	defer closeDB()
	if err := repository.Publish(context.Background(), PublishRecord{InfoType: "../../other"}); !errors.Is(err, ErrUnsupportedPublishType) {
		t.Fatalf("error = %v, want ErrUnsupportedPublishType", err)
	}
}

func TestRepositoryAuditUsesExistingAuditColumns(t *testing.T) {
	repository, mock, closeDB := newMockRepository(t)
	defer closeDB()
	record := AuditRecord{UserName: "operator", Operation: "白名单新增", Content: "新增记录", Status: "成功"}
	mock.ExpectExec("INSERT INTO audit").WithArgs(record.UserName, record.Operation, record.Content, record.Status).
		WillReturnResult(sqlmock.NewResult(8, 1))

	if err := repository.Audit(context.Background(), record); err != nil {
		t.Fatal(err)
	}
	assertExpectations(t, mock)
}

func TestRepositoryTransactionRollsBackCRUDWhenAuditFails(t *testing.T) {
	repository, mock, closeDB := newMockRepository(t)
	defer closeDB()
	databaseErr := errors.New("audit unavailable")
	mock.ExpectBegin()
	mock.ExpectExec("INSERT INTO strategy_white").WillReturnResult(sqlmock.NewResult(1, 1))
	mock.ExpectExec("INSERT INTO audit").WillReturnError(databaseErr)
	mock.ExpectRollback()

	err := repository.WithTransaction(context.Background(), func(transaction Repository) error {
		if _, err := transaction.Create(context.Background(), Record{Value: "192.0.2.1"}); err != nil {
			return err
		}
		return transaction.Audit(context.Background(), AuditRecord{UserName: "operator"})
	})
	if !errors.Is(err, databaseErr) {
		t.Fatalf("error = %v, want audit error", err)
	}
	assertExpectations(t, mock)
}

func newMockRepository(t *testing.T) (*SQLRepository, sqlmock.Sqlmock, func()) {
	t.Helper()
	database, mock, err := sqlmock.New()
	if err != nil {
		t.Fatal(err)
	}
	return New(database), mock, func() { _ = database.Close() }
}

func recordColumns() []string {
	return []string{"id", "ip_domain_url", "user_name", "create_time", "threat_type", "update_time", "remark", "threat_type_sub", "white_type"}
}

func assertExpectations(t *testing.T, mock sqlmock.Sqlmock) {
	t.Helper()
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Fatal(err)
	}
}
