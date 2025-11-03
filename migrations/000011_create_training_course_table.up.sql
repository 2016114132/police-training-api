CREATE TABLE IF NOT EXISTS training_courses (
    id bigserial PRIMARY KEY,
    course_name text NOT NULL,
    category text,
    credit_hours numeric(5,2),
    topic_lesson text,
    description text
);
