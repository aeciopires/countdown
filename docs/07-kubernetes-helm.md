# 7. Kubernetes and Helm

[⬅ Container image](06-container.md) · [Index](README.md) · [Next: Development workflow ➡](08-dev-workflow.md)

## Why Kubernetes?

> 🏢 **Analogy — a building manager**
>
> You tell the manager *"I want 2 copies of this app always running"*. If one crashes, the manager starts another. If traffic grows, the manager can add more. You describe **what you want**; Kubernetes figures out **how**.

## Why Helm?

Kubernetes is configured with YAML files. Writing them by hand for every environment (dev, staging, production) is repetitive. A **Helm chart** is a set of YAML **templates** plus a `values.yaml` file with the knobs you can turn.

> 📝 **Analogy — a form letter**
>
> The templates are a letter with blanks: *"Dear ___, your order of ___ units..."*. `values.yaml` fills in the blanks. Same letter, different recipients.

This repository requires **Helm 4** (Helm 3 is no longer supported). Install it with `make install-deps`.

## What the chart creates

```mermaid
flowchart TB
    user([Internet]) --> ing[Ingress<br/>optional]
    ing --> svc[Service<br/>stable address]
    svc --> p1[Pod]
    svc --> p2[Pod]
    dep[Deployment<br/>replicas: 2] -. manages .-> p1
    dep -. manages .-> p2
    hpa[HorizontalPodAutoscaler<br/>optional] -. scales .-> dep
    pdb[PodDisruptionBudget<br/>optional] -. protects .-> p1 & p2
    sm[ServiceMonitor<br/>optional] -. tells Prometheus about .-> svc
```

| Template | Created when | What it does |
|----------|--------------|--------------|
| `deployment.yaml` | always | Runs the pods, with probes, resources and security context |
| `service.yaml` | always | A stable internal address that load-balances between pods |
| `ingress.yaml` | `ingress.enabled` | Exposes the app on a domain name (HTTP/HTTPS) |
| `hpa.yaml` | `autoscaling.enabled` | Adds/removes pods based on CPU/memory usage |
| `pdb.yaml` | `pdb.enabled` | Limits how many pods can be stopped at once during maintenance |
| `servicemonitor.yaml` | `serviceMonitor.enabled` | Tells Prometheus Operator to scrape `/metrics` |
| `grafana-dashboards.yaml` | `grafanaDashboards.enabled` | One ConfigMap per dashboard in `dashboards/` for the Grafana sidecar |
| `cert-manager-issuer.yaml` | `ingress.createCertManagerIssuer` | Let's Encrypt certificate issuer |
| `gcp-*.yaml` | GCP flags | Google Cloud managed certificate / backend config |
| `extra-manifests.yaml` | `extraManifests` not empty | Any extra YAML you want to ship with the release |

## Probes, logs and traces

| Setting | Default | Effect |
|---------|---------|--------|
| `readinessProbe.path` | `/ready` | Pod leaves the Service while starting/stopping |
| `livenessProbe.path` | `/health` | Container restarted if the process hangs |
| `app.logFormat` / `app.logLevel` | `json` / `info` | `LOG_FORMAT` / `LOG_LEVEL` |
| `app.shutdownDelay` | `5s` | How long the pod reports "not ready" before closing |
| `terminationGracePeriodSeconds` | `30` | Must be > `shutdownDelay` + 10s |
| `opentelemetry.enabled` / `.endpoint` | `false` / `""` | Sends traces over OTLP/HTTP (e.g. `http://alloy.monitoring:4318`) |
| `grafanaDashboards.enabled` | `false` | Installs the Overview/Logs/Traces dashboards |

Example with the full observability setup:

```bash
helm upgrade --install countdown ./helm-chart -n countdown --create-namespace \
  --set serviceMonitor.enabled=true \
  --set grafanaDashboards.enabled=true \
  --set opentelemetry.enabled=true \
  --set opentelemetry.endpoint=http://alloy.monitoring:4318
```

The dashboard JSON files live in [`helm-chart/dashboards/`](../helm-chart/dashboards/) and are the **same files** used by the local Docker Compose stack ([9. Observability stack](09-observability-stack.md)).

## Security by default

The pods run with a hardened security context:

```yaml
podSecurityContext:
  runAsNonRoot: true
  runAsUser: 65534
  seccompProfile: { type: RuntimeDefault }
securityContext:
  allowPrivilegeEscalation: false
  readOnlyRootFilesystem: true
  capabilities: { drop: [ALL] }
```

The app never writes to disk, so a **read-only filesystem** costs nothing and blocks a whole class of attacks.

## Install, step by step

```bash
# 1. Preview what would be created (nothing is sent to the cluster)
helm template countdown ./helm-chart -n countdown

# 2. Install or upgrade
helm upgrade --install countdown ./helm-chart -n countdown --create-namespace

# 3. Open it
kubectl port-forward svc/countdown 8080:80 -n countdown
# visit http://localhost:8080

# 4. Remove
helm uninstall countdown -n countdown
```

```mermaid
sequenceDiagram
    participant You
    participant Helm as helm (v4)
    participant API as Kubernetes API
    You->>Helm: helm upgrade --install -f values.yaml
    Helm->>Helm: render templates with values
    Helm->>API: apply manifests (server-side apply)
    API-->>Helm: resources created/updated
    Helm-->>You: NOTES.txt (how to access)
```

## Bugs that were fixed in the chart

| Bug | Fix |
|-----|-----|
| `extraManifests` called a helper named `zabbix.tools.render` that doesn't exist → install failed when the list was not empty | New `countdown.tools.render` helper |
| HPA fell back to `autoscaling/v2beta1` (removed in k8s 1.25) with a `v2`-only field layout | Always `autoscaling/v2`; chart now requires k8s ≥ 1.25 |
| Ingress had branches for `extensions/v1beta1` and mutated `.Values` | Only `networking.k8s.io/v1` + `ingressClassName` |
| `NOTES.txt` used the release *name* as the namespace | Uses `.Release.Namespace` |
| `ServiceMonitor` hard-coded namespace `countdown` | Defaults to the release namespace |
| Empty `env:` key in the Deployment | New `extraEnv` value |
| `appVersion: 0.0.0` | Matches the app version; `image.tag` falls back to it |
| Readiness used `/health`, so pods kept receiving traffic while shutting down | Readiness uses `/ready` (503 during shutdown) |
