package ai

import (
	"bytes"
	"context"
	"crypto/aes"
	"crypto/cipher"
	"crypto/rand"
	"encoding/base64"
	"encoding/json"
	"errors"
	"io"
	"net"
	"net/http"
	"net/netip"
	"net/url"
	"path"
	"regexp"
	"strconv"
	"strings"
	"time"

	"github.com/andredeomondes/OpsWatch-AI/backend/internal/telemetry"
)

const (
	routerBase = "https://openrouter.ai/api/v1"
	geminiBase = "https://generativelanguage.googleapis.com/v1beta"
	MaxPayload = 16 << 10
)

type Client struct {
	targets map[string]bool
	secret  cipher.AEAD
	local   *http.Client
	remote  *http.Client
	cloud   *http.Client
}

func NewClient(targets, key string) (*Client, error) {
	c := &Client{targets: map[string]bool{}}
	if targets != "" {
		var values []string
		if json.Unmarshal([]byte(targets), &values) != nil {
			return nil, ErrInvalid
		}
		for _, value := range values {
			normalized, err := normalizeEndpoint(value)
			if err != nil {
				return nil, err
			}
			c.targets[normalized] = true
		}
	}
	if key != "" {
		raw, err := base64.StdEncoding.DecodeString(key)
		if err != nil || len(raw) != 32 {
			return nil, ErrKey
		}
		block, err := aes.NewCipher(raw)
		if err != nil {
			return nil, ErrKey
		}
		c.secret, err = cipher.NewGCM(block)
		if err != nil {
			return nil, ErrKey
		}
	}
	c.local = networkClient(func(ip netip.Addr) bool { return ip.IsPrivate() || ip.IsLoopback() })
	c.remote = networkClient(nil)
	c.cloud = networkClient(func(ip netip.Addr) bool { return !ip.IsPrivate() && !ip.IsLoopback() })
	return c, nil
}

func networkClient(allow func(netip.Addr) bool) *http.Client {
	return &http.Client{Transport: &http.Transport{
		DialContext: func(ctx context.Context, network, address string) (net.Conn, error) {
			return telemetry.DialRestricted(ctx, network, address, allow)
		},
		TLSHandshakeTimeout: 4 * time.Second, MaxResponseHeaderBytes: 32 << 10,
		IdleConnTimeout: 30 * time.Second, MaxIdleConns: 12, MaxIdleConnsPerHost: 2,
	}, CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}
}

func normalizeEndpoint(raw string) (string, error) {
	u, err := url.Parse(strings.TrimSpace(raw))
	if err != nil || len(raw) > 512 || u.Hostname() == "" || u.User != nil || u.RawQuery != "" || u.ForceQuery || u.RawPath != "" ||
		strings.ContainsAny(raw, "#\\\r\n\t") || u.Opaque != "" || (u.Scheme != "https" && u.Scheme != "http") {
		return "", ErrInvalid
	}
	u.Host = strings.ToLower(u.Host)
	u.Path = strings.TrimRight(u.Path, "/")
	if u.Path != "" && path.Clean(u.Path) != u.Path {
		return "", ErrInvalid
	}
	return u.String(), nil
}

func (c *Client) Endpoint(kind, raw string) (string, error) {
	switch kind {
	case OpenRouter:
		return routerBase, nil
	case Gemini:
		return geminiBase, nil
	case Ollama, Compatible:
		value, err := normalizeEndpoint(raw)
		if err != nil || !c.targets[value] || (kind == Compatible && !strings.HasPrefix(value, "https://")) {
			return "", ErrInvalid
		}
		return value, nil
	default:
		return "", ErrInvalid
	}
}

func aad(p Provider) []byte { return []byte(p.Kind + "\x00" + p.Endpoint) }

func (c *Client) Seal(p Provider, key string) ([]byte, error) {
	if key == "" {
		return nil, nil
	}
	if len(key) > 4096 || strings.IndexFunc(key, func(r rune) bool { return r < 33 || r > 126 }) >= 0 || p.Kind == Ollama {
		return nil, ErrInvalid
	}
	if c.secret == nil {
		return nil, ErrKey
	}
	nonce := make([]byte, c.secret.NonceSize())
	rand.Read(nonce)
	return c.secret.Seal(nonce, nonce, []byte(key), aad(p)), nil
}

func (c *Client) key(p Provider) (string, error) {
	if len(p.Secret) == 0 {
		return "", nil
	}
	if c.secret == nil || len(p.Secret) < c.secret.NonceSize() {
		return "", ErrKey
	}
	n := c.secret.NonceSize()
	raw, err := c.secret.Open(nil, p.Secret[:n], p.Secret[n:], aad(p))
	if err != nil {
		return "", ErrKey
	}
	return string(raw), nil
}

var modelPattern = regexp.MustCompile(`^[A-Za-z0-9_.:/+\-]{1,200}$`)

func ValidModel(id string) bool {
	return modelPattern.MatchString(id) && !strings.Contains(id, "..") && !strings.HasPrefix(id, "/")
}

