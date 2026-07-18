package control

import (
	"context"
	"fmt"
	"os"
	"strings"
	"testing"

	"github.com/Autumn-27/ScopeSentry/internal/models"
	"github.com/Autumn-27/ScopeSentry/internal/platform/trafficengine"
	controlrepo "github.com/Autumn-27/ScopeSentry/internal/repositories/traffic/control"
)

func TestKnowledgeListsAndUpdatesPackage(t *testing.T) {
	repository := &fakeKnowledgeRepository{
		packages:    []controlrepo.PackageRecord{{ID: 1, Filename: "rules.rules", Type: 3, Enabled: true}},
		packageByID: &controlrepo.PackageRecord{ID: 1, Filename: "rules.rules", Type: 3, Enabled: true},
	}
	service := newKnowledgeServiceForTest(t, repository, &fakeRPCClient{result: trafficengine.Result{Code: 200}})

	packages, err := service.ListPackages(context.Background())
	if err != nil || len(packages) != 1 || packages[0].TypeLabel != "Suricata/API rules" {
		t.Fatalf("packages=%#v err=%v", packages, err)
	}
	result, err := service.UpdatePackage(context.Background(), "operator", 1, statusRequest("request-1", "key-1", false))
	if err != nil || result.ApplyStatus != models.ApplyApplied || repository.packageStatusUpdates != 1 {
		t.Fatalf("result=%#v err=%v updates=%d", result, err, repository.packageStatusUpdates)
	}
}

func TestKnowledgeImportsSuricataRules(t *testing.T) {
	repository := &fakeKnowledgeRepository{nextPackageID: 9}
	rpc := &fakeRPCClient{result: trafficengine.Result{Code: 200}}
	service := newKnowledgeServiceForTest(t, repository, rpc)
	rules := "alert dns any any -> any any (msg:\"DNS\"; gid:1; sid:2100010;)\n# alert tcp any any -> any any (msg:\"TCP\"; sid:2100011;)\n"

	result, err := service.ImportSuricata(context.Background(), "operator", strings.NewReader(rules), "suricata.rules", models.ControlRequestMeta{RequestID: "request-1", IdempotencyKey: "key-1"})
	if err != nil {
		t.Fatal(err)
	}
	if result.ApplyStatus != models.ApplyApplied || result.ImportedRows != 2 || result.SHA256 == "" {
		t.Fatalf("result=%#v", result)
	}
	if len(repository.suricataRules) != 2 || !repository.suricataRules[0].Enabled || repository.suricataRules[1].Enabled {
		t.Fatalf("rules=%#v", repository.suricataRules)
	}
	if rpc.path != trafficengine.PathSuricataRule || repository.packageResultStatus != "APPLIED" {
		t.Fatalf("rpc.path=%q packageStatus=%q", rpc.path, repository.packageResultStatus)
	}
}

func TestKnowledgeBatchesSlIntelByOneThousand(t *testing.T) {
	repository := &fakeKnowledgeRepository{nextPackageID: 10}
	service := newKnowledgeServiceForTest(t, repository, &fakeRPCClient{result: trafficengine.Result{Code: 200}})
	var csv strings.Builder
	csv.WriteString("risk_level,threat_list,info_name,time,info_type,info_direction,port_list,provider,detail,confidence,source,mitre_attck\n")
	for index := 0; index < 2501; index++ {
		fmt.Fprintf(&csv, "high,host-%d.example,intel-%d,2026-07-18,domain,in,443,provider,detail,90,source,T1001\n", index, index)
	}

	result, err := service.ImportSlIntel(context.Background(), "operator", strings.NewReader(csv.String()), "intel.csv", models.ControlRequestMeta{RequestID: "request-1", IdempotencyKey: "key-1"})
	if err != nil {
		t.Fatal(err)
	}
	if result.ImportedRows != 2501 || result.ApplyStatus != models.ApplyApplied {
		t.Fatalf("result=%#v", result)
	}
	want := []int{1000, 1000, 501}
	if fmt.Sprint(repository.slIntelBatchSizes) != fmt.Sprint(want) {
		t.Fatalf("batch sizes=%v want=%v", repository.slIntelBatchSizes, want)
	}
}

func TestKnowledgeRejectsTempRuleAtMaximumOneHundred(t *testing.T) {
	repository := &fakeKnowledgeRepository{activeTempRules: 100}
	service := newKnowledgeServiceForTest(t, repository, &fakeRPCClient{})

	_, err := service.AddTempRule(context.Background(), "operator", models.TrafficTempRuleCreateRequest{
		ControlRequestMeta: models.ControlRequestMeta{RequestID: "request-1", IdempotencyKey: "key-1"},
		Info:               "a.example", Protocol: "domain",
	})
	if err != ErrTempRuleLimit {
		t.Fatalf("error=%v want ErrTempRuleLimit", err)
	}
	if repository.tempRuleInserts != 0 {
		t.Fatalf("tempRuleInserts=%d", repository.tempRuleInserts)
	}
}

func TestKnowledgeRestoresTempRule(t *testing.T) {
	repository := &fakeKnowledgeRepository{}
	service := newKnowledgeServiceForTest(t, repository, &fakeRPCClient{result: trafficengine.Result{Code: 200}})

	result, err := service.RestoreTempRule(context.Background(), "operator", 7, models.ControlRequestMeta{RequestID: "request-1", IdempotencyKey: "key-1"})
	if err != nil || result.ApplyStatus != models.ApplyApplied || repository.tempRuleRestores != 1 {
		t.Fatalf("result=%#v err=%v restores=%d", result, err, repository.tempRuleRestores)
	}
}

