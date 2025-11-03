CREATE TABLE IF NOT EXISTS training_sessions (
    id bigserial PRIMARY KEY,
    course_id bigint NOT NULL REFERENCES training_courses(id) ON DELETE CASCADE,
    session_date date,
    start_time time,
    end_time time,
    location text,
    formation_id bigint REFERENCES formations(id) ON DELETE SET NULL,
    unit_branch text
);
