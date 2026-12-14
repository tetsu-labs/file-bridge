package main

import (
	"net"
	"sort"
	"strings"
	"time"
)

// Only actual, active, private IPv4 interfaces are eligible. Never trust a
// request-supplied Host or forwarded address to discover a new endpoint.
func lanHosts(port string, addresses []net.IP) map[string]bool {
	h := map[string]bool{"127.0.0.1:" + port: true, "localhost:" + port: true}
	for _, ip := range addresses {
		if ip.To4() != nil && !ip.IsLoopback() && (ip.IsPrivate() || ip.IsLinkLocalUnicast()) {
			h[net.JoinHostPort(ip.String(), port)] = true
		}
	}
	return h
}
func discoverHosts(port string) (map[string]bool, error) {
	interfaces, err := net.Interfaces()
	if err != nil {
		return nil, err
	}
	var ips []net.IP
	for _, i := range interfaces {
		if i.Flags&net.FlagUp == 0 || i.Flags&net.FlagLoopback != 0 {
			continue
		}
		addresses, e := i.Addrs()
		if e != nil {
			continue
		}
		for _, v := range addresses {
			ip, _, e := net.ParseCIDR(v.String())
			if e == nil {
				ips = append(ips, ip)
			}
		}
	}
	return lanHosts(port, ips), nil
}
func (a *app) hostSnapshot() map[string]bool {
	a.hostsMu.RLock()
	defer a.hostsMu.RUnlock()
	return a.hosts
} // published maps are immutable
func (a *app) updateHosts() {
	h, e := discoverHosts(a.port)
	if e != nil {
		return
	}
	a.hostsMu.Lock()
	a.hosts = h
	a.hostsMu.Unlock()
}
func (a *app) watchHosts(stop <-chan struct{}) {
	t := time.NewTicker(5 * time.Second)
	defer t.Stop()
	for {
		select {
		case <-stop:
			return
		case <-t.C:
			a.updateHosts()
		}
	}
}
func (a *app) connectionURLs() []string {
	urls := []string{}
	for h := range a.hostSnapshot() {
		if !strings.HasPrefix(h, "127.") && !strings.HasPrefix(h, "localhost:") {
			urls = append(urls, a.baseScheme()+"://"+h)
		}
	}
	sort.Slice(urls, func(i, j int) bool { // link-local fallback last
		x, y := strings.Contains(urls[i], "://169.254."), strings.Contains(urls[j], "://169.254.")
		if x != y {
			return !x
		}
		return urls[i] < urls[j]
	})
	return urls
}
