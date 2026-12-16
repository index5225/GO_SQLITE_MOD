# 其他 Go 程式如何調用這個模組 (main.go)

## 因為我們在結構體中直接暴露了標準的 sql.DB，任何引入這個模組的 Go 程式，都可以直接用標準 SQL 語法操作，或者直接傳給 sqlx 等套件使用：

``` Golang
package main

import (
	// 使用 //go:embed 必須匿名引入 embed 套件
	_ "embed" 
	"fmt"
	"log"
	// 引入剛剛封裝的模組
	"my-project/localSqliteMod"
)


//go: 開頭（斜線後面緊接 go:、沒有空格）是「編譯器指令（Compiler Directive）」
// Go 編譯器看到 //go:embed 後，會在編譯階段直接讀取同目錄下的 schema.sql 檔案內容，並自動塞進緊跟在後面的 var appSchema string 變數裡（打包進最終的執行檔中，部署時甚至不用額外帶 schema.sql 檔案）
var appSchema string

func main() {
	// [只連資料庫不建表]
	// store, err := localSqliteMod.InitDB("./data/app.db")

	// [帶入獨立的 .sql 檔案（推薦搭配 embed）]
	store, err := localSqliteMod.InitDB("./data/app.db", appSchema)
	if err != nil {
		log.Fatal(err)
	}
	defer store.Close()

	// 直接使用標準 sql.DB 寫入一筆資料
	_, err = store.DB.Exec(
		"INSERT INTO records (title, image_path) VALUES (?, ?)",
		"測試項目", "uploads/2026/12/test.jpg",
	)
	if err != nil {
		log.Fatal(err)
	}

	fmt.Println("Go 模組初始化並寫入成功！")
}
```


# Python 如何與它互動 (script.py)

## 你的資料庫不需要開任何 API 接口，Python 只要指向同一個 ./data/app.db 檔案就能直接讀寫資料：

``` Python
import sqlite3
from contextlib import closing


def get_db_connection(db_path: str = "./data/app.db") -> sqlite3.Connection:
    conn = sqlite3.connect(db_path, timeout=5.0)
    # 讓查詢結果可以用欄位名稱存取（例如 row["title"]），可讀性更高
    conn.row_factory = sqlite3.Row
    
    # 與 Go 端完全一致的 PRAGMA 設定
    conn.execute("PRAGMA journal_mode=WAL;")
    conn.execute("PRAGMA synchronous=NORMAL;")
    conn.execute("PRAGMA busy_timeout=5000;")
    conn.execute("PRAGMA foreign_keys=ON;")
    return conn


def run_python_task():
    with closing(get_db_connection("./data/app.db")) as conn:
        # 1. 純讀取阶段（WAL 模式下不會阻擋 Go 寫入）
        cursor = conn.cursor()
        cursor.execute("SELECT id, title, image_path FROM records WHERE status = 'pending'")
        rows = cursor.fetchall()

        if not rows:
            print("目前沒有待處理資料")
            return

        done_ids = []
        for row in rows:
            print(f"Python 讀取到資料: ID={row['id']}, 標題={row['title']}, 圖片={row['image_path']}")
            
            # 👉 耗時的業務/圖片處理放這裡（此時還沒開始 UPDATE，完全不佔用資料庫寫入鎖）
            # process_image(row['image_path'])
            
            done_ids.append((row["id"],))

        # 2. 集中快速寫入並自動 commit（with conn 會在區塊結束時自動 commit，出錯則 rollback）
        with conn:
            conn.executemany("UPDATE records SET status = 'done' WHERE id = ?", done_ids)

        print(f"已批次更新 {len(done_ids)} 筆狀態為 done")

if __name__ == "__main__":
    run_python_task()
```