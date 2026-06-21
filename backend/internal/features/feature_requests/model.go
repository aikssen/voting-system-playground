package feature_requests

import "time"

type FeatureRequest struct {
	ID          string
	Title       string
	Description string
	AuthorID    string
	CreatedAt   time.Time
}

type Author struct {
	ID   string `json:"id"`
	Name string `json:"name"`
}

type Item struct {
	ID          string `json:"id"`
	Title       string `json:"title"`
	Description string `json:"description"`
	Author      Author `json:"author"`
	CreatedAt   int64  `json:"created_at"`
	VoteCount   int    `json:"vote_count"`
	HasVoted    bool   `json:"has_voted"`
}

type Page struct {
	Items   []Item `json:"items"`
	Page    int    `json:"page"`
	Limit   int    `json:"limit"`
	Total   int    `json:"total"`
	HasMore bool   `json:"has_more"`
}

type SortMode string

const (
	SortTrending  SortMode = "trending"
	SortMostVoted SortMode = "most_voted"
	SortNewest    SortMode = "newest"
)

func (s SortMode) Valid() bool {
	switch s {
	case SortTrending, SortMostVoted, SortNewest:
		return true
	}
	return false
}

type ListQuery struct {
	Q        string
	Sort     SortMode
	Page     int
	Limit    int
	ViewerID string
}

const (
	MinTitleRunes       = 2
	MaxTitleRunes       = 100
	MinDescriptionRunes = 2
	MaxDescriptionRunes = 200
	MaxQueryLen         = 100
	DefaultLimit        = 20
	MaxLimit            = 100
)
