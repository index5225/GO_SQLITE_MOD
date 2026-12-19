async function fetchItems() {
    try {
        const res = await fetch("http://localhost:8080/api/items");
        if (!res.ok) throw new Error(`HTTP 錯誤: ${res.status}`);
        
        const items = await res.json();
        console.log("最新資料列表:", items);
    } catch (err) {
        console.log("讀取失敗:", err.message);
    }
}

// 測試：每 3 秒自動抓取一次最新列表
fetchItems()
setInterval(fetchItems, 15000);