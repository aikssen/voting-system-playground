CREATE TABLE users (
    id              TEXT PRIMARY KEY,
    name            TEXT NOT NULL,
    email           TEXT NOT NULL UNIQUE,
    password_hash   TEXT NOT NULL,
    created_at      INTEGER NOT NULL
);

CREATE INDEX idx_users_email ON users(email);

CREATE TABLE feature_requests (
    id              TEXT PRIMARY KEY,
    title           TEXT NOT NULL,
    description     TEXT NOT NULL,
    author_id       TEXT NOT NULL,
    created_at      INTEGER NOT NULL,
    FOREIGN KEY (author_id) REFERENCES users(id) ON DELETE NO ACTION
);

CREATE INDEX idx_fr_created_at ON feature_requests(created_at);
CREATE INDEX idx_fr_author_id  ON feature_requests(author_id);
CREATE INDEX idx_fr_normalized_title ON feature_requests(LOWER(TRIM(title)));

CREATE TABLE votes (
    id                   TEXT PRIMARY KEY,
    user_id              TEXT NOT NULL,
    feature_request_id   TEXT NOT NULL,
    created_at           INTEGER NOT NULL,
    UNIQUE (user_id, feature_request_id),
    FOREIGN KEY (user_id) REFERENCES users(id) ON DELETE NO ACTION,
    FOREIGN KEY (feature_request_id) REFERENCES feature_requests(id) ON DELETE NO ACTION
);

CREATE INDEX idx_votes_fr_id       ON votes(feature_request_id);
CREATE INDEX idx_votes_created_at  ON votes(created_at);
