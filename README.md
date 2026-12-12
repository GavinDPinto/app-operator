# app-operator

A Kubernetes operator, written in Go, that turns a short `App` resource into a running, reachable application: a small Heroku-style platform built on Kubernetes.

> **Status:** Phase 2 done. An `App` gets a Deployment, a Service and a reported status.

## The idea

A developer describes their app in a few lines:

```yaml
apiVersion: platform.gavinpinto.ca/v1alpha1
kind: App
metadata:
  name: shortener
spec:
  image: ghcr.io/you/shortener:1.2.0
  replicas: 3
  port: 8080
```

## Works today
- Creates a Deployment and Service for each App, and recreates them if they're deleted.
- Reports status back on the `App`
- Rolls out changes to `image` and `replicas`

## Planned
- Create and maintain Ingress with TLS
- Repair drift

## Architecture

```mermaid
flowchart LR
    dev([Developer]) -->|kubectl apply| app[App]
    app -->|change triggers| op[app-operator]
    op -->|creates| dep[Deployment]
    op -->|creates| svc[Service]
    dep -->|runs| pods[Pods]
    svc -->|sends traffic to| pods
    dep -.->|ready count changes| op
    op -.->|writes status| app
```

The operator watches each `App` and creates a Deployment and a Service for it. The dotted lines show how status gets back: when the number of ready pods changes, the operator copies it onto the `App`.

The `App` owns both resources, so if either is deleted the operator recreates it, and deleting the `App` removes everything.

## Roadmap

Each phase is a GitHub milestone, and each step in it is an issue.

| Phase | Goal | Weeks | Status |
| --- | --- | --- | --- |
| 0. Foundations | Go basics; deploy an app to Kubernetes by hand | 2 | Done |
| 1. How controllers work | Reconcile loop, CRDs, Kubebuilder tutorial | 1 | Done |
| 2. Minimal operator | `App` creates a Deployment and Service | 2 | Done |
| 3. Make it robust | Updates, drift, finalizers, `envtest` tests | 2 | In progress |
| 4. Real features | Ingress, automatic TLS, env and secrets | 2 | Not started |
| 5. Production-grade | Terraform cluster, CI/CD, Helm, metrics | 2 | Not started |
| 6. Break it and write it up | Chaos testing, postmortems, final docs | 1 | Not started |

## How this project is tracked

Each step is a GitHub issue, grouped into milestones by phase. Every change lands through a PR that explains what changed and why.

## Getting started

You need Go 1.26+, Docker, `make`, `kubectl` and [kind](https://kind.sigs.k8s.io/).

Create a cluster, install the `App` CRD and start the operator:

```bash
kind create cluster --name dev
make install
make run
```

In a second terminal, create the sample `App` and wait for `READY` to reach 2:

```bash
kubectl apply -f config/samples/platform_v1alpha1_app.yaml
kubectl get apps -w
```

Open the app at http://localhost:8080:

```bash
kubectl port-forward svc/app-sample 8080:80
```

Clean up:

```bash
kind delete cluster --name dev
```

## License

[MIT](LICENSE)
