// 顯示 console.log
const originalLog = console.log.bind(console);
console.log = (...args) => {
    const outputEl = document.getElementById("console-output");
    // 保留原本 DevTools Console 的輸出
    originalLog(...args); 
    const text = args.map((arg) =>
        typeof arg === "object" && arg !== null
        ? JSON.stringify(arg, null, 2)
        : String(arg)
    ).join(" ");
    outputEl.textContent += text + "\n";
};