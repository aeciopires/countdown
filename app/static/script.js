'use strict';

// Countdown timer as a small state machine:
//
//   idle --Start--> running --Pause--> paused --Continue--> running
//   running --time is up--> finished --3 s / Reset--> idle
//   finished --Start--> running (new run);  any state --Reset--> idle
//
// Time is tracked against an absolute end timestamp, so the countdown does
// not drift when the browser throttles timers (e.g. in background tabs).

const TICK_MS = 250;           // display refresh while running
const FINISHED_RESET_MS = 3000; // how long "Time's up!" stays on screen
const APP_TITLE = document.title;

const el = {
    card: document.getElementById('timer'),
    display: document.getElementById('display'),
    status: document.getElementById('status'),
    progress: document.getElementById('progress'),
    form: document.getElementById('duration-form'),
    duration: document.getElementById('duration'),
    start: document.getElementById('btn-start'),
    startLabel: document.getElementById('btn-start-label'),
    pause: document.getElementById('btn-pause'),
    reset: document.getElementById('btn-reset'),
    hours: document.getElementById('hours'),
    minutes: document.getElementById('minutes'),
    seconds: document.getElementById('seconds'),
};

let state = 'idle';
let intervalId = null;      // setInterval id while running
let finishTimeoutId = null; // "Time's up!" -> idle timeout id
let endTime = 0;            // Date.now() at which the countdown ends
let remainingMs = 0;        // remaining time while paused
let totalMs = 0;            // duration of the current run (for the progress bar)
let audioCtx = null;        // created on the first Start click (autoplay policy)

// ------------------------------------------------------------ helpers ---

function formatTime(totalSeconds) {
    const h = Math.floor(totalSeconds / 3600);
    const m = Math.floor((totalSeconds % 3600) / 60);
    const s = totalSeconds % 60;
    return [h, m, s].map((n) => String(n).padStart(2, '0')).join(':');
}

// Spoken form, e.g. "1 hour, 5 minutes" — screen readers read "01:05:00" poorly.
function describeTime(totalSeconds) {
    const parts = [
        [Math.floor(totalSeconds / 3600), 'hour'],
        [Math.floor((totalSeconds % 3600) / 60), 'minute'],
        [totalSeconds % 60, 'second'],
    ]
        .filter(([n]) => n > 0)
        .map(([n, unit]) => `${n} ${unit}${n === 1 ? '' : 's'}`);
    return parts.length > 0 ? parts.join(', ') : '0 seconds';
}

// Reads an input as a non-negative integer (invalid/negative values become 0).
function readInput(input) {
    const value = Number.parseInt(input.value, 10);
    return Number.isFinite(value) && value > 0 ? value : 0;
}

function inputSeconds() {
    return readInput(el.hours) * 3600 + readInput(el.minutes) * 60 + readInput(el.seconds);
}

function announce(message) {
    el.status.textContent = message;
}

function render(ms) {
    const seconds = Math.ceil(ms / 1000);
    const text = formatTime(seconds);
    el.display.textContent = text;
    el.display.setAttribute('aria-label', `${describeTime(seconds)} remaining`);
    el.progress.style.setProperty('--progress', totalMs > 0 ? String(1 - ms / totalMs) : '0');
    document.title = state === 'running' || state === 'paused' ? `${text} · ${APP_TITLE}` : APP_TITLE;
}

// Moves focus away from a control that is about to become unusable,
// so keyboard and screen reader users are never left on <body>.
function keepFocus(target) {
    const active = document.activeElement;
    if (active && active !== document.body && (active.disabled || active.closest('[hidden]'))) {
        target.focus();
    }
}

function setState(next) {
    state = next;
    el.card.dataset.state = next;

    const running = next === 'running';
    const paused = next === 'paused';
    el.duration.hidden = running || paused;
    el.start.disabled = running;
    el.startLabel.textContent = paused ? 'Continue' : 'Start';
    el.pause.disabled = !running;

    keepFocus(running ? el.pause : el.start);
}

function stopInterval() {
    clearInterval(intervalId);
    intervalId = null;
}

function cancelFinish() {
    clearTimeout(finishTimeoutId);
    finishTimeoutId = null;
}

