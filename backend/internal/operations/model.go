package operations

import (
	"encoding/json"
	"time"
)

type Policy struct {
	Enabled          bool `json:"enabled"`
	AlertDays        int  `json:"alertDays"`
	DeliveryDays     int  `json:"deliveryDays"`
	NotificationDays int  `json:"notificationDays"`
}

func (p Policy) Valid() bool {
	for _, days := range []int{p.AlertDays, p.DeliveryDays, p.NotificationDays} {
		if days != 0 && (days < 7 || days > 3650) {
			return false
		}
	}
	return true
}

type Audit struct {
	ID        int64           `json:"id"`
	Actor     string          `json:"actor"`
	Kind      string          `json:"kind"`
	Details   json.RawMessage `json:"details"`
	CreatedAt time.Time       `json:"createdAt"`
}

type Cleanup struct {
	Alerts        int64 `json:"alerts"`
	Deliveries    int64 `json:"deliveries"`
	Notifications int64 `json:"notifications"`
}

type Notification struct {
	ID         int64     `json:"id"`
	Kind       string    `json:"kind"`
	Message    string    `json:"message"`
	IncidentID *int64    `json:"incidentId"`
	Read       bool      `json:"read"`
	CreatedAt  time.Time `json:"createdAt"`
}

type ErrorCount struct {
	Code  string `json:"code"`
	Count int64  `json:"count"`
}

type Diagnostics struct {
	LastDeliveryAt *time.Time   `json:"lastDeliveryAt"`
	LastSuccessAt  *time.Time   `json:"lastSuccessAt"`
	Received       int64        `json:"received"`
	Applied        int64        `json:"applied"`
	Ignored        int64        `json:"ignored"`
	Truncated      int64        `json:"truncated"`
	Unlinked       int64        `json:"unlinked"`
	Errors         []ErrorCount `json:"errors"`
}
