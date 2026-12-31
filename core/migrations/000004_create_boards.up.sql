CREATE TABLE boards (
    id BIGSERIAL PRIMARY KEY,
    
    project_id BIGINT NOT NULL REFERENCES projects(id) ON DELETE CASCADE,
    board_name VARCHAR(255) NOT NULL,

    created_at TIMESTAMPTZ DEFAULT NOW(),
    updated_at TIMESTAMPTZ DEFAULT NOW()
);