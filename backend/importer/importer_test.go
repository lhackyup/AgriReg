package importer

import (
	"testing"
)

func TestValidateDownloadURL(t *testing.T) {
	// Test valid trusted URLs
	validURLs := []string{
		"https://www.dati.salute.gov.it/dataset/fitosanitari.jsp",
		"https://dati.salute.gov.it/sites/default/files/opendata/PROD_FTS_6_2024.csv",
		"https://data.eppo.int/download/codes.xml",
		"https://raw.githubusercontent.com/org/repo/main/data.csv",
	}

	for _, u := range validURLs {
		parsed, err := ValidateDownloadURL(u)
		if err != nil {
			t.Errorf("expected valid URL '%s' to pass, got error: %v", u, err)
		}
		if parsed == nil {
			t.Errorf("expected parsed URL for '%s', got nil", u)
		}
	}

	// Test blocked malicious or unauthorized URLs
	invalidURLs := []struct {
		url    string
		reason string
	}{
		{"", "empty URL"},
		{"   ", "whitespace only"},
		{"http://www.dati.salute.gov.it/test.csv", "insecure HTTP scheme"},
		{"file:///etc/passwd", "file scheme"},
		{"gopher://127.0.0.1:70", "gopher scheme"},
		{"https://169.254.169.254/latest/meta-data/", "cloud metadata SSRF"},
		{"https://127.0.0.1:5432/", "localhost IP SSRF"},
		{"https://localhost:8080/secret", "localhost hostname SSRF"},
		{"https://10.0.0.1/admin", "private network 10.x SSRF"},
		{"https://192.168.1.1/router", "private network 192.168.x SSRF"},
		{"https://172.16.0.1/internal", "private network 172.x SSRF"},
		{"https://malicious-site.com/pesticides.csv", "untrusted domain"},
		{"--output /tmp/pwned", "argument injection starting with dashes"},
		{"-O /tmp/pwned", "short flag argument injection"},
	}

	for _, tc := range invalidURLs {
		_, err := ValidateDownloadURL(tc.url)
		if err == nil {
			t.Errorf("expected URL '%s' (%s) to be rejected, but it was accepted", tc.url, tc.reason)
		}
	}
}
