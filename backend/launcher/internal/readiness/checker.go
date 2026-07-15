package readiness

import (
	"fmt"
	"log"
	"net"
	"net/http"
	"time"
)

const (
	HealthEndpointFormat = "http://127.0.0.1:%d/health"
	GenericEndpointFormat = "http://127.0.0.1:%d/"
)

type Checker struct {
	Timeout time.Duration
	Poll    time.Duration
}

func NewChecker(timeoutSec int) *Checker {
	if timeoutSec <= 0 {
		timeoutSec = 30
	}
	return &Checker{
		Timeout: time.Duration(timeoutSec) * time.Second,
		Poll:    1 * time.Second,
	}
}

func (c *Checker) WaitForHealthEndpoint(label string, port int) error {
	deadline := time.Now().Add(c.Timeout)
	url := fmt.Sprintf(HealthEndpointFormat, port)
	client := &http.Client{Timeout: 2 * time.Second}

	for time.Now().Before(deadline) {
		resp, err := client.Get(url)
		if err == nil {
			resp.Body.Close()
			log.Printf("[readiness] %s is ready (health endpoint responded)", label)
			return nil
		}
		time.Sleep(c.Poll)
	}

	return fmt.Errorf("readiness timeout: %s health endpoint at %s did not respond within %v", label, url, c.Timeout)
}

func (c *Checker) WaitForGeneric(label string, port int) error {
	deadline := time.Now().Add(c.Timeout)
	url := fmt.Sprintf(GenericEndpointFormat, port)
	client := &http.Client{Timeout: 2 * time.Second}

	for time.Now().Before(deadline) {
		resp, err := client.Get(url)
		if err == nil {
			resp.Body.Close()
			log.Printf("[readiness] %s is ready (responding on port %d)", label, port)
			return nil
		}
		time.Sleep(c.Poll)
	}

	return fmt.Errorf("readiness timeout: %s did not respond on port %d within %v", label, port, c.Timeout)
}

func ValidatePortRelease(ports []int) error {
	var held []int
	for _, port := range ports {
		addr := fmt.Sprintf("127.0.0.1:%d", port)
		conn, err := net.DialTimeout("tcp", addr, 1*time.Second)
		if err == nil {
			conn.Close()
			held = append(held, port)
		}
	}
	if len(held) > 0 {
		return fmt.Errorf("ports still in use: %v", held)
	}
	return nil
}
