package db

import "time"

type Clock interface {
	Now() time.Time
	Unix() int64
}

type RealClock struct{}

func (RealClock) Now() time.Time { return time.Now().UTC() }
func (RealClock) Unix() int64    { return time.Now().UTC().Unix() }
