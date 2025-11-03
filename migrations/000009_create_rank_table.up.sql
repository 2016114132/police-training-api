CREATE TABLE IF NOT EXISTS ranks (
    id bigserial PRIMARY KEY,
    rank_name text NOT NULL,
    rank_abbreviation text
);
