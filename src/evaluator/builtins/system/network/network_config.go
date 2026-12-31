package network

import (
	"bufio"
	"encoding/hex"
	"errors"
	"fmt"
	"net"
	"os"
	"runtime"
	"strconv"
	"strings"
)

func getNetworkGateway() (string, error) {
	return networkGatewayForOS(runtime.GOOS)
}

func networkGatewayForOS(goos string) (string, error) {
	if goos != "linux" {
		return "", fmt.Errorf("unsupported on %s (only Linux is supported)", goos)
	}

	var readErrors []string
	if routes, err := os.ReadFile("/proc/net/route"); err == nil {
		if gateway, ok := parseLinuxIPv4Gateway(string(routes)); ok {
			return gateway, nil
		}
	} else {
		readErrors = append(readErrors, "IPv4 routes: "+err.Error())
	}

	if routes, err := os.ReadFile("/proc/net/ipv6_route"); err == nil {
		if gateway, ok := parseLinuxIPv6Gateway(string(routes)); ok {
			return gateway, nil
		}
	} else {
		readErrors = append(readErrors, "IPv6 routes: "+err.Error())
	}

	if len(readErrors) > 0 {
		return "", fmt.Errorf("no default gateway found (%s)", strings.Join(readErrors, "; "))
	}
	return "", errors.New("no default gateway found")
}

func getDNSServers() ([]string, error) {
	return dnsServersForOS(runtime.GOOS)
}

func dnsServersForOS(goos string) ([]string, error) {
	if goos != "linux" {
		return nil, fmt.Errorf("unsupported on %s (only Linux is supported)", goos)
	}

	config, err := os.ReadFile("/etc/resolv.conf")
	if err != nil {
		return nil, fmt.Errorf("could not read /etc/resolv.conf: %w", err)
	}
	return parseLinuxDNSServers(string(config)), nil
}

func parseLinuxIPv4Gateway(routes string) (string, bool) {
	scanner := bufio.NewScanner(strings.NewReader(routes))
	var gateway string
	bestMetric := uint64(^uint64(0))

	for scanner.Scan() {
		fields := strings.Fields(scanner.Text())
		if len(fields) < 8 {
			continue
		}

		destination, err := strconv.ParseUint(fields[1], 16, 32)
		if err != nil || destination != 0 {
			continue
		}
		gatewayValue, err := strconv.ParseUint(fields[2], 16, 32)
		if err != nil || gatewayValue == 0 {
			continue
		}
		flags, err := strconv.ParseUint(fields[3], 16, 32)
		if err != nil || flags&0x3 != 0x3 {
			continue
		}
		mask, err := strconv.ParseUint(fields[7], 16, 32)
		if err != nil || mask != 0 {
			continue
		}
		metric, err := strconv.ParseUint(fields[6], 10, 64)
		if err != nil || metric >= bestMetric {
			continue
		}

		gateway = net.IPv4(
			byte(gatewayValue),
			byte(gatewayValue>>8),
			byte(gatewayValue>>16),
			byte(gatewayValue>>24),
		).String()
		bestMetric = metric
	}
	return gateway, gateway != ""
}

func parseLinuxIPv6Gateway(routes string) (string, bool) {
	scanner := bufio.NewScanner(strings.NewReader(routes))
	var gateway string
	bestMetric := uint64(^uint64(0))

	for scanner.Scan() {
		fields := strings.Fields(scanner.Text())
		if len(fields) < 10 || fields[0] != strings.Repeat("0", 32) || fields[1] != "00" {
			continue
		}

		nextHop, err := hex.DecodeString(fields[4])
		if err != nil || len(nextHop) != net.IPv6len || isZeroAddress(nextHop) {
			continue
		}
		metric, err := strconv.ParseUint(fields[5], 16, 64)
		if err != nil || metric >= bestMetric {
			continue
		}
		flags, err := strconv.ParseUint(fields[8], 16, 32)
		if err != nil || flags&0x1 == 0 {
			continue
		}

		ip := net.IP(nextHop)
		gateway = ip.String()
		if ip.IsLinkLocalUnicast() && fields[9] != "" {
			gateway += "%" + fields[9]
		}
		bestMetric = metric
	}
	return gateway, gateway != ""
}

func isZeroAddress(address []byte) bool {
	for _, octet := range address {
		if octet != 0 {
			return false
		}
	}
	return true
}

func parseLinuxDNSServers(config string) []string {
	scanner := bufio.NewScanner(strings.NewReader(config))
	servers := make([]string, 0, 3)
	seen := make(map[string]struct{})

	for scanner.Scan() {
		line := scanner.Text()
		if comment := strings.IndexAny(line, "#;"); comment >= 0 {
			line = line[:comment]
		}
		fields := strings.Fields(line)
		if len(fields) < 2 || !strings.EqualFold(fields[0], "nameserver") {
			continue
		}
		ip := net.ParseIP(fields[1])
		if ip == nil {
			continue
		}
		server := ip.String()
		if _, exists := seen[server]; exists {
			continue
		}
		seen[server] = struct{}{}
		servers = append(servers, server)
	}
	return servers
}
