package response

import (
	"context"
	"database/sql"
	"errors"
	"net/netip"
	"regexp"
	"testing"
	"time"

	"github.com/Autumn-27/ScopeSentry/internal/models"
	"github.com/DATA-DOG/go-sqlmock"
)

func TestRepositorySearchAllActiveAndHistoryWithPagination(t *testing.T) {
	for _, test := range []struct {
		name       string
		active     *bool
		statusArg  any
		wantActive bool
	}{
		{name: "all", active: nil, statusArg: nil, wantActive: true},
		{name: "active", active: boolPointer(true), statusArg: 1, wantActive: true},
		{name: "history", active: boolPointer(false), statusArg: 0, wantActive: false},
	} {
		t.Run(test.name, func(t *testing.T) {
			repository, mock, closeDB := newResponseMockRepository(t)
			defer closeDB()
			query := models.BlockQuery{Page: 2, PageSize: 25, Active: test.active}
			countPattern := regexp.QuoteMeta("SELECT COUNT(1) FROM block_host WHERE 1 = 1")
			selectPattern := "(?s)SELECT .* FROM block_host WHERE 1 = 1.*ORDER BY block_start_time DESC, id DESC LIMIT \\? OFFSET \\?"
			if test.active != nil {
				countPattern += regexp.QuoteMeta(" AND status = ?")
				selectPattern = "(?s)SELECT .* FROM block_host WHERE 1 = 1 AND status = \\?.*ORDER BY block_start_time DESC, id DESC LIMIT \\? OFFSET \\?"
				mock.ExpectQuery(countPattern).WithArgs(test.statusArg).
					WillReturnRows(sqlmock.NewRows([]string{"total"}).AddRow(1))
				mock.ExpectQuery(selectPattern).WithArgs(test.statusArg, 25, 25).
					WillReturnRows(blockRows(test.wantActive))
			} else {
				mock.ExpectQuery(countPattern).
					WillReturnRows(sqlmock.NewRows([]string{"total"}).AddRow(1))
				mock.ExpectQuery(selectPattern).WithArgs(25, 25).
					WillReturnRows(blockRows(test.wantActive))
			}

			rows, total, err := repository.Search(context.Background(), query)
			if err != nil || total != 1 || len(rows) != 1 || rows[0].Active != test.wantActive {
				t.Fatalf("rows = %#v, total = %d, err = %v", rows, total, err)
			}
			assertResponseExpectations(t, mock)
		})
	}
}

func TestRepositorySearchUsesParameterizedIPv4Filter(t *testing.T) {
	repository, mock, closeDB := newResponseMockRepository(t)
	defer closeDB()
	mock.ExpectQuery("SELECT COUNT\\(1\\) FROM block_host WHERE 1 = 1 AND src_ip = \\?").
		WithArgs(uint64(3221225985)).WillReturnRows(sqlmock.NewRows([]string{"total"}).AddRow(0))

	rows, total, err := repository.Search(context.Background(), models.BlockQuery{IP: "192.0.2.1"})
	if err != nil || total != 0 || len(rows) != 0 {
		t.Fatalf("rows = %#v, total = %d, err = %v", rows, total, err)
	}
	assertResponseExpectations(t, mock)
}

func TestRepositoryFindByIDAndActiveByIP(t *testing.T) {
	repository, mock, closeDB := newResponseMockRepository(t)
	defer closeDB()
	mock.ExpectQuery("FROM block_host WHERE id = \\? LIMIT 1").WithArgs(uint64(7)).WillReturnRows(blockRows(true))
	record, err := repository.FindByID(context.Background(), 7)
	if err != nil || record.ID != 7 || record.IP != "192.0.2.1" || !record.Active {
		t.Fatalf("record = %#v, err = %v", record, err)
	}

	mock.ExpectQuery("FROM block_host WHERE src_ip = \\? AND status = 1 LIMIT 1").
		WithArgs(uint64(3221225985)).WillReturnRows(blockRows(true))
	record, err = repository.FindActiveByIP(context.Background(), netip.MustParseAddr("192.0.2.1"))
	if err != nil || record.ID != 7 {
		t.Fatalf("record = %#v, err = %v", record, err)
	}
	assertResponseExpectations(t, mock)
}

func TestRepositoryFindReturnsNotFound(t *testing.T) {
	repository, mock, closeDB := newResponseMockRepository(t)
	defer closeDB()
	mock.ExpectQuery("FROM block_host WHERE id = \\? LIMIT 1").WithArgs(uint64(99)).WillReturnError(sql.ErrNoRows)
	if _, err := repository.FindByID(context.Background(), 99); !errors.Is(err, ErrNotFound) {
		t.Fatalf("error = %v, want ErrNotFound", err)
	}
	assertResponseExpectations(t, mock)
}

