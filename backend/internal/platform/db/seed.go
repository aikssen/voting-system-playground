package db

import (
	"context"
	"database/sql"
	"fmt"
	"math/rand/v2"

	"github.com/google/uuid"
	"golang.org/x/crypto/bcrypt"
)

type seedUser struct {
	Name          string
	Email         string
	PlainPassword string
}

type seedFeature struct {
	Title       string
	Description string
	AuthorEmail string
	HoursAgo    int
}

type seedVote struct {
	VoterEmail string
	FeatureIdx int
	HoursAgo   int
}

var seedUsers = []seedUser{
	{"Ever Cifuentes", "ever@soundflow.test", "soundflow!"},
	{"Ada Lovelace", "ada@soundflow.test", "soundflow!"},
	{"Linus Torvalds", "linus@soundflow.test", "soundflow!"},
	{"Grace Hopper", "grace@soundflow.test", "soundflow!"},
	{"Alan Turing", "alan@soundflow.test", "soundflow!"},
	{"Margaret Hamilton", "margaret@soundflow.test", "soundflow!"},
	{"Dennis Ritchie", "dennis@soundflow.test", "soundflow!"},
	{"Barbara Liskov", "barbara@soundflow.test", "soundflow!"},
	{"John Carmack", "john@soundflow.test", "soundflow!"},
	{"Frances Allen", "frances@soundflow.test", "soundflow!"},
	{"Donald Knuth", "donald@soundflow.test", "soundflow!"},
	{"Jean Sammet", "jean@soundflow.test", "soundflow!"},
}

var seedFeatures = []seedFeature{
	{"Offline Downloads", "Download playlists for flights and travel.", "ever@soundflow.test", 1},
	{"Lossless Audio", "Stream in CD-quality lossless formats.", "ada@soundflow.test", 2},
	{"Sleep Timer", "Auto-pause playback after N minutes.", "linus@soundflow.test", 3},
	{"Lyrics View", "Real-time synced lyrics for the current track.", "grace@soundflow.test", 4},
	{"Crossfade", "Smooth transitions between consecutive tracks.", "alan@soundflow.test", 5},
	{"Equalizer", "10-band EQ with presets.", "margaret@soundflow.test", 6},
	{"Collaborative Playlists", "Let friends add tracks to a shared queue.", "dennis@soundflow.test", 8},
	{"Apple Watch App", "Native watchOS app with offline caching.", "barbara@soundflow.test", 10},
	{"CarPlay Improvements", "Faster library access and gapless playback.", "john@soundflow.test", 12},
	{"Last.fm Scrobbling", "Scrobble plays to Last.fm.", "frances@soundflow.test", 14},
	{"Discovery Mix", "Weekly 30-track mix tuned to your taste.", "donald@soundflow.test", 16},
	{"Smart Shuffle", "Inject familiar-but-forgotten tracks between new ones.", "jean@soundflow.test", 18},
	{"Hi-Res Audio", "24-bit / 96 kHz streams for premium subscribers.", "ever@soundflow.test", 20},
	{"Concert Alerts", "Get notified when artists you follow announce shows nearby.", "ada@soundflow.test", 24},
	{"Vinyl Mode", "Add crackle and surface noise to a track.", "linus@soundflow.test", 30},
	{"Listen Together", "Synchronous listening session with friends.", "grace@soundflow.test", 36},
	{"Spatial Audio", "Dolby Atmos mixes for supported headphones.", "alan@soundflow.test", 48},
	{"Music Videos", "Watch the official video for the current track.", "margaret@soundflow.test", 60},
	{"AI Mood Playlists", "Generate a playlist from a one-line mood prompt.", "dennis@soundflow.test", 72},
	{"Bandcamp Integration", "Import Bandcamp purchases into your library.", "barbara@soundflow.test", 96},
	{"Radio Mode", "Endless radio starting from any track.", "john@soundflow.test", 120},
	{"Headphone Optimization", "Tune output to your specific headphone model.", "frances@soundflow.test", 144},
	{"Playlist Folders", "Group playlists into collapsible folders.", "donald@soundflow.test", 168},
	{"Release Radar", "Friday-morning new-release digest.", "jean@soundflow.test", 200},
	{"Genre Stations", "Curated stations by micro-genre.", "ever@soundflow.test", 240},
	{"Vinyl Scan", "Identify a track from a 10-second sample.", "ada@soundflow.test", 280},
	{"Listening Streaks", "Daily listening streaks with a weekly summary.", "linus@soundflow.test", 14 * 24},
	{"Import from Spotify", "Bring playlists and library from Spotify.", "grace@soundflow.test", 2 * 24},
	{"Family Plan", "Up to 6 accounts on a single plan.", "alan@soundflow.test", 4 * 24},
	{"Studio-quality Mastering", "Stream album-master-quality tracks for select releases.", "margaret@soundflow.test", 6 * 24},
}

