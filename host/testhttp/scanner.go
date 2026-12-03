// Package testhttp provides HTTP fixtures shared by the host and CLI tests.
package testhttp

import (
	"fmt"
	"net/http"
	"testing"
	"time"
)

// RequireScannerIgnored sends the Studio start page probe over loopback and
// checks that it neither reaches the request recorder nor receives a route.
func RequireScannerIgnored(t testing.TB, origin string, count func() int) {
	t.Helper()
	client := &http.Client{Timeout: 5 * time.Second, CheckRedirect: func(*http.Request, []*http.Request) error {
		return http.ErrUseLastResponse
	}}
	if err := probeScanner(client, origin, count); err != nil {
		t.Fatal(err)
	}
}

func probeScanner(client *http.Client, origin string, count func() int) error {
	before := count()
	req, err := http.NewRequest(http.MethodGet, origin+"/", nil)
	if err != nil {
		return err
	}
	req.Header.Set("User-Agent", "SunholoHome/1.0")
	resp, err := client.Do(req)
	if err != nil {
		return fmt.Errorf("scanner probe: %w", err)
	}
	resp.Body.Close()
	if after := count(); after != before {
		return fmt.Errorf("scanner probe changed the request count: %d -> %d", before, after)
	}
	if resp.StatusCode != http.StatusNotFound {
		return fmt.Errorf("scanner probe status = %d, want 404", resp.StatusCode)
	}
	return nil
}
