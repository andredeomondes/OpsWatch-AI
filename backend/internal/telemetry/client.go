package telemetry

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"net"
	"net/http"
	"net/netip"
	"net/url"
	"path"
	"strings"
	"time"
	"unicode"
)

const maxBody = 2 << 20

var (
	ErrEndpoint    = errors.New("endpoint is not allowed")
	ErrTimeout     = errors.New("provider timeout")
	ErrConnection  = errors.New("provider unreachable")
	ErrCredentials = errors.New("provider rejected credentials")
	ErrUpstream    = errors.New("provider rejected request")
	ErrResponse    = errors.New("invalid provider response")
	ErrLimit       = errors.New("provider response exceeds limit")
	ErrBusy        = errors.New("telemetry concurrency limit")
)

type Target struct {
	BearerToken string `json:"bearerToken"`
	LokiTenant  string `json:"lokiTenant"`
}

type Client struct {
	targets map[string]Target
	http    *http.Client
	slots   chan struct{}
}

func NewClient(settings string) (*Client, error) {
	targets := map[string]Target{}
	if settings != "" && json.Unmarshal([]byte(settings), &targets) != nil {
		return nil, errors.New("OPSWATCH_SOURCE_TARGETS must be a JSON object")
	}
	for origin, target := range targets {
		parsed, err := parseEndpoint(origin)
		if err != nil || parsed.Scheme+"://"+parsed.Host != origin ||
			(target.BearerToken != "" && parsed.Scheme != "https") ||
			len(target.BearerToken) > 4096 || len(target.LokiTenant) > 150 ||
			strings.ContainsAny(target.LokiTenant, "|\r\n") || strings.ContainsAny(target.BearerToken, "\r\n") {
			return nil, errors.New("invalid target in OPSWATCH_SOURCE_TARGETS")
		}
	}
	return &Client{targets: targets, slots: make(chan struct{}, 8), http: &http.Client{
		Transport: &http.Transport{
			DialContext:            safeDial,
			TLSHandshakeTimeout:    3 * time.Second,
			IdleConnTimeout:        30 * time.Second,
			MaxIdleConns:           16,
			MaxIdleConnsPerHost:    2,
			MaxResponseHeaderBytes: 32 << 10,
		},
		CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse },
	}}, nil
}

func parseEndpoint(raw string) (*url.URL, error) {
	u, err := url.Parse(raw)
	if err != nil || len(raw) > 512 || u.Hostname() == "" || u.User != nil || u.RawQuery != "" || u.ForceQuery || u.RawPath != "" ||
		strings.Contains(raw, "#") || u.Opaque != "" || (u.Scheme != "http" && u.Scheme != "https") {
		return nil, ErrEndpoint
	}
	u.Host = strings.ToLower(u.Host)
	p := strings.TrimRight(u.Path, "/")
	if p != "" && (path.Clean(p) != p || strings.Contains(p, "\\") || strings.IndexFunc(p, unicode.IsControl) >= 0) {
		return nil, ErrEndpoint
	}
	u.Path = p
	return u, nil
}

func (c *Client) Endpoint(raw string) (string, error) {
	u, err := parseEndpoint(raw)
	if err != nil {
		return "", err
	}
	if _, ok := c.targets[u.Scheme+"://"+u.Host]; !ok {
		return "", ErrEndpoint
	}
	return u.String(), nil
}

func safeIP(ip netip.Addr) bool {
	ip = ip.Unmap().WithZone("")
	return (ip.IsGlobalUnicast() || ip.IsLoopback()) &&
		!netip.MustParsePrefix("0.0.0.0/8").Contains(ip) &&
		ip != netip.MustParseAddr("100.100.100.200") &&
		ip != netip.MustParseAddr("168.63.129.16") &&
		ip != netip.MustParseAddr("fd00:ec2::254")
}

func safeDial(ctx context.Context, network, address string) (net.Conn, error) {
	return DialRestricted(ctx, network, address, nil)
}

// DialRestricted validates the resolved addresses and dials the validated IP.
func DialRestricted(ctx context.Context, network, address string, allow func(netip.Addr) bool) (net.Conn, error) {
	host, port, err := net.SplitHostPort(address)
	if err != nil {
		return nil, ErrEndpoint
	}
	ips, err := net.DefaultResolver.LookupNetIP(ctx, "ip", host)
	if err != nil {
		return nil, err
	}
	for _, ip := range ips {
		if !safeIP(ip) || (allow != nil && !allow(ip.Unmap().WithZone(""))) {
			return nil, ErrEndpoint
		}
	}
	dialer := net.Dialer{Timeout: 2 * time.Second}
	for _, ip := range ips {
		conn, err := dialer.DialContext(ctx, network, net.JoinHostPort(ip.String(), port))
		if err == nil {
			return conn, nil
		}
	}
	if ctx.Err() != nil {
		return nil, ctx.Err()
	}
	return nil, ErrConnection
}

func (c *Client) get(ctx context.Context, source Source, route string, params url.Values, output any) error {
	endpoint, err := c.Endpoint(source.Endpoint)
	if err != nil {
		return err
	}
	select {
	case c.slots <- struct{}{}:
		defer func() { <-c.slots }()
	default:
		return ErrBusy
	}

	ctx, cancel := context.WithTimeout(ctx, time.Duration(source.TimeoutSeconds)*time.Second)
	defer cancel()
	u, _ := url.Parse(endpoint)
	target := c.targets[u.Scheme+"://"+u.Host]
	u.Path += route
	u.RawQuery = params.Encode()
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, u.String(), nil)
	if err != nil {
		return ErrEndpoint
	}
	req.Header.Set("Accept", "application/json")
	if target.BearerToken != "" {
		req.Header.Set("Authorization", "Bearer "+target.BearerToken)
	}
	if source.Kind == Loki && target.LokiTenant != "" {
		req.Header.Set("X-Scope-OrgID", target.LokiTenant)
	}

	res, err := c.http.Do(req)
	if err != nil {
		var netErr net.Error
		if errors.Is(err, context.DeadlineExceeded) || (errors.As(err, &netErr) && netErr.Timeout()) {
			return ErrTimeout
		}
		if errors.Is(err, ErrEndpoint) {
			return ErrEndpoint
		}
		return ErrConnection
	}
	defer res.Body.Close()
	switch res.StatusCode {
	case http.StatusOK:
	case http.StatusUnauthorized, http.StatusForbidden:
		return ErrCredentials
	case http.StatusRequestTimeout, http.StatusGatewayTimeout:
		return ErrTimeout
	default:
		return ErrUpstream
	}
	body, err := io.ReadAll(io.LimitReader(res.Body, maxBody+1))
	if errors.Is(err, context.DeadlineExceeded) || errors.Is(ctx.Err(), context.DeadlineExceeded) {
		return ErrTimeout
	}
	if err != nil {
		return ErrResponse
	}
	if len(body) > maxBody {
		return ErrLimit
	}
	var envelope struct {
		Status string          `json:"status"`
		Data   json.RawMessage `json:"data"`
	}
	if json.Unmarshal(body, &envelope) != nil {
		return ErrResponse
	}
	if envelope.Status == "error" {
		return ErrUpstream
	}
	if envelope.Status != "success" || len(envelope.Data) == 0 || string(envelope.Data) == "null" ||
		json.Unmarshal(envelope.Data, output) != nil {
		return ErrResponse
	}
	return nil
}
