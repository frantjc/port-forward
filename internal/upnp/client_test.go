package upnp_test

import (
	"context"
	"errors"
	"net"
	"net/http"
	"net/http/httptest"
	"net/url"
	"sync"
	"testing"

	"github.com/frantjc/port-forward/internal/upnp"
)

// rootDesc describes a router with only a WANIPConnection:1 service, as
// miniupnpd does by default.
const rootDesc = `<?xml version="1.0"?>
<root xmlns="urn:schemas-upnp-org:device-1-0">
	<specVersion><major>1</major><minor>0</minor></specVersion>
	<device>
		<deviceType>urn:schemas-upnp-org:device:InternetGatewayDevice:1</deviceType>
		<friendlyName>router</friendlyName>
		<UDN>uuid:00000000-0000-0000-0000-000000000001</UDN>
		<deviceList><device>
			<deviceType>urn:schemas-upnp-org:device:WANDevice:1</deviceType>
			<UDN>uuid:00000000-0000-0000-0000-000000000002</UDN>
			<deviceList><device>
				<deviceType>urn:schemas-upnp-org:device:WANConnectionDevice:1</deviceType>
				<UDN>uuid:00000000-0000-0000-0000-000000000003</UDN>
				<serviceList><service>
					<serviceType>urn:schemas-upnp-org:service:WANIPConnection:1</serviceType>
					<serviceId>urn:upnp-org:serviceId:WANIPConn1</serviceId>
					<controlURL>/ctl/IPConn</controlURL>
					<eventSubURL>/evt/IPConn</eventSubURL>
					<SCPDURL>/WANIPCn.xml</SCPDURL>
				</service></serviceList>
			</device></deviceList>
		</device></deviceList>
	</device>
</root>`

const addPortMappingResponse = `<?xml version="1.0"?>
<s:Envelope xmlns:s="http://schemas.xmlsoap.org/soap/envelope/" s:encodingStyle="http://schemas.xmlsoap.org/soap/encoding/">
	<s:Body><u:AddPortMappingResponse xmlns:u="urn:schemas-upnp-org:service:WANIPConnection:1"/></s:Body>
</s:Envelope>`

func TestNewClientWithURL(t *testing.T) {
	var (
		mu          sync.Mutex
		soapActions []string
	)

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/rootDesc.xml":
			w.Header().Set("Content-Type", "text/xml")
			_, _ = w.Write([]byte(rootDesc))
		case "/ctl/IPConn":
			mu.Lock()
			soapActions = append(soapActions, r.Header.Get("SOAPACTION"))
			mu.Unlock()
			w.Header().Set("Content-Type", "text/xml")
			_, _ = w.Write([]byte(addPortMappingResponse))
		default:
			http.NotFound(w, r)
		}
	}))
	defer srv.Close()

	loc, err := url.Parse(srv.URL + "/rootDesc.xml")
	if err != nil {
		t.Fatalf("failed to parse URL: %v", err)
	}

	client, err := upnp.NewClient(context.Background(), upnp.WithURL(loc))
	if err != nil {
		t.Fatalf("failed to create client: %v", err)
	}

	if err := client.AddPortMapping(context.Background(), &upnp.PortMapping{
		ExternalPort:   443,
		Protocol:       upnp.Protocol(upnp.ProtocolTCP),
		InternalPort:   443,
		InternalClient: net.ParseIP("192.168.0.11"),
		Enabled:        true,
	}); err != nil {
		t.Fatalf("failed to add port mapping: %v", err)
	}

	expected := `"urn:schemas-upnp-org:service:WANIPConnection:1#AddPortMapping"`
	mu.Lock()
	defer mu.Unlock()
	if len(soapActions) != 1 || soapActions[0] != expected {
		t.Fatalf("expected exactly SOAP action %s, got %v", expected, soapActions)
	}

	serviceIP, err := client.GetServiceIPAddress(context.Background())
	if err != nil {
		t.Fatalf("failed to get service IP address: %v", err)
	}

	if !serviceIP.IsLoopback() {
		t.Fatalf("expected the service IP address of %s, got %v", loc, serviceIP)
	}

	if sourceIP, err := client.GetSourceIPAddress(context.Background()); err != nil {
		t.Fatalf("failed to get source IP address: %v", err)
	} else if !sourceIP.IsLoopback() {
		t.Fatalf("expected a loopback source IP address to reach %s, got %v", loc, sourceIP)
	}
}

func TestNewClientWithURLWithoutConnectionService(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/xml")
		_, _ = w.Write([]byte(`<?xml version="1.0"?>
<root xmlns="urn:schemas-upnp-org:device-1-0">
	<specVersion><major>1</major><minor>0</minor></specVersion>
	<device>
		<deviceType>urn:schemas-upnp-org:device:MediaServer:1</deviceType>
		<UDN>uuid:00000000-0000-0000-0000-000000000004</UDN>
	</device>
</root>`))
	}))
	defer srv.Close()

	loc, err := url.Parse(srv.URL + "/rootDesc.xml")
	if err != nil {
		t.Fatalf("failed to parse URL: %v", err)
	}

	if _, err := upnp.NewClient(context.Background(), upnp.WithURL(loc)); !errors.Is(err, upnp.ErrNoClients) {
		t.Fatalf("expected %v, got %v", upnp.ErrNoClients, err)
	}
}

func TestNewClientWithURLUnreachable(t *testing.T) {
	srv := httptest.NewServer(http.NotFoundHandler())
	defer srv.Close()

	loc, err := url.Parse(srv.URL + "/rootDesc.xml")
	if err != nil {
		t.Fatalf("failed to parse URL: %v", err)
	}

	if _, err := upnp.NewClient(context.Background(), upnp.WithURL(loc)); err == nil || errors.Is(err, upnp.ErrNoClients) {
		t.Fatalf("expected an error getting %s, got %v", loc, err)
	}
}
