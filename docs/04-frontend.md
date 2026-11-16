# 4. Frontend (HTML, CSS and JavaScript)

[⬅ Backend](03-backend-go.md) · [Index](README.md) · [Next: Observability ➡](05-observability.md)

The website lives in [`app/static/`](../app/static/) and uses **no framework and no build step** — just three plain files.

| File | Role | Analogy |
|------|------|---------|
| `index.html` | The structure (display, inputs, buttons) | The **skeleton** |
| `style.css` | Colors, sizes, layout | The **clothes** |
| `script.js` | The timer behavior | The **brain** |

## The timer as a state machine

At any moment the timer is in exactly **one state**. Buttons move it from one state to another:

```mermaid
stateDiagram-v2
    [*] --> Idle
    Idle --> Running: Start (time > 0)
    Running --> Paused: Pause
    Paused --> Running: Continue
    Running --> Finished: time reaches 0
    Finished --> Idle: after 3 seconds
    Finished --> Running: Start (new run)
    Running --> Idle: Reset
    Paused --> Idle: Reset
    Finished --> Idle: Reset
```

> 🚦 **Analogy — a traffic light**
>
> A traffic light is never "a bit green and a bit red". Thinking in **states** and **transitions** makes the code much easier to reason about and avoids weird half-states.

## Counting time correctly

A naive timer does `seconds--` once every 1000 ms with `setInterval`. The problem: browsers **don't guarantee** the exact interval — background tabs can be slowed down to once per minute! The timer would then run late.

The current code stores **when the countdown should end** instead:

```mermaid
sequenceDiagram
    participant U as User
    participant JS as script.js
    U->>JS: Start (5 min)
    JS->>JS: endTime = now + 5 min
    loop every 250 ms
        JS->>JS: left = endTime - now
        JS->>JS: show left (rounded up)
    end
    Note over JS: Even if some ticks are late,<br/>"endTime - now" is always correct.
```

> ⏰ **Analogy — an oven**
>
> You don't count "one, two, three..." for 40 minutes to bake a cake. You look at the clock, note *"ready at 19:40"*, and whenever you glance at the clock you know exactly how long is left — even if you got distracted for a while.

## Bugs that were fixed

| Bug | What happened | Fix |
|-----|---------------|-----|
| Restart during "Finish!" | Pressing **Start** within 3 s after finishing: the pending reset fired and **killed the new timer** | Keep the timeout id and cancel it with `clearTimeout` on Start/Reset |
| Time drift | Timer ran late in background tabs | Use an absolute `endTime` |
| Negative inputs | Values like `-5` were accepted and mixed into the total | `readInput` turns invalid/negative values into `0` |
| Audio leak | A new `AudioContext` was created on every finish | Reuse a single context |
| Inline `onclick` | Mixed HTML and JS, blocked a strict Content-Security-Policy | `addEventListener` in `script.js` |
| Fixed 1000 px width | Page overflowed on phones | `max-width` + `clamp()` font size |
| Accessibility | Labels not linked to inputs; `lang="pt-BR"` on English text | `<label for>`, `lang="en"`, `role="timer"` |
