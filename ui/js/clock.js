// 當前時間
const clockEl = document.getElementById("clock");

function updateClock() {
    const now = new Date();
    clockEl.textContent = now.toLocaleString("zh-TW", {
        timeZone: "Asia/Taipei",
        year: "numeric",
        month: "2-digit",
        day: "2-digit",
        hour: "2-digit",
        minute: "2-digit",
        second: "2-digit",
        hour12: false,
    });
}
// 先執行一次避免等 1 秒才出現
updateClock(); 
setInterval(updateClock, 1000);