# 4. Frontend (HTML, CSS and JavaScript)

[⬅ Backend](03-backend-go.md) · [Index](README.md) · [Next: Observability ➡](05-observability.md)

The website lives in [`app/static/`](../app/static/) and uses **no framework and no build step**: just plain files, embedded into the Go binary.

| File | Role | Analogy |
|------|------|---------|
| `index.html` | The structure (display, fields, buttons, theme selector) | The **skeleton** |
| `style.css` | Material 3 colors, typography, shapes and components | The **clothes** |
| `script.js` | The timer behavior (a state machine) | The **brain** |
| `theme.js` | Applies the saved light/dark theme before the page is drawn | The **light switch** |
| `logo.svg` | Logo shown in the header and as the browser tab icon (favicon) | The **name tag** |

## What it looks like

| | Light | Dark |
|---|-------|------|
| Waiting for Start | ![Idle, light theme](images/idle-light.png) | ![Idle, dark theme](images/idle-dark.png) |
| Counting down | ![Running, light theme](images/running-light.png) | ![Running, dark theme](images/running-dark.png) |

| Time is up | Phone (dark) |
|------------|--------------|
| ![Time is up, light theme](images/finished-light.png) | ![Phone screen, dark theme](images/mobile-dark.png) |

## Material 3 design

