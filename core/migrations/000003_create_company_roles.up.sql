CREATE TABLE company_roles (
    id BIGSERIAL PRIMARY KEY,

    role_name VARCHAR(255) NOT NULL,

    user_id BIGINT NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    company_id BIGINT NOT NULL REFERENCES companies(id) ON DELETE CASCADE,

    is_admin BOOLEAN NOT NULL DEFAULT FALSE,
    can_add_users BOOLEAN NOT NULL DEFAULT FALSE,
    can_give_roles BOOLEAN NOT NULL DEFAULT FALSE,

    created_at TIMESTAMPTZ DEFAULT NOW(),
    updated_at TIMESTAMPTZ DEFAULT NOW(),

    CONSTRAINT unique_company_role UNIQUE (role_name, user_id, company_id)
);