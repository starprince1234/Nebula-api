package domain

import (
	"errors"
	"net/url"
	"strings"
)

var knownEndpointSuffixes = []string{
	"/chat/completions",
	"/completions",
	"/responses/compact",
	"/responses",
	"/embeddings",
	"/images/generations",
	"/images/edits",
	"/images/variations",
	"/audio/transcriptions",
	"/audio/translations",
	"/audio/speech",
	"/videos",
	"/realtime",
	"/moderations",
	"/messages",
	"/models",
	"/rerank",
}

// NormalizeUpstreamBasePath strips a pasted full API endpoint suffix while preserving versioned base paths.
func NormalizeUpstreamBasePath(basePath string) string {
	trimmed := strings.TrimRight(basePath, "/")
	for _, suffix := range knownEndpointSuffixes {
		if trimmed == suffix {
			return ""
		}
		for _, version := range []string{"/v1", "/v2"} {
			if strings.HasSuffix(trimmed, version+suffix) {
				return strings.TrimSuffix(trimmed, suffix)
			}
		}
	}
	return trimmed
}

// JoinUpstreamEndpoint resolves a provider base URL and protocol path without duplicating version segments.
func JoinUpstreamEndpoint(baseURL, requestPath, rawQuery string) (string, error) {
	base, err := url.Parse(strings.TrimRight(strings.TrimSpace(baseURL), "/"))
	if err != nil || base.Host == "" {
		return "", errors.New("invalid provider URL")
	}
	base.Path = NormalizeUpstreamBasePath(base.Path)
	suffix := "/" + strings.TrimLeft(requestPath, "/")
	for _, version := range []string{"/v1beta", "/v2", "/v1"} {
		if strings.HasSuffix(base.Path, version) && strings.HasPrefix(suffix, version+"/") {
			suffix = strings.TrimPrefix(suffix, version)
			break
		}
	}
	base.Path = strings.TrimRight(base.Path, "/") + suffix
	base.RawQuery = rawQuery
	return base.String(), nil
}
