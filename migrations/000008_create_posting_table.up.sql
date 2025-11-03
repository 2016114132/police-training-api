CREATE TABLE IF NOT EXISTS postings (
    id bigserial PRIMARY KEY,
    posting_name text NOT NULL,
    posting_abbreviation text
);
