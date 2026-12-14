package service

import "time"

// Clock позволяет подменять время в проверках сессии и лимита входа.
type Clock interface {
	Now() time.Time
}

type SystemClock struct{}

func (SystemClock) Now() time.Time { return time.Now() }
