package network

import (
	"context"
	"fmt"
	"net"
	"os/exec"
	"strings"
	"sync"
	"syscall"
	"time"

	"nearmitra-windows-app/protocols/models"
)

func (r *discoveryRun) sendUDP(address string, payload []byte) {
	r.sendUDPContext(r.ctx, address, payload)
}
func (r *discoveryRun) sendUDPContext(ctx context.Context, address string, payload []byte) {
	c, owned, err := r.dial(ctx, "udp4", address, time.Second)
	if err != nil {
		return
	}
	defer owned.Close()
	_ = c.SetWriteDeadline(time.Now().Add(time.Second))
	if ctx.Err() == nil && r.ctx.Err() == nil {
		_, _ = c.Write(payload)
	}
}

// The sole admitted scan owns its bounded worker pool through actual return.
// Queued targets are discarded after cancellation, never carried to a new run.
func (ds *DiscoveryService) scanLAN(r *discoveryRun) {
	if r.ctx.Err() != nil {
		return
	}
	localIP := r.ports.localIP()
	prefixes := r.ports.prefixes()
	for _, prefix := range prefixes {
		if r.ctx.Err() != nil {
			return
		}
		ds.parseARPForRun(r, localIP, prefix)
		jobs := make(chan string, 254)
		var workers sync.WaitGroup
		for i := 0; i < 64; i++ {
			workers.Add(1)
			go func() {
				defer workers.Done()
				for {
					select {
					case <-r.ctx.Done():
						return
					case target, ok := <-jobs:
						if !ok || r.ctx.Err() != nil {
							return
						}
						if target != localIP {
							ds.scanTarget(r, target)
						}
					}
				}
			}()
		}
	queue:
		for i := 1; i <= 254; i++ {
			select {
			case <-r.ctx.Done():
				break queue
			case jobs <- fmt.Sprintf("%s%d", prefix, i):
			}
		}
		close(jobs)
		workers.Wait()
		if r.ctx.Err() != nil {
			return
		}
		ds.parseARPForRun(r, localIP, prefix)
	}
	ds.mu.RLock()
	if !ds.validRunLocked(r) {
		ds.mu.RUnlock()
		return
	}
	cb := ds.onLANUpdate
	snapshot := make([]*models.LANDevice, 0, len(ds.lanDevices))
	for _, d := range ds.lanDevices {
		copy := *d
		copy.OpenPorts = append([]int(nil), d.OpenPorts...)
		snapshot = append(snapshot, &copy)
	}
	ds.mu.RUnlock()
	if cb != nil {
		cb(snapshot)
	} // Already admitted; retained until callback returns.
}

func (ds *DiscoveryService) scanTarget(r *discoveryRun, ip string) {
	if r.ctx.Err() != nil {
		return
	}
	start := time.Now()
	nearby := false
	var ports []int
	name := "Connected Device (" + ip + ")"
	kind := "phone"
	emoji := ""
	if c, owned, err := r.dial(r.ctx, "tcp", net.JoinHostPort(ip, fmt.Sprint(models.TransferPort)), 250*time.Millisecond); err == nil {
		nearby = true
		ports = append(ports, models.TransferPort)
		name = "NearMitra Device (" + ip + ")"
		h, err := exchangePeerHelloContext(r.ctx, c)
		_ = owned.Close()
		if err == nil && r.ctx.Err() == nil {
			name, emoji = helloName(h), helloAvatar(h)
			ds.registerPeerHelloForRun(r, h, ip)
		}
	}
	if r.ctx.Err() != nil {
		return
	}
	if _, owned, err := r.dial(r.ctx, "tcp", net.JoinHostPort(ip, "80"), 120*time.Millisecond); err == nil {
		_ = owned.Close()
		ports = append(ports, 80)
	}
	if r.ctx.Err() != nil {
		return
	}
	if nearby || len(ports) > 0 {
		ms := int(time.Since(start).Milliseconds())
		if ms < 1 {
			ms = 1
		}
		if strings.HasSuffix(ip, ".1") {
			name = "Wi-Fi Router / Gateway"
			kind = "router"
		}
		ds.addLANDeviceForRun(r, ip, name, "", kind, ms, ports, nearby, emoji)
	}
}

func discoveryARP(parent context.Context) (string, error) {
	ctx, cancel := context.WithTimeout(parent, 2*time.Second)
	defer cancel()
	cmd := exec.CommandContext(ctx, "arp", "-a")
	cmd.SysProcAttr = &syscall.SysProcAttr{HideWindow: true}
	cmd.WaitDelay = 250 * time.Millisecond
	out, err := cmd.Output()
	return string(out), err
}

func (ds *DiscoveryService) parseARPForRun(r *discoveryRun, localIP, prefix string) {
	if r.ctx.Err() != nil {
		return
	}
	out, err := r.ports.arp(r.ctx)
	if err != nil || r.ctx.Err() != nil {
		return
	}
	for _, line := range strings.Split(out, "\n") {
		if r.ctx.Err() != nil {
			return
		}
		fields := strings.Fields(line)
		if len(fields) < 3 {
			continue
		}
		ip, mac, entry := fields[0], fields[1], fields[2]
		if entry != "dynamic" || !strings.HasPrefix(ip, prefix) || ip == localIP {
			continue
		}
		name, kind, nearby, emoji := "Connected Device ("+ip+")", "phone", false, ""
		ds.mu.RLock()
		for _, p := range ds.peers {
			if p.IP == ip && p.Name != "" {
				name, nearby, emoji = p.Name, true, p.AvatarEmoji
				break
			}
		}
		ds.mu.RUnlock()
		if !nearby {
			if strings.HasSuffix(ip, ".1") {
				name, kind = "Wi-Fi Router / Gateway", "router"
			} else if strings.HasPrefix(mac, "6c-4f") || strings.HasPrefix(mac, "e0-0a") || strings.HasPrefix(mac, "62-84") {
				name = "Smartphone / Host (" + ip + ")"
			}
		}
		ds.addLANDeviceForRun(r, ip, name, mac, kind, 3, []int{}, nearby, emoji)
	}
}
