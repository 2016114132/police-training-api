CREATE TABLE IF NOT EXISTS officers (
    id bigserial PRIMARY KEY,
    first_name text NOT NULL,
    middle_name text,
    last_name text NOT NULL,
    sex char(1),
    phone_number text,
    email text,
    registration_number text,
    region_id bigint REFERENCES regions(id) ON DELETE SET NULL,
    posting_id bigint REFERENCES postings(id) ON DELETE SET NULL,
    rank_id bigint REFERENCES ranks(id) ON DELETE SET NULL,
    formation_id bigint REFERENCES formations(id) ON DELETE SET NULL
);
