// Package gybase provides the optional read-only connection used by traffic capabilities.
package gybase

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"net"
	"net/url"
	"strconv"
	"sync"
	"time"

	"github.com/Autumn-27/ScopeSentry/internal/config"
	"github.com/Autumn-27/ScopeSentry/internal/logger"
	"github.com/go-sql-driver/mysql"
)

var (
	ErrUnavailable        = errors.New("gybase unavailable")
	ErrSchemaIncompatible = errors.New("gybase schema incompatible")

	poolMu sync.RWMutex
	pool   *sql.DB
)

var requiredTables = [...]string{
	"api_vulnerabilities",
	"api_suricata_rule",
	"api_threat_type_dic",
	"network_flow",
	"network_flow_tx",
}

func BuildDSN(cfg config.GybaseConfig) string {
	driverConfig := mysql.NewConfig()
	driverConfig.User = cfg.Username
	driverConfig.Passwd = cfg.Password
	driverConfig.Net = "tcp"
	driverConfig.Addr = net.JoinHostPort(cfg.IP, strconv.Itoa(cfg.Port))
	driverConfig.DBName = cfg.Database
	driverConfig.Params = make(map[string]string)
	if values, err := url.ParseQuery(cfg.Params); err == nil {
		for key, entries := range values {
			if len(entries) > 0 {
				driverConfig.Params[key] = entries[len(entries)-1]
			}
		}
	}
	return driverConfig.FormatDSN()
}

// Init initializes gybase without blocking startup when the optional source is unavailable.
func Init() {
	cfg := config.GlobalConfig.Gybase
	if !cfg.Enable {
		logger.Info("gybase disabled, skip init")
		return
	}

	db, err := sql.Open("mysql", BuildDSN(cfg))
	if err != nil {
		logger.Error(fmt.Sprintf("failed to open gybase connection: %v", err))
		return
	}
	db.SetMaxOpenConns(cfg.MaxOpenConns)
	db.SetMaxIdleConns(cfg.MaxIdleConns)
	db.SetConnMaxLifetime(time.Duration(cfg.ConnMaxLifetime) * time.Second)

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	if err := db.PingContext(ctx); err != nil {
		logger.Error(fmt.Sprintf("failed to ping gybase: %v", err))
		_ = db.Close()
		return
	}

	poolMu.Lock()
	previous := pool
	pool = db
	poolMu.Unlock()
	if previous != nil {
		_ = previous.Close()
	}
	logger.Info("gybase connected successfully")
}

func DB() (*sql.DB, error) {
	poolMu.RLock()
	db := pool
	poolMu.RUnlock()
	if db == nil {
		return nil, ErrUnavailable
	}
	return db, nil
}

func Available(ctx context.Context) error {
	db, err := DB()
	if err != nil {
		return err
	}
	if err := db.PingContext(ctx); err != nil {
		return fmt.Errorf("%w: ping failed", ErrUnavailable)
	}
	return nil
}

// CheckRequiredTables verifies only the fixed MVP table allowlist and never creates schema.
func CheckRequiredTables(ctx context.Context) error {
	db, err := DB()
	if err != nil {
		return err
	}
	for _, table := range requiredTables {
		rows, queryErr := db.QueryContext(ctx, "SELECT 1 FROM "+table+" LIMIT 0")
		if queryErr != nil {
			return fmt.Errorf("%w: required table %s unavailable", ErrSchemaIncompatible, table)
		}
		if closeErr := rows.Close(); closeErr != nil {
			return fmt.Errorf("%w: required table %s check failed", ErrSchemaIncompatible, table)
		}
	}
	return nil
}

func Close() error {
	poolMu.Lock()
	db := pool
	pool = nil
	poolMu.Unlock()
	if db == nil {
		return nil
	}
	if err := db.Close(); err != nil {
		return fmt.Errorf("failed to close gybase connection: %w", err)
	}
	return nil
}

func ResetForTest() {
	_ = Close()
}
