CREATE TABLE tasks (
    id BIGSERIAL PRIMARY KEY,

    column_id BIGINT NOT NULL REFERENCES columns(id) ON DELETE CASCADE,

    task_title VARCHAR(255) NOT NULL,
    task_description TEXT,

    is_end BOOLEAN,
    deadline TIMESTAMPTZ,
    
    created_at TIMESTAMPTZ DEFAULT NOW(),
    updated_at TIMESTAMPTZ DEFAULT NOW()
);