package servers

import (
	"context"
	"fmt"
	"net"
	"strconv"
)

func listenLoopback(host string, startPort, attempts int) (net.Listener, int, error) {
	var last error
	for i := range attempts {
		port := startPort + i
		var lc net.ListenConfig
		ln, err := lc.Listen(context.Background(), "tcp", net.JoinHostPort(host, strconv.Itoa(port)))
		if err != nil {
			last = err
			continue
		}
		return ln, port, nil
	}
	endPort := startPort + attempts - 1
	if last == nil {
		return nil, 0, fmt.Errorf("unable to bind %s:%d-%d", host, startPort, endPort)
	}
	return nil, 0, fmt.Errorf("unable to bind %s:%d-%d after %d attempts: %w", host, startPort, endPort, attempts, last)
}
