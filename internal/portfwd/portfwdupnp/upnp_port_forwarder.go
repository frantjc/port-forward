package portfwdupnp

import (
	"context"
	"sync"

	"github.com/frantjc/port-forward/internal/portfwd"
	"github.com/frantjc/port-forward/internal/srcipmasq"
	"github.com/frantjc/port-forward/internal/upnp"
)

// PortForwarder forwards ports via UPnP. If SourceIPAddressMasqer is set,
// each request is sent with the source address of the port mapping's
// internal client, which routers in UPnP secure mode require. If it is nil,
// requests are sent from the controller's own address.
type PortForwarder struct {
	*upnp.Client
	srcipmasq.SourceIPAddressMasqer
	mu sync.Mutex
}

func (p *PortForwarder) AddPortMapping(ctx context.Context, pm *portfwd.PortMapping) error {
	p.mu.Lock()
	defer p.mu.Unlock()

	if p.SourceIPAddressMasqer == nil {
		return p.Client.AddPortMapping(ctx, pm)
	}

	destination, err := p.GetServiceIPAddress(ctx)
	if err != nil {
		return err
	}

	source, err := p.GetSourceIPAddress(ctx)
	if err != nil {
		return err
	}

	restore, err := p.MasqSourceIPAddress(ctx, &srcipmasq.Masq{
		OriginalSource: source,
		Destination:    destination,
		NewSource:      pm.InternalClient,
	})
	if err != nil {
		return err
	}
	defer func() {
		_ = restore()
	}()

	return p.Client.AddPortMapping(ctx, pm)
}
