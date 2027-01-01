-- +goose Up
CREATE TABLE IF NOT EXISTS lecturers (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    staff_number INTEGER NOT NULL UNIQUE, 
    user_id INTEGER NOT NULL UNIQUE REFERENCES users(id) ON DELETE CASCADE,
    department_id INTEGER NOT NULL REFERENCES departments(id) ON DELETE CASCADE,
    academic_rank TEXT NOT NULL CHECK (academic_rank IN (
        'professor',
        'associate_professor',
        'senior_lecturer',
        'lecturer',
        'associate_lecturer',
        'assistant_lecturer',
        'teaching_assistant'
    )),
    employment_type TEXT NOT NULL CHECK (employment_type IN (
        'full_time',
        'part_time',
        'adjunct'
    )),
    created_at TEXT NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at TEXT NOT NULL DEFAULT CURRENT_TIMESTAMP 
);

-- +goose Down
