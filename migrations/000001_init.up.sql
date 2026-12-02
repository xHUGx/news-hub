CREATE TABLE IF NOT EXISTS users (
                                       id BIGSERIAL PRIMARY KEY,
                                       email TEXT NOT NULL UNIQUE,
                                       password_hash TEXT NOT NULL ,
                                       created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE TABLE IF NOT EXISTS tabs (
                                     id BIGSERIAL PRIMARY KEY,
                                     user_id BIGINT NOT NULL REFERENCES users(id) ON DELETE CASCADE,
                                     title TEXT NOT NULL,
                                     position INT NOT NULL DEFAULT 0
);

CREATE TABLE IF NOT EXISTS sources (
                                      id BIGSERIAL PRIMARY KEY,
                                      tab_id BIGINT NOT NULL REFERENCES tabs(id) ON DELETE CASCADE,
                                      name TEXT NOT NULL,
                                      feed_url TEXT NOT NULL,
                                      last_fetched_at TIMESTAMPTZ
);

CREATE TABLE IF NOT EXISTS articles (
                                       id BIGSERIAL PRIMARY KEY,
                                       source_id BIGINT NOT NULL REFERENCES sources(id) ON DELETE CASCADE,
                                       title TEXT NOT NULL,
                                       summary TEXT NOT NULL DEFAULT '',
                                       content TEXT NOT NULL,
                                       original_url TEXT NOT NULL UNIQUE,
                                       published_at TIMESTAMPTZ NOT NULL,
                                       is_read BOOLEAN NOT NULL DEFAULT FALSE
);
