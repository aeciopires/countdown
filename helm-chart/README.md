# countdown

![Type: application](https://img.shields.io/badge/Type-application-informational?style=flat-square)  ![Version: 2.0.0](https://img.shields.io/badge/Version-2.0.0-informational?style=flat-square)

Helm chart of example for deploy countdown (requires Helm 4)

# Prerequisites

- **Helm 4** (Helm 3 is no longer supported) and Kubernetes **>=1.25.0-0**.
- Install `kubectl`, `helm` and `helm-docs` with `make install-deps` (versions pinned in [mise.toml](../mise.toml)). See [REQUIREMENTS.md](../REQUIREMENTS.md).
- New to Helm/Kubernetes? Read [docs/07-kubernetes-helm.md](../docs/07-kubernetes-helm.md).

# Development

```bash
make lint       # helm lint --strict (default values and all optional features)
make template   # render the templates locally
make gen-docs   # regenerate this README from values.yaml and README.md.gotmpl
make package    # package the chart into packages/
```

# Installing the Chart

- Access a Kubernetes cluster.

- Change the values according to the need of the environment in ``helm-chart/values.yaml`` file. The [Parameters](#parameters) section lists the parameters that can be configured during installation.

- Test the installation with command (from the repository root):

```bash
helm upgrade --install countdown -f helm-chart/values.yaml helm-chart/ -n countdown --create-namespace --dry-run=client
```

- To install/upgrade the chart with the release name `countdown`:

```bash
helm upgrade --install countdown -f helm-chart/values.yaml helm-chart/ -n countdown --create-namespace
```

Create a port-forward with the follow command:

```bash
kubectl port-forward svc/countdown 8080:80 -n countdown
```

Open the browser and access the URL: http://localhost:8080

## Uninstalling the Chart

To uninstall/delete the `countdown` deployment:

```bash
helm uninstall countdown -n countdown
```

The command removes all the Kubernetes components associated with the chart and deletes the release.

## Parameters

The following tables lists the configurable parameters of the chart and their default values.

Change the values according to the need of the environment in ``helm-chart/values.yaml`` file.

| Key | Type | Default | Description |
|-----|------|---------|-------------|
| affinity | object | `{}` | Affinity configurations |
| app.logFormat | string | `"json"` | Log format (`LOG_FORMAT`): `json` (structured, recommended for Loki) or `text` |
| app.logLevel | string | `"info"` | Log level (`LOG_LEVEL`): `debug`, `info`, `warn` or `error`. Probe/scrape requests are logged at `debug` |
| app.shutdownDelay | string | `"5s"` | Time the pod keeps serving while reporting not-ready after SIGTERM (`SHUTDOWN_DELAY`) |
| autoscaling | object | `{"enabled":false,"maxReplicas":20,"minReplicas":1,"targetCPUUtilizationPercentage":80}` | Auto scaling configurations |
| extraEnv | list | `[]` | Extra environment variables for the container (list of `EnvVar` objects) |
| extraManifests | list | `[]` | Extra arbitrary Kubernetes manifests to deploy within the release (templates are rendered with `tpl`) |
| fullnameOverride | string | `""` | Override the full name of the resources |
| grafanaDashboards.annotations | object | `{"grafana_folder":"Countdown"}` | Annotations of the ConfigMaps (`grafana_folder` sets the folder when the sidecar has `folderAnnotation` configured) |
| grafanaDashboards.enabled | bool | `false` | Create one ConfigMap per dashboard in `dashboards/` |
| grafanaDashboards.labels | object | `{"grafana_dashboard":"1"}` | Labels watched by the Grafana sidecar |
| grafanaDashboards.namespace | string | `""` | Namespace of the ConfigMaps. Defaults to the release namespace |
| image.pullPolicy | string | `"IfNotPresent"` | Pull policy of Docker image |
| image.repository | string | `"aeciopires/countdown"` | Docker image name |
| image.tag | string | `""` | Docker image tag. Leave empty to use the chart appVersion (written from the VERSION file of the repository root) |
| imagePullSecrets | list | `[]` | List of dockerconfig secrets names to use when pulling images |
| ingress.annotations | string | `nil` | Ingress annotations |
| ingress.certManagerIssueEmail | string | `"CHANGE_HERE"` | Email for Cert Manager Issue |
| ingress.className | string | `""` | IngressClass name (e.g. nginx, alb, gce). Preferred over the deprecated `kubernetes.io/ingress.class` annotation |
| ingress.createCertManagerIssuer | bool | `false` | Create Cert Manager Issuer |
| ingress.createGcpManagedCertificate | bool | `false` | Create GCP Managed Certificate |
| ingress.enabled | bool | `false` | Enables Ingress |
| ingress.hosts | list | `[]` | Ingress hosts |
| ingress.tls | list | `[]` | Ingress TLS configuration |
| livenessProbe | object | `{"failureThreshold":3,"initialDelaySeconds":5,"path":"/health","periodSeconds":30,"successThreshold":1,"timeoutSeconds":5}` | Liveness check: `/health` answers 200 while the process can serve HTTP |
| livenessProbe.failureThreshold | int | `3` | When a probe fails, Kubernetes will try failureThreshold times before giving up. Giving up in case of liveness probe means restarting the container. In case of readiness probe the Pod will be marked Unready |
| livenessProbe.initialDelaySeconds | int | `5` | Number of seconds after the container has started before liveness |
| livenessProbe.path | string | `"/health"` | Path of the liveness endpoint of the application |
| livenessProbe.periodSeconds | int | `30` | Specifies that the kubelet should perform a liveness probe every N seconds |
| livenessProbe.successThreshold | int | `1` | Minimum consecutive successes for the probe to be considered successful after having failed |
| livenessProbe.timeoutSeconds | int | `5` | Number of seconds after which the probe times out |
| nameOverride | string | `""` | Override the chart name |
| nodeSelector | object | `{}` | Node selector configurations |
| opentelemetry.enabled | bool | `false` | Enable tracing |
| opentelemetry.endpoint | string | `""` | OTLP/HTTP endpoint (`OTEL_EXPORTER_OTLP_ENDPOINT`), e.g. `http://alloy.monitoring:4318` |
| opentelemetry.resourceAttributes | string | `""` | Extra resource attributes (`OTEL_RESOURCE_ATTRIBUTES`). The release namespace and pod name are always added |
| opentelemetry.sampler | string | `"parentbased_traceidratio"` | Sampler (`OTEL_TRACES_SAMPLER`) |
| opentelemetry.samplerArg | string | `"1.0"` | Sampler argument (`OTEL_TRACES_SAMPLER_ARG`): fraction of new traces to keep |
| opentelemetry.serviceName | string | `""` | Service name (`OTEL_SERVICE_NAME`). Defaults to the chart name |
| pdb | object | `{"enabled":false,"maxUnavailable":"25%"}` | PodDisruptionBudget configurations |
| pdb.enabled | bool | `false` | Create a PodDisruptionBudget (only limits disruptions when there is more than one replica) |
| pdb.maxUnavailable | string | `"25%"` | Maximum number/percentage of unavailable pods during voluntary disruptions |
| podAnnotations | object | `{}` | Pod annotations configurations |
| podSecurityContext | object | `{"runAsGroup":65534,"runAsNonRoot":true,"runAsUser":65534,"seccompProfile":{"type":"RuntimeDefault"}}` | Pod security configurations. The image runs as the unprivileged user 65534 (nobody) |
| readinessProbe | object | `{"failureThreshold":2,"initialDelaySeconds":2,"path":"/ready","periodSeconds":10,"successThreshold":1,"timeoutSeconds":5}` | Readiness check: `/ready` answers 503 before startup completes and while the pod is shutting down, so the pod stops receiving traffic before its connections are closed |
| readinessProbe.failureThreshold | int | `2` | When a probe fails, Kubernetes will try failureThreshold times before giving up. Giving up in case of liveness probe means restarting the container. In case of readiness probe the Pod will be marked Unready |
| readinessProbe.initialDelaySeconds | int | `2` | Number of seconds after the container has started before readiness |
| readinessProbe.path | string | `"/ready"` | Path of the readiness endpoint of the application |
| readinessProbe.periodSeconds | int | `10` | Specifies that the kubelet should perform a readiness probe every N seconds |
| readinessProbe.successThreshold | int | `1` | Minimum consecutive successes for the probe to be considered successful after having failed |
| readinessProbe.timeoutSeconds | int | `5` | Number of seconds after which the probe times out |
| replicaCount | int | `2` | Number of replicas. Used if autoscaling is false |
| resources | object | `{"limits":{"cpu":"200m","memory":"256Mi"},"requests":{"cpu":"5m","memory":"5Mi"}}` | Requests and limits of pod resources. See: [https://kubernetes.io/docs/concepts/configuration/manage-resources-containers](https://kubernetes.io/docs/concepts/configuration/manage-resources-containers) |
| securityContext | object | `{"allowPrivilegeEscalation":false,"capabilities":{"drop":["ALL"]},"readOnlyRootFilesystem":true}` | Container security context configurations |
| service.annotations | object | `{}` | Annotations of service |
| service.createGcpBackendAndFrontendConfig | bool | `false` | Create GCP Backend and Frontend Config |
| service.loadBalancerIP | string | `""` | Static IP for the load balancer (only used when `service.type` is `LoadBalancer`) |
| service.port | int | `80` | Port of service in Kubernetes cluster |
| service.type | string | `"NodePort"` | Type of service in Kubernetes cluster |
| serviceMonitor | object | `{"additionalLabels":{},"enabled":false,"honorLabels":false,"interval":"30s","namespace":"","namespaceSelector":{},"path":"/metrics","scrapeTimeout":"10s"}` | Service monitor configurations (requires the Prometheus Operator CRDs) |
| serviceMonitor.additionalLabels | object | `{}` | Extra labels for the ServiceMonitor (e.g. `release: kube-prometheus-stack`) |
| serviceMonitor.enabled | bool | `false` | Create a ServiceMonitor |
| serviceMonitor.honorLabels | bool | `false` | Keep the labels from the scraped metrics |
| serviceMonitor.interval | string | `"30s"` | Scrape interval |
| serviceMonitor.namespace | string | `""` | Namespace of the ServiceMonitor. If empty, the release namespace is used |
| serviceMonitor.namespaceSelector | object | `{}` | Namespace selector. If empty, the release namespace is used |
| serviceMonitor.path | string | `"/metrics"` | Path of the metrics endpoint |
| serviceMonitor.scrapeTimeout | string | `"10s"` | Scrape timeout |
| terminationGracePeriodSeconds | int | `30` | Seconds Kubernetes waits after SIGTERM before killing the pod. Must be greater than `app.shutdownDelay` + 10s |
| tolerations | list | `[]` | Tolerations configurations |
| updateStrategy | object | `{"rollingUpdate":{"maxSurge":6,"maxUnavailable":0},"type":"RollingUpdate"}` | Update strategy configurations |
