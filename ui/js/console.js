// 顯示 console.log
const originalLog = console.log.bind(console);
console.log = (...args) => {
    originalLog(...args);

    const outputEl = document.getElementById("console-output");
    if (!outputEl) return;

    const text = args.map((arg) =>
        typeof arg === "object" && arg !== null
        ? JSON.stringify(arg, null, 2)
        : String(arg)
    ).join(" ");

    // 1. 建立獨立的一條訊息容器
    const line = document.createElement("div");
    line.className = "log-item"; // 加上 class 方便用 CSS 排樣式

    // 2. 取得目前時間（選用，讓每條紀錄更清楚）
    const now = new Date().toLocaleTimeString("zh-TW", { hour12: false });

    // 3. 填入時間與內容（用 pre 標籤可保留 JSON 縮排與換行）
    line.innerHTML = `<span class="log-time">[${now}]</span><pre class="log-text"></pre>`;
    line.querySelector(".log-text").textContent = text; // 用 textContent 避免 XSS 風險

    // 4. 插入到畫面最下方（若想讓最新訊息排在最上面，可改用 outputEl.prepend(line)）
    outputEl.appendChild(line);

    // 5. 自動捲動到最新的一條（搭配 appendChild 使用）
    requestAnimationFrame(() => {
            line.scrollIntoView({ behavior: "smooth", block: "end" });
        });
};