var seedVoteDistribution = []int{
	11, 11, 10, 11, 9, 7, 8, 5, 11, 7,
	8, 5, 11, 4, 3, 7, 6, 3, 5, 2,
	4, 3, 3, 2, 2, 1, 11, 11, 9, 6,
}

func RunSeed(ctx context.Context, db *sql.DB, nowUnix int64) error {
	rng := rand.New(rand.NewPCG(1, 2))

	tx, err := db.BeginTx(ctx, nil)
	if err != nil {
		return fmt.Errorf("begin seed tx: %w", err)
	}
	defer func() { _ = tx.Rollback() }()

	userIDs := make(map[string]string, len(seedUsers))
	for _, u := range seedUsers {
		hash, err := bcrypt.GenerateFromPassword([]byte(u.PlainPassword), 12)
		if err != nil {
			return fmt.Errorf("hash password for %s: %w", u.Email, err)
		}
		id := uuid.Must(uuid.NewV7()).String()
		userIDs[u.Email] = id
		createdAt := nowUnix - int64(rng.IntN(7*24))*3600
		if _, err := tx.ExecContext(ctx,
			`INSERT INTO users (id, name, email, password_hash, created_at) VALUES (?, ?, ?, ?, ?)`,
			id, u.Name, u.Email, string(hash), createdAt,
		); err != nil {
			return fmt.Errorf("insert user %s: %w", u.Email, err)
		}
	}

	featureIDs := make([]string, len(seedFeatures))
	for i, f := range seedFeatures {
		id := uuid.Must(uuid.NewV7()).String()
		featureIDs[i] = id
		authorID, ok := userIDs[f.AuthorEmail]
		if !ok {
			return fmt.Errorf("seed feature %q: unknown author %s", f.Title, f.AuthorEmail)
		}
		createdAt := nowUnix - int64(f.HoursAgo)*3600
		if _, err := tx.ExecContext(ctx,
			`INSERT INTO feature_requests (id, title, description, author_id, created_at) VALUES (?, ?, ?, ?, ?)`,
			id, f.Title, f.Description, authorID, createdAt,
		); err != nil {
			return fmt.Errorf("insert feature %q: %w", f.Title, err)
		}
	}

	emails := make([]string, 0, len(seedUsers))
	for e := range userIDs {
		emails = append(emails, e)
	}

	usedPairs := make(map[[2]string]bool, 200)
	totalVotes := 0
	maxPerFeature := len(seedUsers) - 1
	for fi, count := range seedVoteDistribution {
		if count > maxPerFeature {
			count = maxPerFeature
		}
		for v := 0; v < count; v++ {
			attempts := 0
			for {
				attempts++
				if attempts > 50 {
					return fmt.Errorf("could not find unique voter for feature %d after 50 attempts", fi)
				}
				voter := emails[rng.IntN(len(emails))]
				if voter == seedFeatures[fi].AuthorEmail {
					continue
				}
				key := [2]string{voter, featureIDs[fi]}
				if usedPairs[key] {
					continue
				}
				usedPairs[key] = true

				voteID := uuid.Must(uuid.NewV7()).String()
				voterID := userIDs[voter]
				hoursAgo := rng.IntN(seedFeatures[fi].HoursAgo + 1)
				if hoursAgo < 0 {
					hoursAgo = 0
				}
				createdAt := nowUnix - int64(hoursAgo)*3600
				if _, err := tx.ExecContext(ctx,
					`INSERT INTO votes (id, user_id, feature_request_id, created_at) VALUES (?, ?, ?, ?)`,
					voteID, voterID, featureIDs[fi], createdAt,
				); err != nil {
					return fmt.Errorf("insert vote: %w", err)
				}
				totalVotes++
				break
			}
		}
	}

	if err := tx.Commit(); err != nil {
		return fmt.Errorf("commit seed tx: %w", err)
	}
	return nil
}
