package main

import "strings"

// token check would go here
func checkSignature(authHeader string) bool {
	if authHeader == "" {
		return false
	}
	return strings.HasPrefix(authHeader, "Bearer ")
}

// blacklist not best method in practice but this is just for simulating a check for something similar
func checkBlacklist(ip string) bool {
	badIPs := []string{"192.168.1.100", "10.0.0.5"}
	for _, bad := range badIPs {
		if strings.Contains(ip, bad) {
			return false
		}
	}
	return true
}