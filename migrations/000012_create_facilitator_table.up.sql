CREATE TABLE IF NOT EXISTS facilitators (
    id bigserial PRIMARY KEY,
    first_name text NOT NULL,
    last_name text NOT NULL,
    rank_id bigint REFERENCES ranks(id) ON DELETE SET NULL,
    posting_id bigint REFERENCES postings(id) ON DELETE SET NULL
);
