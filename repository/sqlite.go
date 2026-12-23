// Package repository 使用 MyGo 官方 SQLite 插件持久化本地数据。
// 所有 SQL 均使用参数化查询，不需要 cgo。
package repository

import (
	"context"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/plugins/sqlite"

	"github-connect-helper/model"
	"github-connect-helper/util"
)

// Store 封装本地 SQLite 数据库访问。
type Store struct {
	db *sqlite.DB
}

const schema = `
CREATE TABLE IF NOT EXISTS check_records (
	id INTEGER PRIMARY KEY AUTOINCREMENT,
	checked_at TEXT NOT NULL,
	total INTEGER NOT NULL,
	ok_count INTEGER NOT NULL,
	slow_count INTEGER NOT NULL,
	failed_count INTEGER NOT NULL,
	avg_ms INTEGER NOT NULL,
	details TEXT NOT NULL
);
CREATE TABLE IF NOT EXISTS host_mappings (
	id INTEGER PRIMARY KEY AUTOINCREMENT,
	ip TEXT NOT NULL,
	domain TEXT NOT NULL UNIQUE,
	note TEXT NOT NULL DEFAULT ''
);
CREATE TABLE IF NOT EXISTS settings (
	key TEXT PRIMARY KEY,
	value TEXT NOT NULL
);`

// Open 打开（必要时创建）用户数据目录下的数据库并初始化表结构。
func Open() (*Store, error) {
	dir, err := mygo.App.Path(mygo.PathUserData)
	if err != nil {
		return nil, util.NewError("DATA_DIR", "无法获取应用数据目录", err)
	}
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return nil, util.NewError("DATA_DIR", "无法创建应用数据目录", err)
	}
	path := filepath.Join(dir, "github-connect.db")
	ctx := context.Background()
	db, err := sqlite.Open(ctx, path, sqlite.OpenOptions{})
	if err != nil {
		return nil, util.NewError("DB_OPEN", "无法打开本地数据库", err)
	}
	for _, stmt := range splitStatements(schema) {
		if _, err := db.Execute(ctx, stmt); err != nil {
			_ = db.Close()
			return nil, util.NewError("DB_SCHEMA", "无法初始化本地数据库", err)
		}
	}
	return &Store{db: db}, nil
}

func splitStatements(sql string) []string {
	var out []string
	current := ""
	for _, line := range strings.Split(sql, "\n") {
		current += line + "\n"
		if len(line) > 0 && line[len(line)-1] == ';' {
			out = append(out, current)
			current = ""
		}
	}
	return out
}

// Close 关闭数据库连接。
func (s *Store) Close() error {
	if s == nil || s.db == nil {
		return nil
	}
	return s.db.Close()
}

// SaveCheckRecord 保存一次检测汇总与明细。
func (s *Store) SaveCheckRecord(ctx context.Context, sum model.CheckSummary) error {
	details, err := json.Marshal(sum.Results)
	if err != nil {
		return util.WrapError(err, "无法保存检测明细")
	}
	_, err = s.db.Execute(ctx,
		`INSERT INTO check_records (checked_at, total, ok_count, slow_count, failed_count, avg_ms, details)
		 VALUES (?, ?, ?, ?, ?, ?, ?)`,
		sum.CheckedAt.UTC().Format(time.RFC3339), sum.Total, sum.OK, sum.Slow, sum.Failed, averageMs(sum.Results), string(details))
	if err != nil {
		return util.NewError("DB_WRITE", "无法保存检测记录", err)
	}
	return nil
}

