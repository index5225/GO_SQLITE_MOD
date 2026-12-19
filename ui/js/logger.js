// 頁面載入（刷新完成）時先印出目前時間
function autoRefresh(seconds = 10) {
	console.log(`[頁面刷新] ${new Date().toLocaleTimeString('zh-TW', { hour12: false })}，將於 ${seconds} 秒後刷新`);
	const timerId = setTimeout(() => {
	window.location.reload();
	}, seconds * 1000);
	return () => clearTimeout(timerId);
}
const stopRefresh = autoRefresh();