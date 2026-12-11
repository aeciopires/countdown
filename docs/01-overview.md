# 1. Overview

[⬅ Back to index](README.md) · [Next: Architecture ➡](02-architecture.md)

## What is countdown?

Countdown is a **web countdown timer**. You open a page in the browser, type hours/minutes/seconds, press **Start**, and watch the numbers go down until it shows **Time's up!** and beeps. The interface follows **Material 3**, has **dark** (default) and **light** themes (the choice is saved in the browser), is **accessible** (keyboard, screen readers, high contrast) and is **self-contained** (it loads nothing from the internet).

| Light | Dark |
|-------|------|
| ![Countdown in light mode](images/idle-light.png) | ![Countdown in dark mode, running](images/running-dark.png) |

> 🍳 **Analogy — a kitchen timer in a vending machine**
>
> Think of a vending machine that hands out kitchen timers. The machine (the **Go server**) doesn't run your timer; it just **hands you the timer** (the HTML/CSS/JS files). Once the timer is in your hands (your **browser**), it ticks on its own. That's why the server is called **stateless**: it doesn't remember anything about you or your timer.

## Why is it built this way?

The project is small on purpose. It is an **example application** used to practice and demonstrate:

- Writing a simple, modern **Go** web server.
- Packaging the whole website **inside one binary** (no extra files to copy).
- Building a **tiny, secure Docker image** for several CPU types (Intel/AMD and ARM, like a Raspberry Pi).
- Deploying to **Kubernetes** with a **Helm 4** chart.
- Exposing **health checks**, **Prometheus metrics**, **JSON logs** and **OpenTelemetry traces**, the way real production apps do — and visualizing them in **Grafana** with Loki, Tempo and Jaeger.

## The big picture

```mermaid
flowchart LR
    dev([👩‍💻 Developer]) -->|writes code| repo[(Git repository)]
    repo -->|make image| img[[Docker image<br/>aeciopires/countdown]]
    img -->|helm upgrade --install| k8s{{Kubernetes cluster}}
    k8s --> pod1[Pod: countdown]
    k8s --> pod2[Pod: countdown]
    user([🧑 User's browser]) -->|HTTP| pod1
    prom([📊 Prometheus]) -->|scrapes /metrics| pod2
    pod1 -->|JSON logs, traces| obs([🔭 Loki · Tempo · Jaeger])
    graf([Grafana]) --> prom & obs
```

## Repository map

```text
countdown/
├── app/               ← the application (Go + HTML/CSS/JS)
│   ├── main.go        ← startup and graceful shutdown
│   ├── handlers.go    ← routes and health/readiness probes
│   ├── observability.go ← metrics, JSON logs, traces
│   ├── *_test.go      ← automated tests
│   ├── static/        ← the website (embedded into the binary)
│   ├── Dockerfile     ← how to build the container image
│   └── Makefile       ← shortcuts: build, test, lint, image...
├── helm-chart/        ← how to deploy on Kubernetes (Helm 4)
│   └── dashboards/    ← Grafana dashboards (also used by observability/)
├── observability/     ← Docker Compose: Grafana, Prometheus, Loki, Tempo, Jaeger, Alloy
├── docs/              ← you are here
├── scripts/deps.sh    ← checks/installs development tools
├── scripts/version.sh ← reads, changes and checks the app version
├── VERSION            ← the app version (single source of truth)
├── mise.toml          ← pinned tool versions (Go, Helm, kubectl...)
└── Makefile           ← top-level shortcuts (check-deps, install-deps...)
```

The `app/` and `helm-chart/` folders are **versioned independently**: the app version lives in the [VERSION](../VERSION) file and produces a Docker image with that tag, and the chart points at it.
