# 其他 Go 程式如何調用這個模組 (main.go)

## 因為我們在 Store 結構體中直接暴露了標準的 sql.DB，任何引入這個模組的 Go 程式，都可以直接用標準 SQL 語法操作，或者直接傳給 sqlx 等套件使用：

``` Golang
package main

import (
	"fmt"
	"log"
	"my-project/localdb" // 引入剛剛封裝的模組
)

func main() {
	// 一行指令完成檢測、建檔、建表
	store, err := localdb.InitDB("./data/app.db")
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

def run_python_task():
    # 連線同一個 SQLite 檔案，設定 timeout=5.0 與 Go 端的 busy_timeout 呼應
    conn = sqlite3.connect("./data/app.db", timeout=5.0)
    conn.execute("PRAGMA journal_mode=WAL;")
    cursor = conn.cursor()

    # 讀取 Go 剛剛寫入的資料
    cursor.execute("SELECT id, title, image_path, status FROM records WHERE status = 'pending'")
    rows = cursor.fetchall()

    for row in rows:
        print(f"Python 讀取到資料: ID={row[0]}, 標題={row[1]}, 圖片={row[2]}")
        
        # Python 處理完畢後更新狀態
        cursor.execute("UPDATE records SET status = 'done' WHERE id = ?", (row[0],))

    conn.commit()
    conn.close()

if __name__ == "__main__":
    run_python_task()
```