func TestRepositoryInsertBlockUsesExistingColumns(t *testing.T) {
	repository, mock, closeDB := newResponseMockRepository(t)
	defer closeDB()
	startedAt := time.Date(2026, 7, 18, 12, 0, 0, 0, time.Local)
	record := models.BlockRecord{
		IP: "192.0.2.1", SourcePort: 443, SourceLocation: "test", DestinationRange: "any",
		HostIPBlockType: "any", DestinationPort: "0", PolicyName: "manual response",
		ScheduleID: "0", AlertID: 42, Operator: "operator", StartedAt: startedAt, Active: true,
	}
	mock.ExpectExec("INSERT INTO block_host").WithArgs(
		uint64(3221225985), uint16(443), "test", "any", "any", "0", "manual response",
		startedAt, epochTime(), "0", uint64(42), "operator", uint64(0), 1,
	).WillReturnResult(sqlmock.NewResult(23, 1))

	id, err := repository.InsertBlock(context.Background(), record)
	if err != nil || id != 23 {
		t.Fatalf("id = %d, err = %v", id, err)
	}
	assertResponseExpectations(t, mock)
}

func TestRepositorySetSIDAndMarkUnblockedRequireActiveCurrentRow(t *testing.T) {
	repository, mock, closeDB := newResponseMockRepository(t)
	defer closeDB()
	mock.ExpectExec(regexp.QuoteMeta("UPDATE block_host SET sid = ? WHERE id = ? AND status = 1 AND sid = 0")).
		WithArgs(uint64(1100000023), uint64(23)).WillReturnResult(sqlmock.NewResult(0, 1))
	if err := repository.SetSID(context.Background(), 23, 1100000023); err != nil {
		t.Fatal(err)
	}

	endedAt := time.Date(2026, 7, 18, 13, 0, 0, 0, time.Local)
	mock.ExpectExec(regexp.QuoteMeta("UPDATE block_host SET status = 0, block_end_time = ? WHERE id = ? AND status = 1")).
		WithArgs(endedAt, uint64(23)).WillReturnResult(sqlmock.NewResult(0, 0))
	if err := repository.MarkUnblocked(context.Background(), 23, endedAt); !errors.Is(err, ErrWriteConflict) {
		t.Fatalf("error = %v, want ErrWriteConflict", err)
	}
	assertResponseExpectations(t, mock)
}

func TestRepositoryRejectsIPv6ForExistingBlockHostSchema(t *testing.T) {
	repository, _, closeDB := newResponseMockRepository(t)
	defer closeDB()
	if _, err := repository.FindActiveByIP(context.Background(), netip.MustParseAddr("2001:db8::1")); !errors.Is(err, ErrUnsupportedIP) {
		t.Fatalf("error = %v, want ErrUnsupportedIP", err)
	}
}

func TestRepositoryInsertAuditUsesExistingAuditColumns(t *testing.T) {
	repository, mock, closeDB := newResponseMockRepository(t)
	defer closeDB()
	record := AuditRecord{UserName: "operator", Operation: "封禁主机", Content: "block id=23", Status: "成功"}
	mock.ExpectExec("INSERT INTO audit").WithArgs(record.UserName, record.Operation, record.Content, record.Status).
		WillReturnResult(sqlmock.NewResult(1, 1))
	if err := repository.InsertAudit(context.Background(), record); err != nil {
		t.Fatal(err)
	}
	assertResponseExpectations(t, mock)
}

func newResponseMockRepository(t *testing.T) (*SQLRepository, sqlmock.Sqlmock, func()) {
	t.Helper()
	database, mock, err := sqlmock.New()
	if err != nil {
		t.Fatal(err)
	}
	return New(database), mock, func() { _ = database.Close() }
}

func blockRows(active bool) *sqlmock.Rows {
	status := 0
	end := time.Date(2026, 7, 18, 13, 0, 0, 0, time.Local)
	if active {
		status = 1
		end = epochTime()
	}
	return sqlmock.NewRows(blockColumnNames()).AddRow(
		uint64(7), uint64(1100000007), time.Date(2026, 7, 18, 12, 0, 0, 0, time.Local),
		"192.0.2.1", uint16(443), "test", "any", "any", "0", "manual response",
		end, "0", "operator", uint64(42), status,
	)
}

func blockColumnNames() []string {
	return []string{
		"id", "sid", "block_start_time", "src_ip_text", "src_port", "src_location",
		"block_dst_range", "host_ip_block_type", "dst_port", "policy_name", "block_end_time",
		"schedule_id", "user_name", "alert_id", "status",
	}
}

func boolPointer(value bool) *bool { return &value }

func assertResponseExpectations(t *testing.T, mock sqlmock.Sqlmock) {
	t.Helper()
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Fatal(err)
	}
}
