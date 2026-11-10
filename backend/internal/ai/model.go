package ai

import (
	"errors"
	"time"
)

const (
	OpenRouter = "openrouter"
	Gemini     = "gemini"
	Ollama     = "ollama"
	Compatible = "compatible"
)

var (
	ErrInvalid = errors.New("invalid AI configuration")
	ErrKey     = errors.New("AI encryption key unavailable")
	ErrMissing = errors.New("AI resource not found")
	ErrChanged = errors.New("AI configuration changed")
	ErrBudget  = errors.New("AI budget exhausted")
	ErrDaily   = errors.New("AI daily limit exhausted")
	ErrPolicy  = errors.New("AI privacy policy blocked")
)

type Provider struct {
	ID            int64      `json:"id"`
	Name          string     `json:"name"`
	Kind          string     `json:"kind"`
	Endpoint      string     `json:"endpoint"`
	Model         string     `json:"model"`
	Enabled       bool       `json:"enabled"`
	Priority      int        `json:"priority"`
	JSONConfirmed bool       `json:"jsonConfirmed"`
	FreeConfirmed bool       `json:"freeConfirmed"`
	InputPrice    int64      `json:"inputPrice"`
	OutputPrice   int64      `json:"outputPrice"`
	VerifiedAt    *time.Time `json:"verifiedAt"`
	VerifiedFree  bool       `json:"verifiedFree"`
	Version       int64      `json:"version"`
	HasKey        bool       `json:"hasKey"`
	Secret        []byte     `json:"-"`
}

func (p Provider) External() bool { return p.Kind != Ollama }

type Settings struct {
	Strategy          string `json:"strategy"`
	ManualProviderID  *int64 `json:"manualProviderId"`
	AllowPaid         bool   `json:"allowPaid"`
	AllowPaidFallback bool   `json:"allowPaidFallback"`
	MaxTokens         int    `json:"maxTokens"`
	MaxOutputTokens   int    `json:"maxOutputTokens"`
	MaxAttempts       int    `json:"maxAttempts"`
	MaxConcurrent     int    `json:"maxConcurrent"`
	MaxSpendMicros    int64  `json:"maxSpendMicros"`
	DailyRequests     int    `json:"dailyRequests"`
}

func (s Settings) Valid() bool {
	switch s.Strategy {
	case "manual":
		if s.ManualProviderID == nil || *s.ManualProviderID <= 0 {
			return false
		}
	case "free_first", "local_first", "custom_priority":
	default:
		return false
	}
	return (!s.AllowPaidFallback || s.AllowPaid) && s.MaxTokens >= 1024 && s.MaxTokens <= 500000 &&
		s.MaxOutputTokens >= 256 && s.MaxOutputTokens <= 4096 && s.MaxOutputTokens < s.MaxTokens &&
		s.MaxAttempts >= 1 && s.MaxAttempts <= 10 && s.MaxConcurrent >= 1 && s.MaxConcurrent <= 2 &&
		s.MaxSpendMicros >= 0 && s.MaxSpendMicros <= 100000000 && s.DailyRequests >= 1 && s.DailyRequests <= 10000
}

type Model struct {
	NativeSchema bool   `json:"-"`
	ID           string `json:"id"`
	Structured   bool   `json:"structured"`
	Free         bool   `json:"free"`
	PriceKnown   bool   `json:"priceKnown"`
	InputPrice   int64  `json:"inputPrice"`
	OutputPrice  int64  `json:"outputPrice"`
}

type Failure struct {
	Code       string
	Retry      bool
	RetryAfter time.Duration
}

func (f Failure) Error() string { return f.Code }

type Usage struct {
	ActualModel  string
	InputTokens  *int
	OutputTokens *int
}

type Attempt struct {
	ID              int64      `json:"id"`
	ProviderID      int64      `json:"providerId"`
	ProviderVersion int64      `json:"providerVersion"`
	ProviderName    string     `json:"providerName"`
	Kind            string     `json:"kind"`
	Model           string     `json:"model"`
	ActualModel     string     `json:"actualModel"`
	External        bool       `json:"external"`
	Fallback        bool       `json:"fallback"`
	ReservedTokens  int        `json:"reservedTokens"`
	ReservedNanos   int64      `json:"reservedNanos"`
	InputTokens     *int       `json:"inputTokens"`
	OutputTokens    *int       `json:"outputTokens"`
	EstimatedNanos  *int64     `json:"estimatedNanos"`
	Outcome         string     `json:"outcome"`
	CooldownUntil   *time.Time `json:"cooldownUntil"`
	CreatedAt       time.Time  `json:"createdAt"`
}

type Reservation struct {
	Provider     Provider
	InputTokens  int
	OutputTokens int
	CostNanos    int64
	Free         bool
	Fallback     bool
	PayloadHash  string
	Settings     Settings
}