The interface follows [Material Design 3](https://m3.material.io) (M3), Google's design system. Instead of picking colors one by one, M3 defines **roles**: `primary` for the main action, `surface` for backgrounds, `on-surface` for text on top of them, `error` for alerts...

> 🎨 **Analogy — a paint-by-numbers kit**
>
> The page never says "paint this purple". It says "paint this with color **1** (primary)". The kit (the theme) decides what color 1 is. Swap the kit — light or dark — and the whole picture changes consistently, without touching the drawing.

| M3 element | Used for |
|------------|----------|
| Color roles (`--md-sys-color-*`, baseline scheme, seed `#6750A4`) | Every color in `style.css` |
| Type scale (display, title, label, body) | Timer digits, title, buttons, text |
| Shapes (corner radius tokens) | Rounded card (28 px), pill buttons, fields (4 px) |
| Elevated card | The timer panel |
| Filled / tonal / outlined buttons | Start / Pause / Reset (importance from high to low) |
| Outlined text fields | Hours, Minutes, Seconds |
| Switch (with icons) | "Dark mode" on/off in the header |
| Linear progress indicator | How much of the countdown has passed |
| State layers (8% hover, 10% focus/pressed) | Feedback on the buttons |

### Light and dark mode

**Dark is the default.** A single M3 **switch** labelled **"Dark mode"** in the header changes the theme: **on** (moon icon) = dark, **off** (sun icon) = light. Clicking the switch or its label toggles it, and so do **Space**/**Enter** when it has focus. The choice is **saved in the browser** (`localStorage`, key `countdown-theme`) and restored on the next visit.

| Dark (switch on) | Light (switch off) |
|------------------|--------------------|
| ![Dark mode switch on](images/idle-dark.png) | ![Dark mode switch off](images/idle-light.png) |

Each color token holds both values, and CSS chooses with [`light-dark()`](https://developer.mozilla.org/docs/Web/CSS/color_value/light-dark):

```css
:root {
    color-scheme: dark;   /* default theme */
    --md-sys-color-primary: light-dark(#6750a4, #d0bcff);
}
:root[data-theme="light"] { color-scheme: light; }
```

```mermaid
flowchart LR
    load([Page loads]) --> saved{Choice saved<br/>in localStorage?}
    saved -- no --> dark[Dark<br/>default]
    saved -- yes --> choice[Saved choice]
    click[User flips the<br/>Dark mode switch] --> save[(localStorage<br/>countdown-theme)]
    save --> choice
    dark --> attr["&lt;html data-theme&gt;"]
    choice --> attr
    attr --> ld["light-dark() picks the colors"]
```

> 💡 **Analogy — a room's light switch**
>
> The room starts with the lights dimmed (dark). If you flip the switch, the room **remembers** its position the next time you come in.

`theme.js` is loaded **without** `defer` in `<head>`, so the saved theme is applied **before** the first paint: no flash of the wrong theme. The switch is a `<button role="switch" aria-checked>`, so screen readers announce "Dark mode, switch, on/off". `theme.js` also updates `<meta name="theme-color">` so the phone's address bar matches the page. If storage is blocked (private mode), the choice still applies to the current page but is not remembered.

## Self-contained

The page loads **nothing from other sites**: no CDN, no Google Fonts, no icon font. Icons are inline SVG paths ([Material Symbols](https://fonts.google.com/icons), Apache 2.0), and the text uses the fonts already installed on the device (Roboto when available). It works offline, behind a firewall and inside a private cluster.

The Go server makes this a rule, not a habit: every file of the interface is served with a strict **Content-Security-Policy** (`default-src 'self'`, see [Backend](03-backend-go.md)), so the browser refuses any external or inline script/style. A test (`TestStaticIsSelfContained`) fails if a file in `app/static/` points to another site.

## Accessibility

| Practice | How |
|----------|-----|
| Every field has a visible label | `<label for>` on Hours, Minutes, Seconds; grouped in a `<fieldset>` with the legend "Duration" |
| Screen readers hear state changes, not every tick | `role="status"` message ("Started: 5 minutes.", "Paused with 14 seconds left.", "Time's up!"); the display is `role="timer"` (not live) |
| Time spoken naturally | The display's accessible name is "5 minutes remaining", not "00 colon 05 colon 00" |
| Keyboard first | Native `<button>` (including the theme switch) and `<input>`; **Enter** in a field starts the timer; focus moves to a usable button when the focused one gets disabled or hidden |
| Visible focus | A 3 px `primary` outline on `:focus-visible` |
| Contrast | M3 baseline roles meet WCAG AA in both themes |
| Large touch targets | Buttons are at least 48 px tall (WCAG 2.5.8) |
| Validation | Native messages (`reportValidity`) and focus on the wrong field; "Set a duration greater than zero" for 0 |
| Respect user settings | Saved theme choice, `prefers-reduced-motion` (no transitions) and `forced-colors` (Windows high contrast) |
| Language and links | `lang="en"`; the external link says "(opens in a new tab)" to screen readers |
| Feedback beyond color | "Time's up!" is text + sound + vibration (on phones) + tab title, not only red color |

## The timer as a state machine

At any moment the timer is in exactly **one state** (`data-state` on the card). Buttons move it from one state to another, and one function (`setState`) updates every button and field for the new state:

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

While **Idle**, the display previews the duration typed in the fields. While **Running** or **Paused**, the tab title shows the remaining time, so you can follow it from another tab.

## Counting time correctly

A naive timer does `seconds--` once every 1000 ms with `setInterval`. The problem: browsers **don't guarantee** the exact interval — background tabs can be slowed down to once per minute! The timer would then run late.

The code stores **when the countdown should end** instead:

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

When the tab becomes visible again (`visibilitychange`), the display is refreshed immediately.

## Sound

Browsers only allow audio **after a user gesture** (autoplay policy). The `AudioContext` is therefore created in the **Start** click and reused; when time is up, it plays three short 880 Hz beeps with a soft volume envelope (no clicks).

## Bugs that were fixed

| Bug | What happened | Fix |
|-----|---------------|-----|
| Silent beep | The `AudioContext` was created when time ran out, without a user gesture, so Chrome/Safari kept it suspended | Create/resume it in the Start click |
| Start blocked after finishing | **Start** stayed disabled during "Finish!", although the code supported starting a new run | `setState('finished')` enables Start and shows the fields |
| Focus lost | Disabling the focused button (Start → Pause) sent keyboard focus to `<body>` | Focus moves to the next usable button |
| Noisy screen reader | `aria-live` on the display announced the time every second | Separate `role="status"` message for state changes only |
| Out-of-range values | `75` minutes or `1.5` were accepted silently | `min`/`max`/`step` + `reportValidity()` |
| Zero duration | Start did nothing, with no feedback | "Set a duration greater than zero" + focus on Minutes |
| Restart during "Finish!" | Pressing **Start** within 3 s after finishing: the pending reset fired and **killed the new timer** | Keep the timeout id and cancel it with `clearTimeout` on Start/Reset |
| Time drift | Timer ran late in background tabs | Use an absolute `endTime` |
| Inline `onclick` | Mixed HTML and JS, blocked a strict Content-Security-Policy | `addEventListener` in `script.js` |
| Fixed 1000 px width | Page overflowed on phones | `max-width` + `clamp()` font size |

## Logo

The logo is a **stopwatch** with the remaining slice highlighted, on a gradient from the M3 `primary` (`#6750A4`) to the `tertiary` (`#7D5260`) color. It is a single SVG file, [`app/static/logo.svg`](../app/static/logo.svg), used both in the header and as the favicon (it stays readable at 16 px), so changing the logo means replacing that one file.

## Screenshots

The images in [`docs/images/`](images/) were taken from the running app (`go run .`) with headless Chrome (1280×800, and 390×844 for the phone), with the theme chosen through the saved `countdown-theme` value. Update them after visual changes.
