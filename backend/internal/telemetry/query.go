package telemetry

import (
	"context"
	"encoding/json"
	"math"
	"net/url"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"time"
	"unicode"
)

var labelPattern = regexp.MustCompile(`^[a-zA-Z_][a-zA-Z0-9_]{0,127}$`)
var metricPattern = regexp.MustCompile(`^[a-zA-Z_:][a-zA-Z0-9_:]{0,127}$`)

func ValidBinding(b Binding) bool {
	return b.SourceID > 0 && labelPattern.MatchString(b.LabelName) && b.LabelValue != "" &&
		len(b.LabelValue) <= 256 && strings.IndexFunc(b.LabelValue, unicode.IsControl) < 0 &&
		((b.Kind == Prometheus && metricPattern.MatchString(b.MetricName)) || (b.Kind == Loki && b.MetricName == ""))
}

func (c *Client) Test(ctx context.Context, source Source) error {
	if source.Kind == Loki {
		var labels []string
		return c.get(ctx, source, "/loki/api/v1/labels", url.Values{"since": {"15m"}}, &labels)
	}
	var data struct {
		ResultType string `json:"resultType"`
	}
	err := c.get(ctx, source, "/api/v1/query", url.Values{"query": {"vector(1)"}}, &data)
	if err == nil && data.ResultType != "vector" {
		return ErrResponse
	}
	return err
}

const previewWindow = 15 * time.Minute

func (c *Client) PreviewNames(ctx context.Context, source Source, now time.Time) ([]string, error) {
	route := "/api/v1/label/__name__/values"
	params := url.Values{
		"start": {strconv.FormatInt(now.Add(-previewWindow).Unix(), 10)},
		"end":   {strconv.FormatInt(now.Unix(), 10)},
		"limit": {"20"},
	}
	if source.Kind == Loki {
		route = "/loki/api/v1/labels"
		params = url.Values{"since": {"15m"}}
	}
	names := []string{}
	if err := c.get(ctx, source, route, params, &names); err != nil {
		return nil, err
	}
	pattern := metricPattern
	if source.Kind == Loki {
		pattern = labelPattern
	}
	filtered := make([]string, 0, min(len(names), 20))
	seen := make(map[string]bool)
	for _, name := range names {
		if len(filtered) == 20 {
			break
		}
		if pattern.MatchString(name) && !seen[name] {
			filtered = append(filtered, name)
			seen[name] = true
		}
	}
	sort.Strings(filtered)
	return filtered, nil
}

type Point struct {
	Time  int64   `json:"time"`
	Value float64 `json:"value"`
}

type Log struct {
	Time  string `json:"time"`
	Line  string `json:"line"`
	nanos int64
}

type rangeResult struct {
	ResultType string `json:"resultType"`
	Result     []struct {
		Values [][]json.RawMessage `json:"values"`
	} `json:"result"`
}

func (c *Client) Metrics(ctx context.Context, source Source, binding Binding, start, end time.Time) ([]Point, error) {
	step := max(5, int(math.Ceil(end.Sub(start).Seconds()/239)))
	var data rangeResult
	err := c.get(ctx, source, "/api/v1/query_range", url.Values{
		"query": {"avg(" + binding.MetricName + selector(binding) + ")"},
		"start": {strconv.FormatInt(start.Unix(), 10)}, "end": {strconv.FormatInt(end.Unix(), 10)},
		"step": {strconv.Itoa(step)}, "timeout": {strconv.Itoa(source.TimeoutSeconds) + "s"},
	}, &data)
	if err != nil {
		return nil, err
	}
	if data.ResultType != "matrix" || len(data.Result) > 1 || data.Result == nil {
		return nil, ErrResponse
	}
	points := []Point{}
	if len(data.Result) == 0 {
		return points, nil
	}
	if len(data.Result[0].Values) > 240 {
		return nil, ErrLimit
	}
	for _, pair := range data.Result[0].Values {
		var ts float64
		var raw string
		if len(pair) != 2 || json.Unmarshal(pair[0], &ts) != nil || json.Unmarshal(pair[1], &raw) != nil {
			return nil, ErrResponse
		}
		value, err := strconv.ParseFloat(raw, 64)
		if err != nil {
			return nil, ErrResponse
		}
		if !math.IsNaN(value) && !math.IsInf(value, 0) && ts >= float64(start.Unix()) && ts <= float64(end.Unix()) {
			points = append(points, Point{Time: int64(ts * 1000), Value: value})
		}
	}
	sort.Slice(points, func(i, j int) bool { return points[i].Time < points[j].Time })
	return points, nil
}

const LogLimit = 100

func (c *Client) Logs(ctx context.Context, source Source, binding Binding, start, end time.Time) ([]Log, error) {
	return c.logs(ctx, source, binding, start, end, LogLimit)
}

func (c *Client) PreviewLogs(ctx context.Context, source Source, binding Binding, now time.Time) ([]Log, error) {
	return c.logs(ctx, source, binding, now.Add(-previewWindow), now, 5)
}

func (c *Client) logs(ctx context.Context, source Source, binding Binding, start, end time.Time, limit int) ([]Log, error) {
	var data rangeResult
	err := c.get(ctx, source, "/loki/api/v1/query_range", url.Values{
		"query": {selector(binding)}, "start": {strconv.FormatInt(start.UnixNano(), 10)},
		"end": {strconv.FormatInt(end.UnixNano(), 10)}, "limit": {strconv.Itoa(limit)}, "direction": {"backward"},
	}, &data)
	if err != nil {
		return nil, err
	}
	if data.ResultType != "streams" || data.Result == nil {
		return nil, ErrResponse
	}
	logs := []Log{}
	for _, stream := range data.Result {
		for _, pair := range stream.Values {
			var ts, line string
			if len(pair) < 2 || json.Unmarshal(pair[0], &ts) != nil || json.Unmarshal(pair[1], &line) != nil {
				return nil, ErrResponse
			}
			nanos, err := strconv.ParseInt(ts, 10, 64)
			if err != nil {
				return nil, ErrResponse
			}
			if nanos < start.UnixNano() || nanos >= end.UnixNano() {
				continue
			}
			if len(logs) >= limit {
				return nil, ErrLimit
			}
			if len(line) > 4096 {
				line = strings.ToValidUTF8(line[:4096], "") + "…"
			}
			logs = append(logs, Log{Time: time.Unix(0, nanos).UTC().Format(time.RFC3339Nano), Line: line, nanos: nanos})
		}
	}
	sort.SliceStable(logs, func(i, j int) bool { return logs[i].nanos > logs[j].nanos })
	return logs, nil
}

func selector(b Binding) string {
	return "{" + b.LabelName + "=" + strconv.Quote(b.LabelValue) + "}"
}
