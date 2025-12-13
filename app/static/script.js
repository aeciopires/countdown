let countdown;
let totalSeconds = 0;
let isRunning = false;
let isPaused = false;

const display = document.getElementById('display');
const btnStart = document.getElementById('btn-start');
const btnPause = document.getElementById('btn-pause');
const inputContainer = document.getElementById('input-container');

function formatTime(total) {
    const h = Math.floor(total / 3600);
    const m = Math.floor((total % 3600) / 60);
    const s = total % 60;
    return `${String(h).padStart(2, '0')}:${String(m).padStart(2, '0')}:${String(s).padStart(2, '0')}`;
}

function updateDisplay() {
    display.textContent = formatTime(totalSeconds);
}

function startTimer() {
    if (!isPaused) {
        const h = parseInt(document.getElementById('hours').value) || 0;
        const m = parseInt(document.getElementById('minutes').value) || 0;
        const s = parseInt(document.getElementById('seconds').value) || 0;
        totalSeconds = h * 3600 + m * 60 + s;
    }

    if (totalSeconds <= 0) return;

    isRunning = true;
    isPaused = false;
    
    // UI Updates
    inputContainer.style.display = 'none';
    btnStart.disabled = true;
    btnPause.disabled = false;
    btnPause.textContent = "Pause";
    updateDisplay();

    countdown = setInterval(() => {
        totalSeconds--;
        updateDisplay();

        if (totalSeconds <= 0) {
            clearInterval(countdown);
            timeIsUp();
        }
    }, 1000);
}

function pauseTimer() {
    if (isRunning) {
        clearInterval(countdown);
        isRunning = false;
        isPaused = true;
        btnStart.disabled = false;
        btnStart.textContent = "Continue";
        btnPause.disabled = true;
    }
}

function resetTimer() {
    clearInterval(countdown);
    isRunning = false;
    isPaused = false;
    totalSeconds = 0;
    
    // UI Reset
    display.textContent = "00:00:00";
    inputContainer.style.display = 'flex';
    btnStart.disabled = false;
    btnStart.textContent = "Start";
    btnPause.disabled = true;
    btnPause.textContent = "Pause";
}

function timeIsUp() {
    display.textContent = "Finish!";
    display.style.color = "#f1c40f";
    // Play simple beep
    const audioCtx = new (window.AudioContext || window.webkitAudioContext)();
    const oscillator = audioCtx.createOscillator();
    oscillator.connect(audioCtx.destination);
    oscillator.start();
    setTimeout(() => oscillator.stop(), 500);
    
    setTimeout(() => {
        display.style.color = "#e74c3c";
        resetTimer();
    }, 3000);
}