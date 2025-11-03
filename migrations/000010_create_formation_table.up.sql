CREATE TABLE IF NOT EXISTS formations (
    id bigserial PRIMARY KEY,
    formation_name text NOT NULL,
    region_id bigint REFERENCES regions(id) ON DELETE SET NULL
);
