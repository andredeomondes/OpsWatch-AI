package ai

import (
	"context"
	"encoding/json"
	"math"
	"net/http"
	"net/url"
	"slices"
	"strconv"
	"strings"
	"time"
)

func (c *Client) Discover(ctx context.Context, p Provider) ([]Model, error) {
	models := []Model{}
	switch p.Kind {
	case OpenRouter:
		var auth struct{ Data map[string]any }
		if err := c.call(ctx, p, http.MethodGet, "/key", nil, &auth, 128<<10); err != nil {
			return nil, err
		}
		var response struct {
			Data []struct {
				ID        string
				Supported []string `json:"supported_parameters"`
				Pricing   map[string]string
			}
		}
		if err := c.call(ctx, p, http.MethodGet, "/models", nil, &response, 8<<20); err != nil {
			return nil, err
		}
		for _, item := range response.Data {
			input, iok := price(item.Pricing["prompt"])
			output, ook := price(item.Pricing["completion"])
			reasoning, rok := price(item.Pricing["internal_reasoning"])
			fixed, fok := price(item.Pricing["request"])
			known := iok && ook && (item.Pricing["request"] == "" || (fok && fixed == 0)) &&
				(item.Pricing["internal_reasoning"] == "" || rok)
			output = max(output, reasoning)
			nativeSchema := slices.Contains(item.Supported, "structured_outputs")
			models = append(models, Model{ID: item.ID, NativeSchema: nativeSchema, Structured: nativeSchema || slices.Contains(item.Supported, "response_format"),
				PriceKnown: known, Free: known && input == 0 && output == 0, InputPrice: input, OutputPrice: output})
		}
	case Gemini:
		token := ""
		for range 4 {
			var response struct {
				Models []struct {
					Name      string
					Supported []string `json:"supportedGenerationMethods"`
				}
				Next string `json:"nextPageToken"`
			}
			query := url.Values{"pageSize": {"100"}}
			if token != "" {
				query.Set("pageToken", token)
			}
			if err := c.call(ctx, p, http.MethodGet, "/models?"+query.Encode(), nil, &response, 2<<20); err != nil {
				return nil, err
			}
			for _, item := range response.Models {
				if slices.Contains(item.Supported, "generateContent") {
					models = append(models, configuredModel(strings.TrimPrefix(item.Name, "models/"), p))
				}
			}
			token = response.Next
			if token == "" {
				break
			}
		}
	case Ollama:
		var response struct {
			Models []struct {
				Name string
				ollamaRemote
			}
		}
		if err := c.call(ctx, p, http.MethodGet, "/api/tags", nil, &response, 2<<20); err != nil {
			return nil, err
		}
		for _, item := range response.Models {
			if !item.ollamaRemote.external(item.Name) {
				models = append(models, Model{ID: item.Name, PriceKnown: true, Free: true})
			}
		}
	case Compatible:
		var response struct{ Data []struct{ ID string } }
		if err := c.call(ctx, p, http.MethodGet, "/models", nil, &response, 2<<20); err != nil {
			return nil, err
		}
		for _, item := range response.Data {
			models = append(models, configuredModel(item.ID, p))
		}
	default:
		return nil, Failure{Code: "incompatible"}
	}
	models = slices.DeleteFunc(models, func(m Model) bool { return !ValidModel(m.ID) })
	return models, nil
}

func configuredModel(id string, p Provider) Model {
	known := p.FreeConfirmed || p.InputPrice > 0 || p.OutputPrice > 0
	return Model{ID: id, Structured: p.JSONConfirmed, Free: p.FreeConfirmed, PriceKnown: known,
		InputPrice: p.InputPrice, OutputPrice: p.OutputPrice}
}

func price(raw string) (int64, bool) {
	value, err := strconv.ParseFloat(raw, 64)
	if err != nil || math.IsNaN(value) || value < 0 || value > 0.1 {
		return 0, false
	}
	return int64(math.Ceil(value * 1e9)), true
}

type ollamaRemote struct {
	RemoteModel string `json:"remote_model"`
	RemoteHost  string `json:"remote_host"`
}

func (r ollamaRemote) external(model string) bool {
	tag := strings.ToLower(model)
	return r.RemoteHost != "" || r.RemoteModel != "" || strings.HasSuffix(tag, ":cloud") || strings.HasSuffix(tag, "-cloud")
}