func (c *Client) call(ctx context.Context, p Provider, method, route string, input any, output any, limit int64) error {
	base, err := c.Endpoint(p.Kind, p.Endpoint)
	if err != nil || p.Endpoint != base {
		return Failure{Code: "endpoint_blocked"}
	}
	key, err := c.key(p)
	if err != nil {
		return Failure{Code: "key_unavailable"}
	}
	if (p.Kind == OpenRouter || p.Kind == Gemini) && key == "" {
		return Failure{Code: "invalid_key"}
	}
	client := c.remote
	switch p.Kind {
	case Ollama:
		client = c.local
	case OpenRouter, Gemini:
		client = c.cloud
	}
	var body io.Reader
	if input != nil {
		encoded, err := json.Marshal(input)
		if err != nil {
			return Failure{Code: "invalid_request"}
		}
		body = bytes.NewReader(encoded)
	}
	request, err := http.NewRequestWithContext(ctx, method, base+route, body)
	if err != nil {
		return Failure{Code: "invalid_request"}
	}
	request.Header.Set("Accept", "application/json")
	if input != nil {
		request.Header.Set("Content-Type", "application/json")
	}
	if key != "" {
		if p.Kind == Gemini {
			request.Header.Set("x-goog-api-key", key)
		} else {
			request.Header.Set("Authorization", "Bearer "+key)
		}
	}
	response, err := client.Do(request)
	if err != nil {
		var netErr net.Error
		if errors.Is(err, context.DeadlineExceeded) || (errors.As(err, &netErr) && netErr.Timeout()) {
			return Failure{Code: "timeout", Retry: true}
		}
		if errors.Is(err, telemetry.ErrEndpoint) {
			return Failure{Code: "endpoint_blocked"}
		}
		return Failure{Code: "network", Retry: true}
	}
	defer response.Body.Close()
	if response.StatusCode < 200 || response.StatusCode >= 300 {
		raw, _ := io.ReadAll(io.LimitReader(response.Body, 8192))
		return classify(response.StatusCode, response.Header.Get("Retry-After"), raw, time.Now())
	}
	raw, err := io.ReadAll(io.LimitReader(response.Body, limit+1))
	if err != nil {
		if errors.Is(ctx.Err(), context.DeadlineExceeded) {
			return Failure{Code: "timeout", Retry: true}
		}
		return Failure{Code: "network", Retry: true}
	}
	if int64(len(raw)) > limit || json.Unmarshal(raw, output) != nil {
		return Failure{Code: "invalid_output"}
	}
	return nil
}

func safetyMarker(value string) bool {
	marker := strings.ToLower(value)
	return strings.Contains(marker, "content_filter") || strings.Contains(marker, "safety") ||
		strings.Contains(marker, "prohibited_content") || strings.Contains(marker, "moderation")
}

func plainRefusal(value string) bool {
	value = strings.ToLower(strings.TrimSpace(value))
	return strings.HasPrefix(value, "i cannot assist") || strings.HasPrefix(value, "i can't assist") ||
		strings.HasPrefix(value, "não posso ajudar") || strings.HasPrefix(value, "não posso atender")
}

func classify(status int, retryAfter string, raw []byte, now time.Time) Failure {
	var envelope struct {
		Error struct {
			Code    json.RawMessage
			Status  string
			Message string
			Details []struct {
				Type       string `json:"@type"`
				Reason     string
				RetryDelay string `json:"retryDelay"`
			}
		}
	}
	_ = json.Unmarshal(raw, &envelope)
	marker := strings.ToLower(envelope.Error.Status + " " + envelope.Error.Message + " " + string(envelope.Error.Code))
	delay := retryDelay(retryAfter, now)
	for _, detail := range envelope.Error.Details {
		marker += " " + strings.ToLower(detail.Reason)
		if detail.Type == "type.googleapis.com/google.rpc.RetryInfo" {
			if retry, err := time.ParseDuration(detail.RetryDelay); err == nil && retry > 0 {
				delay = max(delay, min(retry, 365*24*time.Hour))
			}
		}
	}
	switch {
	case safetyMarker(marker):
		return Failure{Code: "safety_refusal"}
	case status == http.StatusTooManyRequests || strings.Contains(marker, "resource_exhausted") || strings.Contains(marker, "rate_limit") || strings.Contains(marker, "quota"):
		return Failure{Code: "rate_limited", Retry: true, RetryAfter: delay}
	case status == 401 || status == 403 || strings.Contains(marker, "api_key_invalid"):
		return Failure{Code: "invalid_key"}
	case status == 404 || strings.Contains(marker, "model_not_found"):
		return Failure{Code: "model_unavailable"}
	case status == 408:
		return Failure{Code: "timeout", Retry: true, RetryAfter: delay}
	case status == 500 || status == 502 || status == 503 || status == 504:
		return Failure{Code: "upstream_unavailable", Retry: true, RetryAfter: delay}
	default:
		return Failure{Code: "incompatible"}
	}
}

func retryDelay(raw string, now time.Time) time.Duration {
	if seconds, err := strconv.ParseInt(raw, 10, 64); err == nil && seconds >= 0 {
		return time.Duration(min(seconds, int64((365*24*time.Hour)/time.Second))) * time.Second
	}
	if date, err := http.ParseTime(raw); err == nil && date.After(now) {
		return date.Sub(now)
	}
	return 0
}
