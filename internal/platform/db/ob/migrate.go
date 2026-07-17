package ob

import (
	"embed"
	"fmt"
	"sort"
	"strings"

	"github.com/Autumn-27/ScopeSentry/internal/logger"
)

//go:embed migrations/*.sql
var migrationFiles embed.FS

// Migrate 应用尚未执行的 SQL 迁移脚本(按文件名升序)。
//
// 设计取舍(计划 P0-A3):不引入 golang-migrate 硬依赖, 使用内嵌 SQL + schema_migrations
// 记录表的轻量运行器, 满足 DDL 顺序执行与幂等重入。仅支持以分号分隔的普通 DDL/DML,
// 不支持存储过程等含分号的复合语句。
//
// OceanBase 未启用时直接返回 nil, 不阻塞启动。
func Migrate() error {
	if !Available() {
		logger.Info("OceanBase not available, skip migrations")
		return nil
	}

	if _, err := DB.Exec(`CREATE TABLE IF NOT EXISTS schema_migrations (
		version VARCHAR(255) PRIMARY KEY,
		applied_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
	)`); err != nil {
		return fmt.Errorf("create schema_migrations failed: %w", err)
	}

	entries, err := migrationFiles.ReadDir("migrations")
	if err != nil {
		return fmt.Errorf("read migrations dir failed: %w", err)
	}

	names := make([]string, 0, len(entries))
	for _, e := range entries {
		if !e.IsDir() && strings.HasSuffix(e.Name(), ".sql") {
			names = append(names, e.Name())
		}
	}
	sort.Strings(names)

	for _, name := range names {
		var exists int
		if err := DB.QueryRow("SELECT COUNT(1) FROM schema_migrations WHERE version = ?", name).Scan(&exists); err != nil {
			return fmt.Errorf("check migration %s failed: %w", name, err)
		}
		if exists > 0 {
			continue
		}

		content, err := migrationFiles.ReadFile("migrations/" + name)
		if err != nil {
			return fmt.Errorf("read migration %s failed: %w", name, err)
		}

		if err := applyStatements(string(content)); err != nil {
			return fmt.Errorf("apply migration %s failed: %w", name, err)
		}

		if _, err := DB.Exec("INSERT INTO schema_migrations(version) VALUES(?)", name); err != nil {
			return fmt.Errorf("record migration %s failed: %w", name, err)
		}
		logger.Info(fmt.Sprintf("OceanBase migration applied: %s", name))
	}

	return nil
}

// applyStatements 按分号切分并逐条执行 DDL/DML, 跳过空语句与整行注释。
func applyStatements(script string) error {
	for _, raw := range strings.Split(script, ";") {
		stmt := strings.TrimSpace(raw)
		if stmt == "" || isCommentOnly(stmt) {
			continue
		}
		if _, err := DB.Exec(stmt); err != nil {
			return fmt.Errorf("exec statement failed: %w\n-- statement --\n%s", err, stmt)
		}
	}
	return nil
}

func isCommentOnly(stmt string) bool {
	for _, line := range strings.Split(stmt, "\n") {
		line = strings.TrimSpace(line)
		if line == "" {
			continue
		}
		if !strings.HasPrefix(line, "--") {
			return false
		}
	}
	return true
}
