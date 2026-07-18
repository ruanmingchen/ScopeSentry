package gybase

import (
	"errors"
	"strings"
	"testing"

	"github.com/Autumn-27/ScopeSentry/internal/config"
)

func TestBuildDSN(t *testing.T) {
	cfg := config.GybaseConfig{
		IP:       "127.0.0.1",
		Port:     2881,
		Database: "gybase",
		Username: "reader",
		Password: "secret",
		Params:   "parseTime=true&loc=Local",
	}

	got := BuildDSN(cfg)
	if !strings.Contains(got, "@tcp(127.0.0.1:2881)/gybase?") {
		t.Fatal("unexpected DSN shape")
	}
	if !strings.Contains(got, "parseTime=true") || !strings.Contains(got, "loc=Local") {
		t.Fatal("missing DSN parameters")
	}
}

func TestDBDisabled(t *testing.T) {
	ResetForTest()
	t.Cleanup(ResetForTest)

	_, err := DB()
	if !errors.Is(err, ErrUnavailable) {
		t.Fatalf("expected ErrUnavailable, got %v", err)
	}
}
