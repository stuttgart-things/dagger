package main

import (
	"context"
	"net/http"
)

// GetZone returns the DNS providers of the server and their zones
func (c *Clusterbook) GetZone(
	ctx context.Context,
	// clusterbook server address (e.g. "localhost:8080")
	server string,
) (string, error) {
	return c.request(ctx, http.MethodGet, server, nil, "zone")
}

// ListNetworks returns all network pools with their stats
func (c *Clusterbook) ListNetworks(
	ctx context.Context,
	// clusterbook server address (e.g. "localhost:8080")
	server string,
) (string, error) {
	return c.request(ctx, http.MethodGet, server, nil, "networks")
}

// GetNetworkIPs returns all IPs in a network with their status and cluster info
func (c *Clusterbook) GetNetworkIPs(
	ctx context.Context,
	// clusterbook server address (e.g. "localhost:8080")
	server string,
	// network key (e.g. "10.31.103")
	networkKey string,
) (string, error) {
	return c.request(ctx, http.MethodGet, server, nil, "networks", networkKey, "ips")
}

// CreateNetwork creates a new network with a flat list of IPs
func (c *Clusterbook) CreateNetwork(
	ctx context.Context,
	// clusterbook server address (e.g. "localhost:8080")
	server string,
	// network prefix (e.g. "10.31.103")
	network string,
	// list of last-octet IPs (e.g. ["3","4","5"])
	ips []string,
) (string, error) {
	body := map[string]any{
		"network": network,
		"ips":     ips,
	}
	return c.request(ctx, http.MethodPost, server, body, "networks")
}

// CreateNetworkFromCidr creates a new network from CIDR notation
func (c *Clusterbook) CreateNetworkFromCidr(
	ctx context.Context,
	// clusterbook server address (e.g. "localhost:8080")
	server string,
	// CIDR notation (e.g. "10.31.103.0/24")
	cidr string,
	// reserved last-octet IPs to exclude (e.g. ["1"] for gateway)
	// +optional
	reserved []string,
) (string, error) {
	body := map[string]any{
		"cidr": cidr,
	}
	if len(reserved) > 0 {
		body["reserved"] = reserved
	}
	return c.request(ctx, http.MethodPost, server, body, "networks", "cidr")
}

// DeleteNetwork deletes a network pool
func (c *Clusterbook) DeleteNetwork(
	ctx context.Context,
	// clusterbook server address (e.g. "localhost:8080")
	server string,
	// network key (e.g. "10.31.103")
	networkKey string,
) (string, error) {
	return c.request(ctx, http.MethodDelete, server, nil, "networks", networkKey)
}
