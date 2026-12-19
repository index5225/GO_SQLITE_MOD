// 切版
const leftPanel = document.getElementById('leftPanel');
const rightPanel = document.getElementById('rightPanel');
const overlay = document.getElementById('overlay');

function toggleDrawer(side) {
    if (side === 'left') {
        const willOpen = !leftPanel.classList.contains('is-open');
        closeAllDrawers();
        if (willOpen) {
            leftPanel.classList.add('is-open');
            overlay.classList.add('is-open');
        }
    } else {
        const willOpen = !rightPanel.classList.contains('is-open');
        closeAllDrawers();
        if (willOpen) {
            rightPanel.classList.add('is-open');
            overlay.classList.add('is-open');
        }
    }
}

function closeAllDrawers() {
    leftPanel.classList.remove('is-open');
    rightPanel.classList.remove('is-open');
    overlay.classList.remove('is-open');
}