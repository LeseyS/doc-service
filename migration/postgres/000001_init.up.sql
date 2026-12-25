CREATE TABLE users (
    login         text PRIMARY KEY,
    password_hash bytea NOT NULL
);

CREATE TABLE documents (
    id         uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    owner      text NOT NULL REFERENCES users (login),
    name       text NOT NULL,
    mime       text NOT NULL,
    public     boolean NOT NULL,
    grants     text[] NOT NULL DEFAULT '{}',
    created_at timestamptz NOT NULL DEFAULT now(),
    payload    json,
    content    bytea,
    CHECK (payload IS NOT NULL OR content IS NOT NULL)
);

CREATE INDEX documents_owner_name_created_idx ON documents (owner, name, created_at, id);
