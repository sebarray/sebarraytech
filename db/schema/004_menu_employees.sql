CREATE TABLE IF NOT EXISTS menu_employees (
  id UUID PRIMARY KEY,
  owner_user_id UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE,
  username TEXT NOT NULL UNIQUE,
  password_hash TEXT NOT NULL,
  active BOOLEAN NOT NULL DEFAULT true,
  created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
  updated_at TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE INDEX IF NOT EXISTS menu_employees_owner_user_id_idx ON menu_employees (owner_user_id, created_at);

CREATE TABLE IF NOT EXISTS menu_employee_sessions (
  id UUID PRIMARY KEY,
  employee_id UUID NOT NULL REFERENCES menu_employees(id) ON DELETE CASCADE,
  token_hash TEXT NOT NULL UNIQUE,
  expires_at TIMESTAMPTZ NOT NULL,
  created_at TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE INDEX IF NOT EXISTS menu_employee_sessions_employee_id_idx ON menu_employee_sessions (employee_id, expires_at);
