package localSqliteMod

import (
	"database/sql"
	"fmt"
	"os"
	"path/filepath"

	_ "modernc.org/sqlite" // 純 Go SQLite 驅動，免 CGO
)

// Store 封裝資料庫連線，方便未來擴充專屬的 CRUD 方法
type Store struct {
	DB *sql.DB
}

// InitDB 檢測本地資料庫是否存在，若無則建立並初始化基礎表
// dbPath: 資料庫路徑，例如 "./data/app.db"
func InitDB(dbPath string) (*Store, error) {
	// 1. 確保資料庫所在的資料夾存在（若無則自動建立）
	dir := filepath.Dir(dbPath)
	if err := os.MkdirAll(dir, 0755); err != nil {
		return nil, fmt.Errorf("建立資料庫目錄失敗: %w", err)
	}

	// 2. 組合連線字串：
	// - journal_mode(WAL): 允許 Go 與 Python 同時讀寫不互卡
	// - busy_timeout(5000): 遇到鎖定時最多等待 5 秒，避免直接報錯
	// - foreign_keys(ON): 啟用外鍵約束
	dsn := fmt.Sprintf("%s?_pragma=journal_mode(WAL)&_pragma=busy_timeout(5000)&_pragma=foreign_keys(ON)", dbPath)

	// 3. 開啟連線（若檔案不存在，SQLite 會自動建立）
	db, err := sql.Open("sqlite", dsn)
	if err != nil {
		return nil, fmt.Errorf("開啟資料庫失敗: %w", err)
	}

	// 測試連線是否正常
	if err := db.Ping(); err != nil {
		db.Close()
		return nil, fmt.Errorf("資料庫連線測試失敗: %w", err)
	}

	store := &Store{DB: db}

	// 4. 初始化基礎資料表
	if err := store.createTables(); err != nil {
		db.Close()
		return nil, err
	}

	return store, nil
}

// createTables 建立基礎資料表（使用 IF NOT EXISTS 確保重複執行不會報錯）
func (s *Store) createTables() error {
	schema := `
	-- 基礎表 1：系統設定與狀態（適合 Go 與 Python 交換狀態）
	CREATE TABLE IF NOT EXISTS system_config (
		key TEXT PRIMARY KEY,
		value TEXT NOT NULL,
		updated_at DATETIME DEFAULT CURRENT_TIMESTAMP
	);

	-- 基礎表 2：任務或紀錄表（包含圖片相對路徑欄位）
	CREATE TABLE IF NOT EXISTS records (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		title TEXT NOT NULL,
		image_path TEXT,
		status TEXT DEFAULT 'pending',
		created_at DATETIME DEFAULT CURRENT_TIMESTAMP
	);
	`
	if _, err := s.DB.Exec(schema); err != nil {
		return fmt.Errorf("初始化資料表失敗: %w", err)
	}
	return nil
}

// Close 關閉資料庫連線
func (s *Store) Close() error {
	if s.DB != nil {
		return s.DB.Close()
	}
	return nil
}