// RecentCheckRecords 读取最近的检测记录。
func (s *Store) RecentCheckRecords(ctx context.Context, limit int) ([]model.CheckRecord, error) {
	if limit <= 0 {
		limit = 20
	}
	rows, err := s.db.Query(ctx,
		`SELECT id, checked_at, total, ok_count, slow_count, failed_count, avg_ms, details
		 FROM check_records ORDER BY id DESC LIMIT ?`, limit)
	if err != nil {
		return nil, util.NewError("DB_READ", "无法读取检测记录", err)
	}
	out := make([]model.CheckRecord, 0, len(rows.Values))
	for _, v := range rows.Values {
		if len(v) < 8 {
			continue
		}
		rec := model.CheckRecord{
			ID:      asInt64(v[0]),
			Total:   int(asInt64(v[2])),
			OK:      int(asInt64(v[3])),
			Slow:    int(asInt64(v[4])),
			Failed:  int(asInt64(v[5])),
			AvgMs:   asInt64(v[6]),
			Details: asString(v[7]),
		}
		if t, err := time.Parse(time.RFC3339, asString(v[1])); err == nil {
			rec.CheckedAt = t.Local()
		}
		out = append(out, rec)
	}
	return out, nil
}

// ListMappings 读取已保存的 hosts 映射规则。
func (s *Store) ListMappings(ctx context.Context) ([]model.HostMapping, error) {
	rows, err := s.db.Query(ctx, `SELECT id, ip, domain, note FROM host_mappings ORDER BY id ASC`)
	if err != nil {
		return nil, util.NewError("DB_READ", "无法读取 hosts 规则", err)
	}
	out := make([]model.HostMapping, 0, len(rows.Values))
	for _, v := range rows.Values {
		if len(v) < 4 {
			continue
		}
		out = append(out, model.HostMapping{
			ID:     asInt64(v[0]),
			IP:     asString(v[1]),
			Domain: asString(v[2]),
			Note:   asString(v[3]),
		})
	}
	return out, nil
}

// ReplaceMappings 原子替换全部 hosts 映射规则，所有值均通过参数绑定。
func (s *Store) ReplaceMappings(ctx context.Context, items []model.HostMapping) error {
	err := s.db.TransactionFunc(ctx, func(tx *sqlite.Tx) error {
		if _, err := tx.Execute("DELETE FROM host_mappings"); err != nil {
			return err
		}
		for _, it := range items {
			if _, err := tx.Execute(
				`INSERT INTO host_mappings (ip, domain, note) VALUES (?, ?, ?)`,
				it.IP, it.Domain, it.Note); err != nil {
				return err
			}
		}
		return nil
	})
	if err != nil {
		return util.NewError("DB_WRITE", "无法保存 hosts 规则", err)
	}
	return nil
}

// ClearRecords 清空全部检测历史。
func (s *Store) ClearRecords(ctx context.Context) error {
	if _, err := s.db.Execute(ctx, `DELETE FROM check_records`); err != nil {
		return util.NewError("DB_WRITE", "无法清空检测记录", err)
	}
	return nil
}

// GetSetting 读取一个配置项。
func (s *Store) GetSetting(ctx context.Context, key string) (string, error) {
	rows, err := s.db.Query(ctx, `SELECT value FROM settings WHERE key = ?`, key)
	if err != nil {
		return "", util.NewError("DB_READ", "无法读取本地配置", err)
	}
	if len(rows.Values) == 0 || len(rows.Values[0]) == 0 {
		return "", nil
	}
	return asString(rows.Values[0][0]), nil
}

// SetSetting 写入一个配置项。
func (s *Store) SetSetting(ctx context.Context, key, value string) error {
	_, err := s.db.Execute(ctx,
		`INSERT INTO settings (key, value) VALUES (?, ?)
		 ON CONFLICT(key) DO UPDATE SET value = excluded.value`, key, value)
	if err != nil {
		return util.NewError("DB_WRITE", "无法保存本地配置", err)
	}
	return nil
}

func averageMs(results []model.CheckResult) int64 {
	if len(results) == 0 {
		return 0
	}
	var total int64
	for _, r := range results {
		total += r.Latency.Milliseconds()
	}
	return total / int64(len(results))
}

func asInt64(v any) int64 {
	switch x := v.(type) {
	case int64:
		return x
	case float64:
		return int64(x)
	case int:
		return int64(x)
	default:
		return 0
	}
}

func asString(v any) string {
	switch x := v.(type) {
	case string:
		return x
	case []byte:
		return string(x)
	default:
		return ""
	}
}
