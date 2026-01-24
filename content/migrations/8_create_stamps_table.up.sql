CREATE TABLE article_stamps (
    id BIGSERIAL PRIMARY KEY,
    article_id BIGINT NOT NULL REFERENCES articles(id) ON DELETE CASCADE,
    alias TEXT NOT NULL,
    icon TEXT NOT NULL,
    color TEXT NOT NULL,
    style TEXT NOT NULL,
    border TEXT NOT NULL,
    shape TEXT NOT NULL,
    pos_x FLOAT NOT NULL,
    pos_y FLOAT NOT NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX idx_article_stamps_article_id ON article_stamps(article_id);
