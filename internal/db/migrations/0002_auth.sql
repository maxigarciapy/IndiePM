CREATE TABLE users (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    display_name TEXT NOT NULL,
    email TEXT,
    role TEXT NOT NULL DEFAULT 'member'
    CHECK (role IN ('owner', 'admin', 'member')),
    created_at TIMESTAMP WITH TIME ZONE NOT NULL DEFAULT now(),
    updated_at TIMESTAMP WITH TIME ZONE NOT NULL DEFAULT now()
);

CREATE UNIQUE INDEX idx_users_email ON (lower(email)) WHERE email IS NOT NULL;

CREATE TABLE user_keys (
  id UUID PRIMARY KEY DEFAULT gen_random_uuid(), --key id in ID file
  user_id UUID NOT NULL REFERENCES users(id),
  public_key BYTEA NOT NULL UNIQUE CHECK (octet_length(public_key) = 32), --Ed25519 public key
  label TEXT NOT NULL DEFAULT '',
  created_at TIMESTAMP WITH TIME ZONE NOT NULL DEFAULT now(),
  last_used_at TIMESTAMPTZ,
  revoked_at TIMESTAMPTZ,
);

CREATE INDEX user_keys_user_id ON user_keys(user_id);

CREATE TABLE login_challenges (
  id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
  nonce BYTEA NOT NULL CHECK (octet_length(nonce) = 32), --Ed25519 nonce
  created_at TIMESTAMP WITH TIME ZONE NOT NULL DEFAULT now(),
  expires_at TIMESTAMP WITH TIME ZONE NOT NULL,
  used_at TIMESTAMPTZ
);

CREATE TABLE sessions (
  token_hash BYTEA PRIMARY KEY CHECK (octet_length(token_hash) = 32), --SHA256 of session token
  user_id UUID NOT NULL REFERENCES users(id),
  key_id UUID REFERENCES user_keys(id),
  created_at TIMESTAMP WITH TIME ZONE NOT NULL DEFAULT now(),
  last_seen_at TIMESTAMPTZ DEFAULT now(),
  expires_at TIMESTAMPTZ NOT NULL,
  user_agent TEXT NOT NULL DEFAULT '',
);

CREATE INDEX sessions_user_id ON sessions(user_id);
CREATE INDEX sessions_key_id ON sessions(expires_at);
