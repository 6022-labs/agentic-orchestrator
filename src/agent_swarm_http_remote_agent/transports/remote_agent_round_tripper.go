package transports

import (
	"errors"
	"fmt"
	"net"
	"net/http"
	"net/netip"
	"syscall"
	"time"

	"github.com/6022-labs/agentic-orchestrator/src/agent_swarm_http_remote_agent/settings"
)

var ErrRemoteAgentAddressRefused = errors.New("remote agent calls refuse a non-public address")

// ErrRemoteAgentInsecureScheme refuses plain http, which would hand PAYMENT-SIGNATURE to anyone on the path.
var ErrRemoteAgentInsecureScheme = errors.New("remote agent calls refuse plain http")

// nonPublicPrefixes are ranges the netip predicates miss, including v6 forms that can embed a private v4.
var nonPublicPrefixes = []netip.Prefix{
	netip.MustParsePrefix("0.0.0.0/8"),
	netip.MustParsePrefix("100.64.0.0/10"),
	netip.MustParsePrefix("192.0.0.0/24"),
	netip.MustParsePrefix("198.18.0.0/15"),
	netip.MustParsePrefix("240.0.0.0/4"),
	netip.MustParsePrefix("64:ff9b::/96"),
	netip.MustParsePrefix("64:ff9b:1::/48"),
	netip.MustParsePrefix("2001::/32"),
	netip.MustParsePrefix("2002::/16"),
	netip.MustParsePrefix("fec0::/10"),
}

// RemoteAgentRoundTripper calls agents over https on public addresses only, unless private networks are allowed.
type RemoteAgentRoundTripper struct {
	base                 *http.Transport
	allowPrivateNetworks bool
}

func NewRemoteAgentRoundTripper(remoteAgentSettings *settings.RemoteAgentSettings) *RemoteAgentRoundTripper {
	t := &RemoteAgentRoundTripper{allowPrivateNetworks: remoteAgentSettings.AllowPrivateNetworks}
	dialer := &net.Dialer{Timeout: time.Duration(remoteAgentSettings.RequestTimeoutSeconds) * time.Second}
	if !remoteAgentSettings.AllowPrivateNetworks {
		dialer.Control = t.refuseNonPublic
	}
	t.base = http.DefaultTransport.(*http.Transport).Clone()
	t.base.DialContext = dialer.DialContext
	// A proxy would be dialed instead of the agent, bypassing the address check.
	t.base.Proxy = nil
	return t
}

func (t *RemoteAgentRoundTripper) RoundTrip(req *http.Request) (*http.Response, error) {
	// Plain http stays for agents sharing a local network, the only place it cannot be read in transit.
	if !t.allowPrivateNetworks && req.URL.Scheme != "https" {
		return nil, fmt.Errorf("%w: %s", ErrRemoteAgentInsecureScheme, req.URL.Host)
	}
	return t.base.RoundTrip(req)
}

// refuseNonPublic checks the address actually dialed, after DNS, so a rebinding hostname cannot slip through.
func (t *RemoteAgentRoundTripper) refuseNonPublic(_ string, address string, _ syscall.RawConn) error {
	addressPort, err := netip.ParseAddrPort(address)
	if err != nil {
		return fmt.Errorf("%w: %s", ErrRemoteAgentAddressRefused, address)
	}
	if ip := addressPort.Addr(); !t.isPublic(ip) {
		return fmt.Errorf("%w: %s", ErrRemoteAgentAddressRefused, ip.Unmap())
	}
	return nil
}

func (t *RemoteAgentRoundTripper) isPublic(ip netip.Addr) bool {
	ip = ip.Unmap()
	if !ip.IsValid() || ip.IsUnspecified() || ip.IsLoopback() || ip.IsPrivate() || ip.IsMulticast() ||
		ip.IsLinkLocalUnicast() || ip.IsLinkLocalMulticast() || ip.IsInterfaceLocalMulticast() {
		return false
	}
	for _, prefix := range nonPublicPrefixes {
		if prefix.Contains(ip) {
			return false
		}
	}
	return true
}