// ------------------------------------------------------------- sound ---

// Browsers only allow audio after a user gesture, so the AudioContext is
// created (or resumed) in the Start click, long before the beep plays.
function unlockAudio() {
    const AudioCtx = window.AudioContext || window.webkitAudioContext;
    if (!AudioCtx) return;
    try {
        audioCtx ??= new AudioCtx();
        if (audioCtx.state === 'suspended') audioCtx.resume();
    } catch (err) {
        console.warn('Audio unavailable:', err);
    }
}

function beep() {
    if (!audioCtx) return;
    try {
        const now = audioCtx.currentTime;
        const gain = audioCtx.createGain();
        gain.connect(audioCtx.destination);
        // Three short beeps with a soft envelope (no clicks).
        for (const offset of [0, 0.3, 0.6]) {
            const osc = audioCtx.createOscillator();
            osc.frequency.value = 880;
            osc.connect(gain);
            gain.gain.setValueAtTime(0, now + offset);
            gain.gain.linearRampToValueAtTime(0.3, now + offset + 0.02);
            gain.gain.linearRampToValueAtTime(0, now + offset + 0.2);
            osc.start(now + offset);
            osc.stop(now + offset + 0.2);
        }
    } catch (err) {
        console.warn('Unable to play sound:', err);
    }
}

// ------------------------------------------------------------ actions ---

function tick() {
    const left = endTime - Date.now();
    if (left <= 0) {
        timeIsUp();
        return;
    }
    render(left);
}

function startTimer(event) {
    event?.preventDefault(); // Start is the form's submit button
    if (state === 'running') return;

    unlockAudio();
    cancelFinish();

    if (state === 'paused') {
        endTime = Date.now() + remainingMs;
        announce('Resumed.');
    } else {
        // reportValidity shows the browser's accessible error message and
        // focuses the first invalid field.
        if (!el.form.reportValidity()) return;
        const seconds = inputSeconds();
        if (seconds <= 0) {
            announce('Set a duration greater than zero.');
            el.minutes.focus();
            return;
        }
        totalMs = seconds * 1000;
        endTime = Date.now() + totalMs;
        announce(`Started: ${describeTime(seconds)}.`);
    }
    remainingMs = 0;

    setState('running');
    render(endTime - Date.now());
    intervalId = setInterval(tick, TICK_MS);
}

function pauseTimer() {
    if (state !== 'running') return;
    stopInterval();
    remainingMs = Math.max(0, endTime - Date.now());
    setState('paused');
    render(remainingMs);
    announce(`Paused with ${describeTime(Math.ceil(remainingMs / 1000))} left.`);
}

function resetTimer() {
    const wasActive = state !== 'idle';
    stopInterval();
    cancelFinish();
    remainingMs = 0;
    totalMs = 0;
    setState('idle');
    showDuration();
    if (wasActive) announce('Timer reset.');
}

function timeIsUp() {
    stopInterval();
    setState('finished');
    render(0);
    el.display.textContent = "Time's up!";
    el.display.removeAttribute('aria-label');
    document.title = `⏰ Time's up! · ${APP_TITLE}`;
    announce("Time's up! Press Start to run it again.");
    beep();
    if (navigator.userActivation?.hasBeenActive) navigator.vibrate?.([200, 100, 200]);
    finishTimeoutId = setTimeout(() => {
        finishTimeoutId = null;
        resetTimer();
        announce('Set a duration and press Start.');
    }, FINISHED_RESET_MS);
}

// While idle, the display previews the duration typed in the fields.
function showDuration() {
    if (state !== 'idle') return;
    totalMs = 0;
    render(inputSeconds() * 1000);
}

// ------------------------------------------------------------- wiring ---

el.form.addEventListener('submit', startTimer);
el.pause.addEventListener('click', pauseTimer);
el.reset.addEventListener('click', resetTimer);
el.form.addEventListener('input', showDuration);

// Re-sync immediately when the tab becomes visible again (timers are
// throttled in background tabs).
document.addEventListener('visibilitychange', () => {
    if (!document.hidden && state === 'running') tick();
});

showDuration();
