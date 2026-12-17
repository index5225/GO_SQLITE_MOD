// [套件宣告]
// 宣告這個檔案所屬的套件名稱為 main
package main


// [依賴引入]
import (
	"context"
	"database/sql"        // Go 官方標準庫，提供統一的資料庫操作介面（不綁定特定資料庫）
	"embed"
	"encoding/json"
	"flag"                // 支援 --dev 即時預覽模式
	"fmt"                 // 負責格式化字串（組合連線參數）與包裝錯誤訊息
	"io/fs"
	"log"
	"net/http"
	"net/url"             // 處理連線字串或 HTTP 請求參數時最常用的標準工具
	"os"                  // 負責處理檔案系統路徑與建立資料夾
	"os/signal"
	"path/filepath"
	"runtime"
	"strings"
	"syscall"
	"time"
	"modernc.org/sqlite"  // 引入無 CGO 依賴的純 Go SQLite 驅動
)


// [前端]
//go:embed all:ui
var embeddedUI embed.FS


// [後端]
// [結構體定義]
// 定義一個名為 Store 的結構體（大寫開頭代表外部專案可以存取）
// 裡面包了一個標準的 *sql.DB 連線池物件，方便外部程式直接執行原生 SQL，也方便你未來在 Store 身上擴充專屬的增刪改查方法
type Store struct {
	DB *sql.DB
}


// [初始化函式]
// InitDB 檢測本地資料庫是否存在，若無則建立並初始化基礎表
// 接收資料庫路徑字串（例如 "./data/app.db"）
// 回傳封裝好的 *Store 指標與可能的 error
// 支援傳入零個或多個建表 SQL 字串
func InitDB(dbPath string, schemas ...string) (*Store, error) {
	// [步驟一：建資料夾]
	// 去除可能已存在的 file: 前綴，確保路徑處理與組合一致
	cleanPath := strings.TrimPrefix(dbPath, "file:")
	// filepath.Dir 會從 "./data/app.db" 萃取出目錄路徑 "./data"
	dir := filepath.Dir(cleanPath)
	// 確保資料庫所在的資料夾存在（若無則自動建立）
	// os.MkdirAll 會遞迴建立所有不存在的資料夾（類似 Linux 的 mkdir -p），0755 是標準資料夾權限
	// 如果資料夾已存在，它會直接略過不報錯
	if err := os.MkdirAll(dir, 0755); err != nil {
		return nil, fmt.Errorf("建立資料庫目錄失敗: %w", err)
	}

	// Linux 下啟用 OFD 鎖
	// 避免同行程其他檔案操作意外釋放 SQLite 鎖
	if runtime.GOOS == "linux" {
		_, _ = sqlite.OFDLocking(true)
	}

	// [步驟二：組合連線字串與 PRAGMA 參數]
	// 透過 _pragma 參數在連線建立時自動執行 SQLite 設定
	// - journal_mode(WAL)：開啟預寫式日誌模式，讓 Go 和 Python 可以同時讀寫同一個資料庫不互卡
	// - busy_timeout(5000): 當另一個程式正在寫入並鎖定資料庫時，最多耐心等待 5000 毫秒（5 秒），避免直接拋出 database is locked 錯誤
	// - foreign_keys(ON): 強制開啟外鍵約束（SQLite 預設是關閉的）
	params := url.Values{}
	params.Set("_busy_timeout", "5000")
	params.Set("_journal_mode", "WAL")
	params.Set("_synchronous", "NORMAL")
	params.Set("_foreign_keys", "ON")
	params.Set("_txlock", "immediate")
	dsn := "file:" + filepath.ToSlash(dbPath) + "?" + params.Encode()

	// [步驟三：開啟連線]
	// 告訴 database/sql 使用剛剛註冊的 "sqlite" 驅動開啟資料庫。
	// 若檔案不存在，SQLite 會自動建立
	// 注意：sql.Open 此時只是初始化連線池設定，還沒真正去碰硬碟裡的檔案
	db, err := sql.Open("sqlite", dsn)
	if err != nil {
		return nil, fmt.Errorf("開啟資料庫失敗: %w", err)
	}

	// [限制連線池數量（防止 Go 內部並發寫入互鎖）]
	// 限制同時最多只有 1 條實體連線，讓多 goroutine 的請求在 Go 層排隊，大幅降低 database is locked 機率
	db.SetMaxOpenConns(1)
	// 保持 1 條閒置連線常駐，避免每次操作都重新建立連線並重複執行 PRAGMA
	db.SetMaxIdleConns(1)
	// 本機檔案資料庫不需要連線過期時間，設為 0 代表永久複用這條連線
	db.SetConnMaxLifetime(0)

	// [步驟四：測試連線]
	// db.Ping() 才是真正觸發連線、檢查檔案權限的地方
	// 如果本地沒有這個 .db 檔案，SQLite 會在這個時間點自動幫你建立出實體檔案。
	// 若失敗則先關閉資源並回傳錯誤。
	if err := db.Ping(); err != nil {
		db.Close()
		return nil, fmt.Errorf("資料庫連線測試失敗: %w", err)
	}

	store := &Store{DB: db}

	// [步驟五：建表並回傳]
	// 把 db 裝進 Store 結構體中，呼叫內部的 createTables() 建立資料表
	// 全部成功後，將 store 回傳給呼叫者
	if err := store.applySchemas(schemas); err != nil {
		db.Close()
		return nil, err
	}
	return store, nil
}


