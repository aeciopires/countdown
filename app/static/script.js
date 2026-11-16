'use strict';

// Timer state. Time is tracked against an absolute end timestamp so the
// countdown does not drift when the browser throttles setInterval
// (e.g. in background tabs).
let intervalId = null;   // id returned by setInterval while running
let finishTimeoutId = null; // id of the "Finish!" -> reset timeout
let endTime = 0;         // Date.now() value at which the countdown ends
let remainingMs = 0;     // remaining time while paused
let audioCtx = null;     // reused AudioContext for the beep

const display = document.getElementById('display');
const btnStart = document.getElementById('btn-start');
const btnPause = document.getElementById('btn-pause');
const btnReset = document.getElementById('btn-reset');
const inputContainer = document.getElementById('input-container');
const inputs = {
    hours: document.getElementById('hours'),
    minutes: document.getElementById('minutes'),
    seconds: document.getElementById('seconds'),
};

function formatTime(totalSeconds) {
    const h = Math.floor(totalSeconds / 3600);
    const m = Math.floor((totalSeconds % 3600) / 60);
    const s = totalSeconds % 60;
    return [h, m, s].map((n) => String(n).padStart(2, '0')).join(':');
}

// Reads an input as a non-negative integer (invalid/negative values become 0).
function readInput(input) {
    const value = Number.parseInt(input.value, 10);
    return Number.isFinite(value) && value > 0 ? value : 0;
}

function render(ms) {
    display.textContent = formatTime(Math.ceil(ms / 1000));
}

function tick() {
    const left = endTime - Date.now();
    if (left <= 0) {
        stopInterval();
        render(0);
        timeIsUp();
        return;
    }
    render(left);
}

function stopInterval() {
    if (intervalId !== null) {
        clearInterval(intervalId);
        intervalId = null;
    }
}

function startTimer() {
    if (intervalId !== null) return; // already running

    // A new run cancels a pending "Finish!" reset from the previous run.
    clearTimeout(finishTimeoutId);
    display.classList.remove('finished');

    if (remainingMs <= 0) {
        const total =
            readInput(inputs.hours) * 3600 +
            readInput(inputs.minutes) * 60 +
            readInput(inputs.seconds);
        remainingMs = total * 1000;
    }
    if (remainingMs <= 0) return;

    endTime = Date.now() + remainingMs;
    remainingMs = 0;

    inputContainer.hidden = true;
    btnStart.disabled = true;
    btnPause.disabled = false;
    render(endTime - Date.now());

    // Ticking more often than once per second keeps the display accurate.
    intervalId = setInterval(tick, 250);
}

function pauseTimer() {
    if (intervalId === null) return;
    stopInterval();
    remainingMs = Math.max(0, endTime - Date.now());
    btnStart.disabled = false;
    btnStart.textContent = 'Continue';
    btnPause.disabled = true;
}

function resetTimer() {
    stopInterval();
    clearTimeout(finishTimeoutId);
    finishTimeoutId = null;
    remainingMs = 0;

    display.classList.remove('finished');
    display.textContent = '00:00:00';
    inputContainer.hidden = false;
    btnStart.disabled = false;
    btnStart.textContent = 'Start';
    btnPause.disabled = true;
}

function beep() {
    const AudioCtx = window.AudioContext || window.webkitAudioContext;
    if (!AudioCtx) return;
    audioCtx ??= new AudioCtx();
    const oscillator = audioCtx.createOscillator();
    oscillator.connect(audioCtx.destination);
    oscillator.start();
    oscillator.stop(audioCtx.currentTime + 0.5);
}

function timeIsUp() {
    display.textContent = 'Finish!';
    display.classList.add('finished');
    btnPause.disabled = true;
    try {
        beep();
    } catch (err) {
        console.warn('Unable to play sound:', err);
    }
    finishTimeoutId = setTimeout(resetTimer, 3000);
}

btnStart.addEventListener('click', startTimer);
btnPause.addEventListener('click', pauseTimer);
btnReset.addEventListener('click', resetTimer);
