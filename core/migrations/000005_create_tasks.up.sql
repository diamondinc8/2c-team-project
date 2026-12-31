CREATE TABLE tasks (
    id BIGSERIAL PRIMARY KEY,

    board_id BIGINT NOT NULL REFERENCES boards(id) ON DELETE CASCADE,

    task_title VARCHAR(255) NOT NULL,
    task_description TEXT,

    deadline TIMESTAMPTZ,
    
    created_at TIMESTAMPTZ DEFAULT NOW(),
    updated_at TIMESTAMPTZ DEFAULT NOW()
);