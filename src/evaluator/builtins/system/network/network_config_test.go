package network

import (
	"reflect"
	"testing"
)

func TestParseLinuxIPv4GatewaySelectsLowestMetricDefault(t *testing.T) {
	routes := `Iface Destination Gateway Flags RefCnt Use Metric Mask MTU Window IRTT
eth0 0002A8C0 0102A8C0 0003 0 0 50 00FFFFFF 0 0 0
eth0 00000000 0102A8C0 0003 0 0 20 00000000 0 0 0
eth1 00000000 0101A8C0 0003 0 0 5 00000000 0 0 0
eth2 00000000 00000000 0001 0 0 1 00000000 0 0 0
`

	gateway, ok := parseLinuxIPv4Gateway(routes)
	if !ok || gateway != "192.168.1.1" {
		t.Fatalf("parseLinuxIPv4Gateway() = (%q, %t), want (192.168.1.1, true)", gateway, ok)
	}
}

func TestParseLinuxIPv4GatewayRequiresGatewayDefaultRoute(t *testing.T) {
	routes := `Iface Destination Gateway Flags RefCnt Use Metric Mask MTU Window IRTT
eth0 00000000 0102A8C0 0001 0 0 1 00000000 0 0 0
eth0 00000000 0102A8C0 0003 0 0 1 00FFFFFF 0 0 0
`

	if gateway, ok := parseLinuxIPv4Gateway(routes); ok {
		t.Fatalf("parseLinuxIPv4Gateway() = (%q, true), want no gateway", gateway)
	}
}

func TestParseLinuxIPv6GatewaySelectsLowestMetricDefault(t *testing.T) {
	routes := `00000000000000000000000000000000 00 00000000000000000000000000000000 00 fe800000000000000000000000000002 00000014 00000000 00000000 00000001 eth0
00000000000000000000000000000000 00 00000000000000000000000000000000 00 fe800000000000000000000000000001 00000003 00000000 00000000 00000001 eth1
`

	gateway, ok := parseLinuxIPv6Gateway(routes)
	if !ok || gateway != "fe80::1%eth1" {
		t.Fatalf("parseLinuxIPv6Gateway() = (%q, %t), want (fe80::1%%eth1, true)", gateway, ok)
	}
}

func TestParseLinuxDNSServers(t *testing.T) {
	config := `# resolver configuration
nameserver 192.0.2.53
nameserver 2001:db8::53 ; secondary
nameserver invalid-address
nameserver 192.0.2.53
search example.test
`

	want := []string{"192.0.2.53", "2001:db8::53"}
	if servers := parseLinuxDNSServers(config); !reflect.DeepEqual(servers, want) {
		t.Fatalf("parseLinuxDNSServers() = %#v, want %#v", servers, want)
	}
}

func TestNetworkConfigRejectsUnsupportedOS(t *testing.T) {
	if _, err := networkGatewayForOS("windows"); err == nil {
		t.Fatal("networkGatewayForOS(windows) should report unsupported")
	}
	if _, err := dnsServersForOS("darwin"); err == nil {
		t.Fatal("dnsServersForOS(darwin) should report unsupported")
	}
}
