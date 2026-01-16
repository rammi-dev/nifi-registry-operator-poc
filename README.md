# NiFi Registry Operator

A Kubernetes operator for managing Apache NiFi Registry instances, inspired by [NiFiKop](https://github.com/bbr-solution/nifikop).

## Features

- Declarative management of NiFi Registry instances via Custom Resources
- Support for both H2 (embedded) and PostgreSQL databases
- Persistent storage for flow versioning
- ConfigMap-based configuration management
- Resource management (CPU, memory)
- Support for different Kubernetes service types (ClusterIP, NodePort, LoadBalancer)

## Architecture

The operator follows the Kubernetes operator pattern:
- **Custom Resource Definition (CRD)**: `NifiRegistry` defines the desired state
- **Controller**: Reconciles the actual state with the desired state
- **Resources Managed**:
  - StatefulSet for NiFi Registry pods
  - Service for network access
  - ConfigMap for configuration
  - PersistentVolumeClaim for flow storage

## Prerequisites

- Kubernetes cluster 1.19+
- kubectl configured to access your cluster
- Go 1.21+ (for development)

## Installation

### Install CRDs

```bash
make install
```

### Deploy the Operator

```bash
make deploy
```

This will create the `nifi-registry-operator-system` namespace and deploy the operator.

## Usage

### Create a Simple NiFi Registry Instance

```yaml
apiVersion: nifiregistry.bbr-solution.com/v1alpha1
kind: NifiRegistry
metadata:
  name: simple-nifiregistry
  namespace: default
spec:
  image: apache/nifi-registry:1.23.2
  replicas: 1
  serviceType: ClusterIP
  port: 18080
  resources:
    requests:
      cpu: 250m
      memory: 512Mi
    limits:
      cpu: 500m
      memory: 1Gi
  storage:
    size: 1Gi
  database:
    type: h2
```

Apply the resource:

```bash
kubectl apply -f config/samples/simple-nifiregistry.yaml
```

### Create a NiFi Registry with PostgreSQL

First, create a secret with database credentials:

```yaml
apiVersion: v1
kind: Secret
metadata:
  name: nifi-registry-db-auth
  namespace: default
type: Opaque
stringData:
  NIFI_REGISTRY_DB_USERNAME: nifiregistry
  NIFI_REGISTRY_DB_PASSWORD: changeme
```

Then create the NiFi Registry:

```yaml
apiVersion: nifiregistry.bbr-solution.com/v1alpha1
kind: NifiRegistry
metadata:
  name: postgres-nifiregistry
  namespace: default
spec:
  image: apache/nifi-registry:1.23.2
  replicas: 1
  database:
    type: postgres
    host: postgres.default.svc.cluster.local
    port: 5432
    name: nifiregistry
    secretRef:
      name: nifi-registry-db-auth
      namespace: default
```

### Check Status

```bash
kubectl get nifiregistry
kubectl get nfreg  # shortname
```

Output:
```
NAME                   STATE     READY   URL                                                      AGE
simple-nifiregistry    Running   true    http://simple-nifiregistry.default.svc.cluster.local:18080   5m
```

### Access the NiFi Registry UI

Port-forward to access locally:

```bash
kubectl port-forward svc/simple-nifiregistry 18080:18080
```

Then open http://localhost:18080/nifi-registry in your browser.

## API Reference

### NifiRegistrySpec

| Field | Type | Description | Default |
|-------|------|-------------|---------|
| `image` | string | Container image to use | Required |
| `imagePullPolicy` | string | Image pull policy (Always, Never, IfNotPresent) | IfNotPresent |
| `replicas` | int32 | Number of instances (currently only 1 supported) | 1 |
| `serviceType` | string | Kubernetes service type | ClusterIP |
| `port` | int32 | Service port | 18080 |
| `resources` | ResourceRequirements | CPU and memory resources | {} |
| `storage` | StorageConfig | Persistent storage configuration | {size: 1Gi} |
| `database` | DatabaseConfig | Database configuration | {type: h2} |
| `postgresDriverUrl` | string | URL to download PostgreSQL JDBC driver | postgresql-42.6.0.jar |
| `properties` | map[string]string | Custom NiFi Registry properties | {} |
| `podAnnotations` | map[string]string | Annotations for pods | {} |
| `podLabels` | map[string]string | Labels for pods | {} |

### NifiRegistryStatus

| Field | Type | Description |
|-------|------|-------------|
| `state` | string | Current state (Creating, Running, Updating, Failed) |
| `ready` | boolean | Whether the registry is ready |
| `replicas` | int32 | Number of running replicas |
| `url` | string | URL to access the registry |
| `conditions` | []Condition | Detailed status conditions |

## Development

### Build the operator

```bash
make build
```

### Run locally (outside cluster)

```bash
make run
```

### Build and push Docker image

```bash
make docker-build IMG=myregistry/nifi-registry-operator:v0.1.0
make docker-push IMG=myregistry/nifi-registry-operator:v0.1.0
```

### Run tests

```bash
make test
```

## Uninstallation

### Remove sample resources

```bash
kubectl delete -f config/samples/simple-nifiregistry.yaml
```

### Undeploy the operator

```bash
make undeploy
```

### Remove CRDs

```bash
make uninstall
```

## Roadmap

- [ ] Support for NiFi Registry clustering (multi-replica)
- [ ] TLS/SSL configuration
- [ ] Integration with NiFi clusters via NifiRegistryClient CRD
- [ ] Backup and restore capabilities
- [ ] Metrics and monitoring
- [ ] Webhooks for validation and mutation
- [ ] Helm chart for operator deployment

## License

Apache License 2.0

## Contributing

Contributions are welcome! Please feel free to submit issues or pull requests.

## Acknowledgments

This operator is inspired by [NiFiKop](https://github.com/bbr-solution/nifikop), the Kubernetes operator for Apache NiFi.
