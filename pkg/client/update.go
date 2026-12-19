package client

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"

	"github.com/cpu/goacmedns"
)

// updateTXT sends the challenge TXT to the acme-dns server.
//
// Besides the smbind credentials (X-Api-User / X-Api-Key) the request carries
// the site's fully qualified domain ("domain" field): the server verifies
// that the smbind user may modify the zone containing the site AND that the
// site's _acme-challenge record CNAMEs to this account's subdomain label.
// The label alone is never sufficient - see the server README,
// "Permission model".
func (c *AcmednsClient) updateTXT(acct goacmedns.Account, siteDomain, token string) error {
	body := struct {
		Subdomain string `json:"subdomain"`
		Domain    string `json:"domain"`
		Txt       string `json:"txt"`
	}{
		Subdomain: acct.SubDomain,
		Domain:    siteDomain,
		Txt:       token,
	}
	data, err := json.Marshal(body)
	if err != nil {
		return fmt.Errorf("failed to marshal update: %w", err)
	}

	url := strings.TrimSuffix(acct.ServerURL, "/") + "/update"
	req, err := http.NewRequest(http.MethodPost, url, bytes.NewReader(data))
	if err != nil {
		return fmt.Errorf("failed to create request: %w", err)
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("X-Api-User", acct.Username)
	req.Header.Set("X-Api-Key", acct.Password)
	c.Debug(fmt.Sprintf("POST %s subdomain=%s domain=%s", url, acct.SubDomain, siteDomain))

	httpClient := &http.Client{Timeout: 30 * time.Second}
	resp, err := httpClient.Do(req)
	if err != nil {
		return fmt.Errorf("failed to reach acme-dns server: %w", err)
	}
	defer func() { _ = resp.Body.Close() }()
	respBody, err := io.ReadAll(resp.Body)
	if err != nil {
		return fmt.Errorf("failed to read response: %w", err)
	}
	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("acme-dns server rejected the update: HTTP %d: %s",
			resp.StatusCode, strings.TrimSpace(string(respBody)))
	}
	return nil
}
