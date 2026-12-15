package portfwdupnp_test

import (
	"context"
	"net"
	"testing"
	"time"

	"github.com/frantjc/port-forward/internal/portfwd"
	"github.com/frantjc/port-forward/internal/portfwd/portfwdupnp"
	"github.com/frantjc/port-forward/internal/upnp"
	"github.com/huin/goupnp"
)

type addPortMappingCall struct {
	remoteHost     string
	externalPort   uint16
	protocol       string
	internalPort   uint16
	internalClient string
	enabled        bool
	description    string
	leaseDuration  uint32
}

// fakeGoUPnPClient records AddPortMapping calls. It has no service client,
// so a PortForwarder that tries to look up the router's or its own address
// to masquerade panics.
type fakeGoUPnPClient struct {
	calls []addPortMappingCall
}

func (f *fakeGoUPnPClient) GetExternalIPAddressCtx(context.Context) (string, error) {
	return "203.0.113.1", nil
}

func (f *fakeGoUPnPClient) GetServiceClient() *goupnp.ServiceClient {
	return nil
}

func (f *fakeGoUPnPClient) AddPortMappingCtx(_ context.Context, remoteHost string, externalPort uint16, protocol string, internalPort uint16, internalClient string, enabled bool, description string, leaseDuration uint32) error {
	f.calls = append(f.calls, addPortMappingCall{remoteHost, externalPort, protocol, internalPort, internalClient, enabled, description, leaseDuration})
	return nil
}

func (f *fakeGoUPnPClient) DeletePortMappingCtx(context.Context, string, uint16, string) error {
	return nil
}

func TestPortForwarderWithoutSourceIPAddressMasqer(t *testing.T) {
	goUPnPClient := &fakeGoUPnPClient{}

	upnpClient, err := upnp.NewClient(context.Background(), upnp.WithGoUPnPClient(goUPnPClient))
	if err != nil {
		t.Fatalf("failed to create UPnP client: %v", err)
	}

	var portForwarder portfwd.PortForwarder = &portfwdupnp.PortForwarder{Client: upnpClient}

	if err := portForwarder.AddPortMapping(context.Background(), &portfwd.PortMapping{
		ExternalPort:   443,
		Protocol:       upnp.Protocol(upnp.ProtocolTCP),
		InternalPort:   8443,
		InternalClient: net.ParseIP("192.168.0.11"),
		Enabled:        true,
		Description:    "port-forward default/sample port https",
		LeaseDuration:  time.Hour,
	}); err != nil {
		t.Fatalf("failed to add port mapping: %v", err)
	}

	expected := addPortMappingCall{"", 443, "TCP", 8443, "192.168.0.11", true, "port-forward default/sample port https", 3600}
	if len(goUPnPClient.calls) != 1 || goUPnPClient.calls[0] != expected {
		t.Fatalf("expected exactly %+v, got %+v", expected, goUPnPClient.calls)
	}
}
