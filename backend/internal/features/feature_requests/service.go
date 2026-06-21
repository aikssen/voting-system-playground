package feature_requests

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/google/uuid"
)

var (
	ErrInvalidInput = errors.New("invalid input")
)

type Service struct {
	repo         *Repository
	duplicateSec int64
	nowFn        func() time.Time
}

type Deps struct {
	Repo             *Repository
	DuplicateWindowS int64
	Now              func() time.Time
}

func NewService(d Deps) *Service {
	if d.Now == nil {
		d.Now = func() time.Time { return time.Now().UTC() }
	}
	if d.DuplicateWindowS == 0 {
		d.DuplicateWindowS = 30 * 24 * 60 * 60
	}
	return &Service{repo: d.Repo, duplicateSec: d.DuplicateWindowS, nowFn: d.Now}
}

type CreateInput struct {
	Title       string
	Description string
	AuthorID    string
}

type CreateOutput struct {
	Item      Item
	Duplicate *DuplicateHit
}

func (s *Service) Create(ctx context.Context, in CreateInput) (CreateOutput, error) {
	title := strings.TrimSpace(in.Title)
	desc := strings.TrimSpace(in.Description)

	fields := map[string]string{}
	if n := utf8.RuneCountInString(title); n < MinTitleRunes || n > MaxTitleRunes {
		fields["title"] = "title must be 2-100 characters"
	}
	if n := utf8.RuneCountInString(desc); n < MinDescriptionRunes || n > MaxDescriptionRunes {
		fields["description"] = "description must be 2-200 characters"
	}
	if len(fields) > 0 {
		return CreateOutput{}, &ValidationError{Fields: fields}
	}

	if hit, err := s.repo.FindRecentDuplicate(ctx, title, s.duplicateSec); err == nil {
		return CreateOutput{Duplicate: &hit}, ErrDuplicate
	} else if !errors.Is(err, ErrNotFound) {
		return CreateOutput{}, err
	}

	fr := FeatureRequest{
		ID:          uuid.Must(uuid.NewV7()).String(),
		Title:       title,
		Description: desc,
		AuthorID:    in.AuthorID,
		CreatedAt:   s.nowFn(),
	}
	if err := s.repo.Insert(ctx, fr); err != nil {
		return CreateOutput{}, err
	}

	author, err := s.lookupAuthorName(ctx, fr.AuthorID)
	if err != nil {
		return CreateOutput{}, err
	}
	return CreateOutput{
		Item: Item{
			ID:          fr.ID,
			Title:       fr.Title,
			Description: fr.Description,
			Author:      author,
			CreatedAt:   fr.CreatedAt.Unix(),
			VoteCount:   0,
			HasVoted:    false,
		},
	}, nil
}

func (s *Service) Get(ctx context.Context, id, viewerID string) (Item, error) {
	fr, err := s.repo.FindByID(ctx, id)
	if err != nil {
		return Item{}, err
	}
	author, err := s.lookupAuthorName(ctx, fr.AuthorID)
	if err != nil {
		return Item{}, err
	}
	hasVoted := false
	if viewerID != "" {
		hasVoted, err = s.repo.HasViewerVoted(ctx, id, viewerID)
		if err != nil {
			return Item{}, err
		}
	}
	votes, err := s.repo.VoteCountFor(ctx, id)
	if err != nil {
		return Item{}, err
	}
	return Item{
		ID:          fr.ID,
		Title:       fr.Title,
		Description: fr.Description,
		Author:      author,
		CreatedAt:   fr.CreatedAt.Unix(),
		VoteCount:   votes,
		HasVoted:    hasVoted,
	}, nil
}

func (s *Service) List(ctx context.Context, q ListQuery) (Page, error) {
	if q.Sort == "" {
		q.Sort = SortTrending
	}
	if !q.Sort.Valid() {
		return Page{}, &ValidationError{Fields: map[string]string{"sort": "invalid sort mode"}}
	}
	if q.Page < 0 {
		q.Page = 1
	}
	if q.Limit < 0 {
		q.Limit = DefaultLimit
	}
	if q.Q != "" {
		if utf8.RuneCountInString(q.Q) > MaxQueryLen {
			return Page{}, &ValidationError{Fields: map[string]string{"q": "query too long"}}
		}
	}
	return s.repo.List(ctx, q)
}

func (s *Service) lookupAuthorName(ctx context.Context, authorID string) (Author, error) {
	name, err := s.repo.GetAuthorName(ctx, authorID)
	if err != nil {
		return Author{}, err
	}
	return Author{ID: authorID, Name: name}, nil
}

type ValidationError struct{ Fields map[string]string }

func (v *ValidationError) Error() string {
	return "validation failed: " + fmt.Sprint(v.Fields)
}
