package httpapi

import (
	"net"
	"net/http"
	"net/netip"
	"sync"
	"time"

	"golang.org/x/time/rate"
)

const credentialBucketLifetime = 5 * time.Minute

type credentialBucket struct {
	limiter  *rate.Limiter
	lastSeen time.Time
}

type credentialLimiter struct {
	mu        sync.Mutex
	buckets   map[string]*credentialBucket
	nextPrune time.Time
}

func (l *credentialLimiter) allow(remote, endpoint string, now time.Time) bool {
	host, _, _ := net.SplitHostPort(remote)
	if ip, err := netip.ParseAddr(host); err == nil {
		ip = ip.Unmap().WithZone("")
		if ip.Is6() {
			ip = netip.PrefixFrom(ip, 64).Masked().Addr()
		}
		host = ip.String()
	}
	key := endpoint + "|" + host
	l.mu.Lock()
	defer l.mu.Unlock()
	if !now.Before(l.nextPrune) {
		for name, bucket := range l.buckets {
			if now.Sub(bucket.lastSeen) > credentialBucketLifetime {
				delete(l.buckets, name)
			}
		}
		l.nextPrune = now.Add(time.Minute)
	}
	bucket := l.buckets[key]
	if bucket == nil {
		if len(l.buckets) >= 4096 {
			return false
		}
		bucket = &credentialBucket{limiter: rate.NewLimiter(rate.Every(6*time.Second), 8)}
		l.buckets[key] = bucket
	}
	bucket.lastSeen = now
	return bucket.limiter.AllowN(now, 1)
}

func (a authentication) acquirePasswordWork(w http.ResponseWriter) bool {
	select {
	case a.passwordWork <- struct{}{}:
		return true
	default:
		credentialBusy(w)
		return false
	}
}

func credentialBusy(w http.ResponseWriter) {
	w.Header().Set("Retry-After", "6")
	fail(w, http.StatusTooManyRequests, "rate_limited", "Muitas tentativas. Aguarde e tente novamente.")
}
