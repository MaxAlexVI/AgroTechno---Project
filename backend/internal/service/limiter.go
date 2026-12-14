package service

import (
	"sync"
	"time"
)

const (
	loginAttemptLimit  = 5
	loginAttemptWindow = 15 * time.Minute
)

// LoginLimiter считает неудачные входы в памяти по паре «логин + IP».
// Пока в окне уже есть limit неудач, новые попытки не записываются:
// иначе окно не заканчивалось бы, пока клиент продолжает стучаться.
type LoginLimiter struct {
	mu       sync.Mutex
	attempts map[string][]time.Time
}

func NewLoginLimiter() *LoginLimiter {
	return &LoginLimiter{attempts: make(map[string][]time.Time)}
}

func loginAttemptKey(login, ip string) string {
	return login + "\n" + ip
}

// Blocked сообщает, что пара уже исчерпала 5 неудач за последние 15 минут.
func (l *LoginLimiter) Blocked(key string, now time.Time) bool {
	l.mu.Lock()
	defer l.mu.Unlock()
	l.prune(now)
	return len(l.attempts[key]) >= loginAttemptLimit
}

// Fail фиксирует неудачную попытку.
func (l *LoginLimiter) Fail(key string, now time.Time) {
	l.mu.Lock()
	defer l.mu.Unlock()
	l.prune(now)
	l.attempts[key] = append(l.attempts[key], now)
}

func (l *LoginLimiter) prune(now time.Time) {
	for key, prev := range l.attempts {
		recent := make([]time.Time, 0, len(prev))
		for _, ts := range prev {
			if now.Sub(ts) < loginAttemptWindow {
				recent = append(recent, ts)
			}
		}
		if len(recent) == 0 {
			delete(l.attempts, key)
			continue
		}
		l.attempts[key] = recent
	}
}
