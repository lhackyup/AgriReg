package storage

import (
	"testing"
)

func TestReplaceURLHost(t *testing.T) {
	s := &S3Storage{
		publicURL: "http://localhost:9000",
	}

	tests := []struct {
		input    string
		expected string
	}{
		{
			input:    "http://minio:9000/bucket/file.pdf?AWSAccessKeyId=foo",
			expected: "http://localhost:9000/bucket/file.pdf?AWSAccessKeyId=foo",
		},
		{
			input:    "https://minio:9000/bucket/file.pdf",
			expected: "http://localhost:9000/bucket/file.pdf",
		},
	}

	for _, tc := range tests {
		result := s.replaceURLHost(tc.input)
		if result != tc.expected {
			t.Errorf("replaceURLHost(%q) = %q; want %q", tc.input, result, tc.expected)
		}
	}
}