func TestKnowledgeEngineRejectionRollsBackOnlyCreatedFile(t *testing.T) {
	repository := &fakeKnowledgeRepository{nextPackageID: 11}
	rpc := &fakeRPCClient{err: trafficengine.ErrBusinessRejected}
	service := newKnowledgeServiceForTest(t, repository, rpc)
	rules := "alert dns any any -> any any (msg:\"DNS\"; sid:2100010;)\n"

	result, err := service.ImportSuricata(context.Background(), "operator", strings.NewReader(rules), "suricata.rules", models.ControlRequestMeta{RequestID: "request-1", IdempotencyKey: "key-1"})
	if err != nil {
		t.Fatalf("business rejection returned error: %v", err)
	}
	if result.ApplyStatus != models.ApplyFailed || repository.packageResultStatus != "FAILED" {
		t.Fatalf("result=%#v status=%q", result, repository.packageResultStatus)
	}
	entries, err := os.ReadDir(service.files.Root())
	if err != nil {
		t.Fatal(err)
	}
	if len(entries) != 0 {
		t.Fatalf("created file was not rolled back: %v", entries)
	}
}

func newKnowledgeServiceForTest(t *testing.T, repository *fakeKnowledgeRepository, rpc *fakeRPCClient) *KnowledgeService {
	t.Helper()
	files, err := trafficengine.NewFileStore(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	return NewKnowledgeService(repository, rpc, NewIdempotency(&memoryIdempotencyStore{}), files)
}

type fakeKnowledgeRepository struct {
	packages    []controlrepo.PackageRecord
	packageByID *controlrepo.PackageRecord
	tempRules   []controlrepo.TempRuleRecord

	nextPackageID     uint64
	nextTempID        uint64
	activeTempRules   int
	existingTempRules int

	packageStatusUpdates  int
	packageDeletes        int
	packageResultStatus   string
	suricataRules         []controlrepo.SuricataRuleRecord
	slIntelBatchSizes     []int
	tempRuleInserts       int
	tempRuleStatusUpdates int
	tempRuleDeletes       int
	tempRuleRestores      int
	publishCalls          int
	auditCalls            int
}

func (repository *fakeKnowledgeRepository) ListPackages(context.Context) ([]controlrepo.PackageRecord, error) {
	return repository.packages, nil
}
func (repository *fakeKnowledgeRepository) FindPackage(context.Context, uint64) (*controlrepo.PackageRecord, error) {
	if repository.packageByID == nil {
		return nil, controlrepo.ErrNotFound
	}
	return repository.packageByID, nil
}
func (repository *fakeKnowledgeRepository) InsertPackage(_ context.Context, record controlrepo.PackageRecord) (uint64, error) {
	if repository.nextPackageID == 0 {
		repository.nextPackageID = 1
	}
	copy := record
	copy.ID = repository.nextPackageID
	repository.packageByID = &copy
	return repository.nextPackageID, nil
}
func (repository *fakeKnowledgeRepository) UpdatePackageStatus(context.Context, uint64, bool) error {
	repository.packageStatusUpdates++
	return nil
}
func (repository *fakeKnowledgeRepository) UpdatePackageResult(_ context.Context, _ uint64, status string, _ int) error {
	repository.packageResultStatus = status
	return nil
}
func (repository *fakeKnowledgeRepository) DeletePackage(context.Context, uint64) error {
	repository.packageDeletes++
	return nil
}
func (repository *fakeKnowledgeRepository) UpsertSuricataRules(_ context.Context, records []controlrepo.SuricataRuleRecord) error {
	repository.suricataRules = append([]controlrepo.SuricataRuleRecord(nil), records...)
	return nil
}
func (repository *fakeKnowledgeRepository) InsertSlIntelBatch(_ context.Context, records []controlrepo.SlIntelRecord) error {
	repository.slIntelBatchSizes = append(repository.slIntelBatchSizes, len(records))
	return nil
}
func (repository *fakeKnowledgeRepository) ListTempRules(context.Context) ([]controlrepo.TempRuleRecord, error) {
	return repository.tempRules, nil
}
func (repository *fakeKnowledgeRepository) FindTempRule(context.Context, uint64) (*controlrepo.TempRuleRecord, error) {
	return &controlrepo.TempRuleRecord{ID: 1}, nil
}
func (repository *fakeKnowledgeRepository) CountActiveTempRules(context.Context) (int, error) {
	return repository.activeTempRules, nil
}
func (repository *fakeKnowledgeRepository) CountExistingTempRule(context.Context, string, string) (int, error) {
	return repository.existingTempRules, nil
}
func (repository *fakeKnowledgeRepository) InsertTempRule(context.Context, controlrepo.TempRuleRecord) (uint64, error) {
	repository.tempRuleInserts++
	if repository.nextTempID == 0 {
		repository.nextTempID = 1
	}
	return repository.nextTempID, nil
}
func (repository *fakeKnowledgeRepository) UpdateTempRuleStatus(context.Context, uint64, bool) error {
	repository.tempRuleStatusUpdates++
	return nil
}
func (repository *fakeKnowledgeRepository) SoftDeleteTempRule(context.Context, uint64) error {
	repository.tempRuleDeletes++
	return nil
}
func (repository *fakeKnowledgeRepository) RestoreTempRule(context.Context, uint64) error {
	repository.tempRuleRestores++
	return nil
}
func (repository *fakeKnowledgeRepository) PublishConfig(context.Context, string, []byte) error {
	repository.publishCalls++
	return nil
}
func (repository *fakeKnowledgeRepository) InsertAudit(context.Context, controlrepo.AuditRecord) error {
	repository.auditCalls++
	return nil
}