func (c *Client) checkLocalOllama(ctx context.Context, p Provider) error {
	var info struct {
		Capabilities []string
		ollamaRemote
	}
	if info.ollamaRemote.external(p.Model) {
		return Failure{Code: "incompatible"}
	}
	if err := c.call(ctx, p, http.MethodPost, "/api/show", map[string]string{"model": p.Model}, &info, 2<<20); err != nil {
		return err
	}
	if info.ollamaRemote.external(p.Model) || !slices.Contains(info.Capabilities, "completion") {
		return Failure{Code: "incompatible"}
	}
	return nil
}

func (c *Client) Verify(ctx context.Context, p Provider) ([]Model, Model, error) {
	models, err := c.Discover(ctx, p)
	if err != nil {
		return nil, Model{}, err
	}
	if p.Model == "" {
		return models, Model{}, nil
	}
	index := slices.IndexFunc(models, func(m Model) bool { return m.ID == p.Model })
	if index < 0 {
		return models, Model{}, Failure{Code: "model_unavailable"}
	}
	item := models[index]
	if p.Kind == Ollama {
		if err := c.checkLocalOllama(ctx, p); err != nil {
			return models, Model{}, err
		}
		item.Structured = true
		models[index] = item
	}
	if !item.Structured || !item.PriceKnown {
		return models, item, Failure{Code: "incompatible"}
	}
	return models, item, nil
}

func (c *Client) Generate(ctx context.Context, p Provider, system, prompt string, limit int, schema json.RawMessage) (string, Usage, error) {
	if !ValidModel(p.Model) || len(system)+len(prompt)+len(schema) > MaxPayload || limit < 1 || limit > 4096 {
		return "", Usage{}, Failure{Code: "invalid_request"}
	}
	messages := []map[string]string{{"role": "system", "content": system}, {"role": "user", "content": prompt}}
	switch p.Kind {
	case Ollama:
		check, cancel := context.WithTimeout(ctx, 5*time.Second)
		err := c.checkLocalOllama(check, p)
		cancel()
		if err != nil {
			return "", Usage{}, err
		}
		var result struct {
			Model      string
			Message    struct{ Content string }
			Done       bool
			DoneReason string `json:"done_reason"`
			Input      *int   `json:"prompt_eval_count"`
			Output     *int   `json:"eval_count"`
			Error      string
		}
		var format any = "json"
		if len(schema) != 0 {
			format = schema
		}
		payload := map[string]any{"model": p.Model, "messages": messages, "stream": false, "format": format,
			"options": map[string]any{"num_predict": limit, "num_ctx": len(system) + len(prompt) + limit + 256, "temperature": 0}}
		err = c.call(ctx, p, http.MethodPost, "/api/chat", payload, &result, 256<<10)
		usage := Usage{ActualModel: result.Model, InputTokens: result.Input, OutputTokens: result.Output}
		if err != nil {
			return "", usage, err
		}
		if safetyMarker(result.Error+" "+result.DoneReason) || plainRefusal(result.Message.Content) {
			return "", usage, Failure{Code: "safety_refusal"}
		}
		if !result.Done || result.DoneReason == "length" || result.Error != "" || result.Message.Content == "" {
			return "", usage, Failure{Code: "invalid_output"}
		}
		return result.Message.Content, usage, nil
	case Gemini:
		return c.gemini(ctx, p, system, prompt, limit)
	case OpenRouter, Compatible:
		var result struct {
			Model string
			Error json.RawMessage
			Usage struct {
				Input  *int `json:"prompt_tokens"`
				Output *int `json:"completion_tokens"`
			}
			Choices []struct {
				Finish  string `json:"finish_reason"`
				Message struct {
					Content string
					Refusal *string
				}
			}
		}
		payload := map[string]any{"model": p.Model, "messages": messages, "response_format": map[string]string{"type": "json_object"}}
		if p.Kind == OpenRouter {
			payload["max_tokens"] = limit
			if len(schema) != 0 {
				payload["response_format"] = map[string]any{
					"type": "json_schema", "json_schema": map[string]any{
						"name": "opswatch_report_v1", "strict": true, "schema": schema,
					},
				}
			}
			// OpenRouter expects dollars per million tokens. Catalog rates are nanodollars per token.
			payload["provider"] = map[string]any{
				"require_parameters": true, "allow_fallbacks": false,
				"max_price": map[string]float64{"prompt": float64(p.InputPrice) / 1000,
					"completion": float64(p.OutputPrice) / 1000, "request": 0},
			}
		} else {
			payload["max_tokens"] = limit
		}
		err := c.call(ctx, p, http.MethodPost, "/chat/completions", payload, &result, 256<<10)
		usage := Usage{ActualModel: result.Model, InputTokens: result.Usage.Input, OutputTokens: result.Usage.Output}
		if err != nil {
			return "", usage, err
		}
		if len(result.Error) > 0 && string(result.Error) != "null" {
			var e struct{ Code int }
			_ = json.Unmarshal(result.Error, &e)
			return "", usage, classify(e.Code, "", append([]byte(`{"error":`), append(result.Error, '}')...), time.Now())
		}
		if len(result.Choices) != 1 {
			return "", usage, Failure{Code: "invalid_output"}
		}
		item := result.Choices[0]
		if item.Finish == "content_filter" || (item.Message.Refusal != nil && *item.Message.Refusal != "") || plainRefusal(item.Message.Content) {
			return "", usage, Failure{Code: "safety_refusal"}
		}
		if item.Finish != "stop" || item.Message.Content == "" {
			return "", usage, Failure{Code: "invalid_output"}
		}
		return item.Message.Content, usage, nil
	default:
		return "", Usage{}, Failure{Code: "incompatible"}
	}
}

