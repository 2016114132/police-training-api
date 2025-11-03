CREATE TABLE IF NOT EXISTS session_facilitators (
    id bigserial PRIMARY KEY,
    session_id bigint NOT NULL REFERENCES training_sessions(id) ON DELETE CASCADE,
    facilitator_id bigint NOT NULL REFERENCES facilitators(id) ON DELETE CASCADE,
    UNIQUE(session_id, facilitator_id)
);
