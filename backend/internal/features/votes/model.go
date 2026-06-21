package votes

import "time"

type Vote struct {
	ID               string
	UserID           string
	FeatureRequestID string
	CreatedAt        time.Time
}