func (c *Client) gemini(ctx context.Context, p Provider, system, prompt string, limit int) (string, Usage, error) {
	if strings.Contains(p.Model, "/") {
		return "", Usage{}, Failure{Code: "incompatible"}
	}
	type part struct {
		Text string `json:"text"`
	}
	var result struct {
		Model          string `json:"modelVersion"`
		PromptFeedback struct {
			Block string `json:"blockReason"`
		}
		Candidates []struct {
			Finish  string `json:"finishReason"`
			Content struct {
				Parts []struct {
					Text    string
					Thought bool
				}
			}
		}
		Usage struct {
			Input    *int `json:"promptTokenCount"`
			Output   *int `json:"candidatesTokenCount"`
			Thoughts *int `json:"thoughtsTokenCount"`
		} `json:"usageMetadata"`
	}
	payload := map[string]any{
		"systemInstruction": map[string]any{"parts": []part{{Text: system}}},
		"contents":          []any{map[string]any{"role": "user", "parts": []part{{Text: prompt}}}},
		"generationConfig":  map[string]any{"responseMimeType": "application/json", "maxOutputTokens": limit, "candidateCount": 1},
	}
	err := c.call(ctx, p, http.MethodPost, "/models/"+p.Model+":generateContent", payload, &result, 256<<10)
	usage := Usage{ActualModel: result.Model, InputTokens: result.Usage.Input, OutputTokens: result.Usage.Output}
	if usage.OutputTokens != nil && result.Usage.Thoughts != nil && *usage.OutputTokens >= 0 && *result.Usage.Thoughts >= 0 &&
		*usage.OutputTokens <= 1_000_000 && *result.Usage.Thoughts <= 1_000_000 {
		total := *usage.OutputTokens + *result.Usage.Thoughts
		usage.OutputTokens = &total
	}
	if err != nil {
		return "", usage, err
	}
	if result.PromptFeedback.Block != "" && result.PromptFeedback.Block != "BLOCK_REASON_UNSPECIFIED" {
		return "", usage, Failure{Code: "safety_refusal"}
	}
	if len(result.Candidates) != 1 {
		return "", usage, Failure{Code: "invalid_output"}
	}
	candidate := result.Candidates[0]
	switch candidate.Finish {
	case "SAFETY", "BLOCKLIST", "PROHIBITED_CONTENT", "SPII", "RECITATION", "IMAGE_SAFETY":
		return "", usage, Failure{Code: "safety_refusal"}
	case "STOP":
	default:
		return "", usage, Failure{Code: "invalid_output"}
	}
	var text strings.Builder
	for _, part := range candidate.Content.Parts {
		if !part.Thought {
			text.WriteString(part.Text)
		}
	}
	if plainRefusal(text.String()) {
		return "", usage, Failure{Code: "safety_refusal"}
	}
	if text.Len() == 0 {
		return "", usage, Failure{Code: "invalid_output"}
	}
	return text.String(), usage, nil
}
