# port-forward [![CI](https://github.com/frantjc/port-forward/actions/workflows/ci.yml/badge.svg?branch=main&event=push)](https://github.com/frantjc/port-forward/actions) [![godoc](https://pkg.go.dev/badge/github.com/frantjc/port-forward.svg)](https://pkg.go.dev/github.com/frantjc/port-forward)

Port Forward is a Kubernetes Controller that forwards external ports to Kubernetes Services of type LoadBalancer which have been assigned private IP addresses. This is useful for clusters using something like MetalLB to expose Services internally that then want to expose some of them externally.

## use

Install Port Forward:

```sh
kubectl kustomize 'https://github.com/frantjc/port-forward/config/manager?ref=v0.1.9' | kubectl apply -f-
```

> Port Forward discovers the router with SSDP by default, which needs `hostNetwork`. If the multicast does not reach the router from where Port Forward runs, add the argument `--igd-url=http://192.168.0.1:5000/rootDesc.xml` with the URL of the router's UPnP device description instead (`upnpc -l` prints it as `desc:`).

> Don't have MetalLB or something else to assign an IP address to the Service? Try adding the argument `--override-ip-address=192.168.0.11` to Port Forward.

> By default, Port Forward rewrites the source address of its UPnP requests to the Service's IP address (SNAT), because routers that run UPnP in secure mode only let a client forward ports to itself. That needs the `NET_ADMIN` and `NET_RAW` capabilities. If your router does not run UPnP in secure mode, add the argument `--snat=false` to Port Forward and drop those capabilities (if it does, port mappings fail with UPnP errors such as 606 or 718). SNAT also needs `hostNetwork`: from a Pod network, the router's reply would go to the Service's IP address instead of back to Port Forward. With both `--igd-url` and `--snat=false`, Port Forward needs neither `hostNetwork` nor the capabilities.

And give it something to do:

```sh
kubectl apply -f - <<EOF
apiVersion: v1
kind: Service
metadata:
  name: sample
  annotations:
    pf.frantj.cc/forward: "yes"
spec:
  type: LoadBalancer
  ports:
    - port: 443
      targetPort: 443
  selector:
    your-label: your-pod
EOF
```

> See [sample](./config/samples/service.yaml) for full list of supported annotations and their descriptions.

## developing

You’ll need a Kubernetes cluster to run against. You can use [KIND](https://sigs.k8s.io/kind) to get a local cluster for testing. Running against a remote cluster is likely not to work as the UPnP implementation relies on being on the host network of a Node of the cluster.

Port Forward will automatically use the current context in your kubeconfig file (i.e. whatever cluster `kubectl cluster-info` shows).

Uses the Kubernetes [Operator pattern](https://kubernetes.io/docs/concepts/extend-kubernetes/operator/).

Uses a [Controller](https://kubernetes.io/docs/concepts/architecture/controller/), which provides a reconcile function responsible for continually synchronizing Services of type LoadBalancer to reach and maintain the desired state.

More information can be found via the [Kubebuilder Documentation](https://book.kubebuilder.io/introduction.html).

Uses SNAT and UPnP to tell a router what to port forward. Written in such a way that more secure implementations can be written for networking devices that support them such as OPNsense.
