CREATE TABLE project_roles (
    id BIGSERIAL PRIMARY KEY,

    role_name VARCHAR(100) NOT NULL,

    user_id BIGINT NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    project_id BIGINT NOT NULL REFERENCES projects(id) ON DELETE CASCADE,

    is_admin BOOLEAN NOT NULL DEFAULT FALSE,
    can_add_users BOOLEAN NOT NULL DEFAULT FALSE,
    can_give_roles BOOLEAN NOT NULL DEFAULT FALSE,

    created_at TIMESTAMPTZ DEFAULT NOW(),
    updated_at TIMESTAMPTZ DEFAULT NOW(),

    CONSTRAINT unique_user_project UNIQUE (user_id, project_id)
);