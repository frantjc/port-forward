# Port Forward

Port Forward is a Kubernetes Controller that forwards external ports to Kubernetes Services of type LoadBalancer which have been assigned private IP addresses. It tells the router what to port forward with UPnP.

- [Use](#use): installing Port Forward and giving it something to do.
- [Annotations](#annotations): what each Service annotation does.
- [Flags](#flags): every flag of Port Forward's manager.

## Install

Install Port Forward:

```sh
kubectl kustomize 'https://github.com/frantjc/port-forward/config/manager?ref=v0.1.9' | kubectl apply -f-
```

Port Forward discovers the router with SSDP by default, which needs `hostNetwork`. If the multicast does not reach the router from where Port Forward runs, add the argument `--igd-url=http://192.168.0.1:5000/rootDesc.xml` with the URL of the router's UPnP device description instead (`upnpc -l` prints it as `desc:`).

If you don't have MetalLB or something else to assign an IP address to the Service, add the argument `--override-ip-address=192.168.0.11` to Port Forward.

By default, Port Forward rewrites the source address of its UPnP requests to the Service's IP address (SNAT), because routers that run UPnP in secure mode only let a client forward ports to itself. That needs the `NET_ADMIN` and `NET_RAW` capabilities. If your router does not run UPnP in secure mode, add the argument `--snat=false` to Port Forward and drop those capabilities (if it does, port mappings fail with UPnP errors such as 606 or 718). SNAT also needs `hostNetwork`: from a Pod network, the router's reply would go to the Service's IP address instead of back to Port Forward. With both `--igd-url` and `--snat=false`, Port Forward needs neither `hostNetwork` nor the capabilities.

## Use

Give Port Forward something to do:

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

See the [sample](https://github.com/frantjc/port-forward/blob/main/config/samples/service.yaml) for full list of supported annotations and their descriptions.

## Flags

These are the flags of `portfwd` in its image, and so their defaults are those of the image.

<!-- portfwd --help -->

```
Usage:
  portfwd [flags]

Flags:
  -d, --debug                        Print debug logs
  -h, --help                         Help for portfwd
      --igd-url string               URL of the router's UPnP device description to use instead of discovering it via SSDP, e.g. http://192.168.0.1:5000/rootDesc.xml
      --kubeconfig string            Paths to a kubeconfig. Only required if out-of-cluster.
      --leader-elect                 Enable leader election for controller manager
      --metrics-addr string          Metrics server bind address (default "127.0.0.1:8081")
      --override-ip-address string   IP address to use instead of getting it from a Service
      --probe-addr string            Probe server bind address (default "127.0.0.1:8082")
  -q, --quiet                        Minimize logs
      --snat                         Source NAT UPnP requests to the Service's IP address so routers in UPnP secure mode accept them (requires NET_ADMIN and NET_RAW) (default true)
  -v, --verbose count                More verbose logging
      --version                      Version for portfwd
      --webhook-addr string          Webhook server bind address (default ":9443")
```

<!-- /portfwd --help -->
