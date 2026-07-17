// Package ob 提供 OceanBase(MySQL 模式)连接层。
//
// 架构改造 P0 数据平面:公共底座与新子系统只写 OceanBase。
// 容错原则(硬约束:对接/新库故障不阻塞扫描主链路):
//   - oceanbase.enable = false 或未配置时,跳过初始化, DB 保持 nil;
//   - 连接/Ping 失败仅记录日志, 不 panic, 不影响 Mongo/Redis 扫描链路。
//
// 调用方在使用前应通过 Available() 判断可用性。
package ob

import (
	"database/sql"
	"errors"
	"fmt"
	"time"

	"github.com/Autumn-27/ScopeSentry/internal/config"
	"github.com/Autumn-27/ScopeSentry/internal/logger"

	_ "github.com/go-sql-driver/mysql"
)

// DB 全局 OceanBase 连接池句柄; 未启用或连接失败时为 nil。
var DB *sql.DB

// ErrUnavailable OceanBase 未启用或连接不可用。
var ErrUnavailable = errors.New("oceanbase unavailable")

// Init 初始化 OceanBase 连接。由 bootstrap/main 显式调用(非 init 副作用),
// 以保证配置已加载且初始化顺序可控。
func Init() {
	if !config.IsOBEnabled() {
		logger.Info("OceanBase disabled (oceanbase.enable=false), skip init")
		return
	}

	dsn := config.GetOBDSN()
	db, err := sql.Open("mysql", dsn)
	if err != nil {
		logger.Error(fmt.Sprintf("failed to open OceanBase: %v", err))
		return
	}

	ob := config.GlobalConfig.OceanBase
	db.SetMaxOpenConns(ob.MaxOpenConns)
	db.SetMaxIdleConns(ob.MaxIdleConns)
	db.SetConnMaxLifetime(time.Duration(ob.ConnMaxLifetime) * time.Second)

	if err := db.Ping(); err != nil {
		logger.Error(fmt.Sprintf("failed to ping OceanBase: %v", err))
		_ = db.Close()
		return
	}

	DB = db
	logger.Info("OceanBase connected successfully")
}

// Available 报告 OceanBase 是否已就绪可用。
func Available() bool {
	return DB != nil
}

// Close 关闭连接池。
func Close() error {
	if DB != nil {
		if err := DB.Close(); err != nil {
			return fmt.Errorf("failed to close OceanBase connection: %v", err)
		}
	}
	return nil
}
