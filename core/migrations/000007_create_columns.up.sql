CREATE TABLE columns (
    id BIGSERIAL PRIMARY KEY,
    column_name VARCHAR(255) NOT NULL,
    board_id BIGINT NOT NULL REFERENCES boards(id) ON DELETE CASCADE,
    
    created_at TIMESTAMPTZ DEFAULT NOW(),
    updated_at TIMESTAMPTZ DEFAULT NOW(),

    CONSTRAINT unique_column_name UNIQUE (column_name, board_id)
);