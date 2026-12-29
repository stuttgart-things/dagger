package main

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"strings"
)

// AssignIP assigns a specific IP address to a cluster. It OVERWRITES an
// existing assignment, reserve-ip with --ip does not.
func (c *Clusterbook) AssignIP(
	ctx context.Context,
	// clusterbook server address (e.g. "localhost:8080")
	server string,
	// network key (e.g. "10.31.103")
	networkKey string,
	// full IP address (e.g. "10.31.103.5")
	ip string,
	// cluster name
	cluster string,
	// status (PENDING or ASSIGNED)
	status string,
	// create a DNS record for this assignment
	// +optional
	createDns bool,
	// TTL in seconds after which the assignment is reclaimed (0 = permanent)
	// +optional
	leaseDurationSeconds int,
) (string, error) {
	return c.request(ctx, http.MethodPost, server, map[string]any{
		"ip":                     ip,
		"cluster":                cluster,
		"status":                 status,
		"create_dns":             createDns,
		"lease_duration_seconds": leaseDurationSeconds,
	}, "networks", networkKey, "assign")
}

// RenewIP extends the lease of an assigned IP address
func (c *Clusterbook) RenewIP(
	ctx context.Context,
	// clusterbook server address (e.g. "localhost:8080")
	server string,
	// network key (e.g. "10.31.103")
	networkKey string,
	// full IP address (e.g. "10.31.103.5")
	ip string,
	// TTL in seconds from now after which the assignment is reclaimed
	leaseDurationSeconds int,
) (string, error) {
	return c.request(ctx, http.MethodPost, server, map[string]any{
		"lease_duration_seconds": leaseDurationSeconds,
	}, "networks", networkKey, "ips", ip, "renew")
}

// ReleaseIP releases an IP address back to the available pool
func (c *Clusterbook) ReleaseIP(
	ctx context.Context,
	// clusterbook server address (e.g. "localhost:8080")
	server string,
	// network key (e.g. "10.31.103")
	networkKey string,
	// full IP address (e.g. "10.31.103.5")
	ip string,
) (string, error) {
	return c.request(ctx, http.MethodPost, server, map[string]any{"ip": ip}, "networks", networkKey, "release")
}

// AddIPs adds IPs to an existing network
func (c *Clusterbook) AddIPs(
	ctx context.Context,
	// clusterbook server address (e.g. "localhost:8080")
	server string,
	// network key (e.g. "10.31.103")
	networkKey string,
	// list of last-octet IPs to add (e.g. ["11","12","13"])
	ips []string,
) (string, error) {
	return c.request(ctx, http.MethodPost, server, map[string]any{"ips": ips}, "networks", networkKey, "ips", "add")
}

// DeleteIP removes an IP from a network
func (c *Clusterbook) DeleteIP(
	ctx context.Context,
	// clusterbook server address (e.g. "localhost:8080")
	server string,
	// network key (e.g. "10.31.103")
	networkKey string,
	// last-octet IP to delete (e.g. "5")
	ip string,
) (string, error) {
	return c.request(ctx, http.MethodDelete, server, nil, "networks", networkKey, "ips", ip)
}

// reservation is the answer of ReserveIP. It is the same for a new and a
// reused address, so callers do not have to know which one they got.
type reservation struct {
	Cluster string `json:"cluster"`
	Digit   string `json:"digit"`
	IP      string `json:"ip"`
	Reused  bool   `json:"reused"`
	Status  string `json:"status"`
}

// ReserveIP allocates a free IP in a network to a cluster, optionally with its
// wildcard DNS record.
//
// IDEMPOTENT ON PURPOSE. The plain endpoint hands out a new address on every
// call, so a retry would leak an IP and a DNS record without any failure. If
// the cluster already holds an address in this network, that one is returned:
// with --create-dns its record is written again, with a lease it is renewed.
func (c *Clusterbook) ReserveIP(
	ctx context.Context,
	// clusterbook server address ("host:port" for http, or a full https:// URL)
	server string,
	// network key (e.g. "10.31.103")
	networkKey string,
	// cluster name -- also the label of the wildcard record, *.{cluster}.{zone}
	cluster string,
	// status to record
	// +optional
	// +default="ASSIGNED"
	status string,
	// create the wildcard DNS record for this assignment
	// +optional
	createDns bool,
	// TTL in seconds after which the assignment is reclaimed (0 = permanent)
	// +optional
	leaseDurationSeconds int,
	// Full IP address to reserve instead of any free one. Fails if another cluster holds it
	// +optional
	ip string,
) (string, error) {
	if cluster == "" {
		return "", errors.New("cluster is required")
	}

	held, err := c.heldIP(ctx, server, networkKey, cluster, ip)
	if err != nil {
		return "", err
	}
	if held != nil {
		if createDns {
			// Edit instead of assign: it keeps the lease.
			held.Status = strings.TrimSuffix(held.Status, ":DNS") + ":DNS"
			if _, err := c.request(ctx, http.MethodPut, server, map[string]any{
				"cluster":    cluster,
				"status":     held.Status,
				"create_dns": true,
			}, "networks", networkKey, "ips", held.Digit); err != nil {
				return "", fmt.Errorf("%s: %w", held.IP, err)
			}
		}
		if leaseDurationSeconds > 0 {
			if _, err := c.RenewIP(ctx, server, networkKey, held.IP, leaseDurationSeconds); err != nil {
				return "", fmt.Errorf("renew %s: %w", held.IP, err)
			}
		}
		return marshal(held)
	}

	body := map[string]any{
		"cluster":                cluster,
		"status":                 status,
		"create_dns":             createDns,
		"lease_duration_seconds": leaseDurationSeconds,
	}
	if ip != "" {
		body["ip"] = ip
	}
	raw, err := c.request(ctx, http.MethodPost, server, body, "networks", networkKey, "reserve")
	if err != nil {
		return "", err
	}
	var reserved reservation
	if err := json.Unmarshal([]byte(raw), &reserved); err != nil {
		return "", fmt.Errorf("reserve returned unparsable body %q: %w", raw, err)
	}
	if ip != "" && reserved.IP != ip {
		return "", fmt.Errorf("server reserved %s instead of %s: it is too old to reserve a specific address", reserved.IP, ip)
	}
	return marshal(&reserved)
}

// heldIP returns the address the cluster holds in the network, or nil. If it
// holds several, it is the first one of the network, or the given one.
func (c *Clusterbook) heldIP(ctx context.Context, server, networkKey, cluster, ip string) (*reservation, error) {
	raw, err := c.GetNetworkIPs(ctx, server, networkKey)
	if err != nil {
		return nil, err
	}
	var addresses []reservation
	if err := json.Unmarshal([]byte(raw), &addresses); err != nil {
		return nil, fmt.Errorf("network returned unparsable body %q: %w", raw, err)
	}

	for _, address := range addresses {
		if address.Cluster == cluster && address.Status != "" && (ip == "" || ip == address.IP) {
			address.Reused = true
			return &address, nil
		}
	}
	return nil, nil
}

func marshal(r *reservation) (string, error) {
	out, err := json.Marshal(r)
	return string(out), err
}
