# port-forward [![CI](https://github.com/frantjc/port-forward/actions/workflows/ci.yml/badge.svg?branch=main&event=push)](https://github.com/frantjc/port-forward/actions) [![godoc](https://pkg.go.dev/badge/github.com/frantjc/port-forward.svg)](https://pkg.go.dev/github.com/frantjc/port-forward) [![license](https://img.shields.io/github/license/frantjc/port-forward)](LICENSE)

Port Forward is a Kubernetes Controller that forwards external ports to Kubernetes Services of type LoadBalancer which have been assigned private IP addresses. This is useful for clusters using something like MetalLB to expose Services internally that then want to expose some of them externally.

**See the [docs](docs/README.md) for how to [install and use](docs/README.md#use) Port Forward**: its Service [annotations](docs/README.md#annotations) and its [flags](docs/README.md#flags).