// [建立資料表]
// 定義一個綁定在 *Store 上的私有方法
// 只有同一個 package 內部能呼叫，外部看不到
func (s *Store) applySchemas(schemas []string) error {
	if len(schemas) == 0 {
		return nil
	}
	tx, err := s.DB.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()

	for i, ddl := range schemas {
		if _, err := tx.Exec(ddl); err != nil {
			return fmt.Errorf("執行第 %d 段 schema 失敗: %w", i+1, err)
		}
	}
	return tx.Commit()
}

// [關閉資料庫連線]
// 提供一個安全的資源釋放方法，讓外部主程式可以用 defer store.Close() 確保程式結束時正確關閉資料庫檔案，把 WAL 暫存檔安全寫回主資料庫中。
func (s *Store) Close() error {
	if s.DB != nil {
		return s.DB.Close()
	}
	return nil
}


// ============================================================================
// HTTP 伺服器與 API 路由設定
// ============================================================================

type Item struct {
	ID        int64  `json:"id"`
	Name      string `json:"name"`
	CreatedAt string `json:"created_at"`
}

func main() {
	devMode := flag.Bool("dev", false, "啟用開發模式（直接讀取本地 ui 資料夾）")
	flag.Parse()

	// 範例資料表 Schema
	schema := `
	CREATE TABLE IF NOT EXISTS items (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		name TEXT NOT NULL,
		created_at DATETIME DEFAULT CURRENT_TIMESTAMP
	);`

	// 初始化資料庫
	store, err := InitDB("./data/app.db", schema)
	if err != nil {
		log.Fatalf("初始化資料庫失敗: %v", err)
	}
	defer func() {
		log.Println("正在關閉資料庫連線...")
		if err := store.Close(); err != nil {
			log.Printf("關閉資料庫發生錯誤: %v", err)
		}
	}()

	// 使用 Go 1.22+ 標準庫增強路由
	mux := http.NewServeMux()

	// 健康檢查 API
	mux.HandleFunc("GET /health", func(w http.ResponseWriter, r *http.Request) {
		if err := store.DB.PingContext(r.Context()); err != nil {
			http.Error(w, "DB Error", http.StatusInternalServerError)
			return
		}
		writeJSON(w, http.StatusOK, map[string]string{"status": "ok"})
	})

	// 新增資料 API
	mux.HandleFunc("POST /api/items", func(w http.ResponseWriter, r *http.Request) {
		var req struct {
			Name string `json:"name"`
		}
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil || strings.TrimSpace(req.Name) == "" {
			http.Error(w, "無效的請求內容", http.StatusBadRequest)
			return
		}

		res, err := store.DB.ExecContext(r.Context(), "INSERT INTO items (name) VALUES (?)", req.Name)
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		id, _ := res.LastInsertId()
		writeJSON(w, http.StatusCreated, map[string]any{"id": id, "name": req.Name})
	})

	// 查詢列表 API
	mux.HandleFunc("GET /api/items", func(w http.ResponseWriter, r *http.Request) {
		rows, err := store.DB.QueryContext(r.Context(), "SELECT id, name, created_at FROM items ORDER BY id DESC")
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		defer rows.Close()

		items := []Item{}
		for rows.Next() {
			var it Item
			if err := rows.Scan(&it.ID, &it.Name, &it.CreatedAt); err != nil {
				http.Error(w, err.Error(), http.StatusInternalServerError)
				return
			}
			items = append(items, it)
		}
		writeJSON(w, http.StatusOK, items)
	})

	srv := &http.Server{
		Addr:    ":8080",
		Handler: mux,
	}

	// 根據模式決定前端檔案來源
	var uiHandler http.Handler
	if *devMode {
		log.Println("【開發模式】直接讀取本地 ./ui 資料夾（修改後重新整理網頁即可）")
		uiHandler = http.FileServer(http.Dir("./ui"))
	} else {
		log.Println("【正式模式】使用內嵌 embed 靜態資源")
		subFS, err := fs.Sub(embeddedUI, "ui")
		if err != nil {
			log.Fatalf("載入內嵌前端資源失敗: %v", err)
		}
		uiHandler = http.FileServer(http.FS(subFS))
	}
	mux.Handle("GET /", uiHandler)

	// 啟動 HTTP Server（非阻塞）
	go func() {
		log.Println("後端伺服器啟動於 http://localhost:8080")
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatalf("伺服器啟動失敗: %v", err)
		}
	}()

	// 監聽中斷訊號以執行優雅關機，確保 SQLite WAL 安全寫回主檔
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit

	log.Println("收到關閉訊號，正在停止伺服器...")
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	if err := srv.Shutdown(ctx); err != nil {
		log.Printf("伺服器強制關閉: %v", err)
	}
	log.Println("伺服器已安全結束")
}

func writeJSON(w http.ResponseWriter, status int, data any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(data)
}