CREATE TABLE IF NOT EXISTS officer_training (
    id bigserial PRIMARY KEY,
    officer_id bigint NOT NULL REFERENCES officers(id) ON DELETE CASCADE,
    session_id bigint NOT NULL REFERENCES training_sessions(id) ON DELETE CASCADE,
    attendance_status text,
    completion_status text,
    date_completed date,
    UNIQUE(officer_id, session_id)
);
