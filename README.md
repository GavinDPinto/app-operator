# app-operator

A Kubernetes operator, written in Go, that turns a short `App` resource into a running, reachable application: a small Heroku-style platform built on Kubernetes.

> **Status:** Phase 0, foundations. No operator code yet.

## The idea

A developer describes their app in a few lines:

```yaml
apiVersion: platform.example.com/v1
kind: App
metadata:
  name: shortener
spec:
  image: ghcr.io/you/shortener:1.2.0
  replicas: 3
  port: 8080
  domain: short.example.com
```

The operator does the rest: it creates and maintains the Deployment, Service, and Ingress with TLS, rolls out changes, repairs drift, and reports status back on the `App`.

## Architecture

_Diagram goes here once Phase 2 works. GitHub renders Mermaid, so it can live in this file._

## Roadmap

Each phase is a GitHub milestone, and each step in it is an issue.

| Phase | Goal | Weeks | Status |
| --- | --- | --- | --- |
| 0. Foundations | Go basics; deploy an app to Kubernetes by hand | 2 | In progress |
| 1. How controllers work | Reconcile loop, CRDs, Kubebuilder tutorial | 1 | Not started |
| 2. Minimal operator | `App` creates a Deployment and Service | 2 | Not started |
| 3. Make it robust | Updates, drift, finalizers, `envtest` tests | 2 | Not started |
| 4. Real features | Ingress, automatic TLS, env and secrets | 2 | Not started |
| 5. Production-grade | Terraform cluster, CI/CD, Helm, metrics | 2 | Not started |
| 6. Break it and write it up | Chaos testing, postmortems, final docs | 1 | Not started |

## How this project is documented

| Where | What |
| --- | --- |
| [`docs/decisions/`](docs/decisions/) | Architecture decision records: what I chose, what I rejected, and why |
| [`docs/journal/`](docs/journal/) | Weekly notes on what I built, learned, and got stuck on |
| [`docs/postmortems/`](docs/postmortems/) | Write-ups of real failures and how I fixed them |
| Issues and PRs | Every change lands through a PR that explains what changed and why |

## Getting started

_Prerequisites and run instructions get added once there is something to run (Phase 2)._

## License

[MIT](LICENSE)
