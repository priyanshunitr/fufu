CREATE TABLE users (
    id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    email text NOT NULL UNIQUE CHECK (email = lower(email)),
    birth_date date,
    status text NOT NULL DEFAULT 'active' CHECK (status IN ('active','suspended','deleting')),
    role text NOT NULL DEFAULT 'member' CHECK (role IN ('member','moderator','admin')),
    admin_totp bytea,
    created_at timestamptz NOT NULL DEFAULT now()
);
CREATE TABLE community_profiles (
    user_id uuid PRIMARY KEY REFERENCES users ON DELETE CASCADE,
    display_name text NOT NULL DEFAULT '' CHECK (char_length(display_name) <= 50),
    bio text NOT NULL DEFAULT '' CHECK (char_length(bio) <= 500),
    interests text[] NOT NULL DEFAULT '{}'
);
CREATE TABLE verification_challenges (
    email text PRIMARY KEY,
    digest bytea NOT NULL,
    expires_at timestamptz NOT NULL,
    created_at timestamptz NOT NULL DEFAULT now(),
    attempts integer NOT NULL DEFAULT 0,
    consumed boolean NOT NULL DEFAULT false
);
CREATE TABLE sessions (
    id uuid NOT NULL UNIQUE DEFAULT gen_random_uuid(),
    token_hash bytea PRIMARY KEY,
    user_id uuid NOT NULL REFERENCES users ON DELETE CASCADE,
    csrf_token text NOT NULL,
    label text NOT NULL,
    expires_at timestamptz NOT NULL,
    admin_until timestamptz,
    created_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX sessions_user ON sessions(user_id);
CREATE TABLE admin_totp_steps (
    user_id uuid NOT NULL REFERENCES users ON DELETE CASCADE,
    step bigint NOT NULL,
    PRIMARY KEY(user_id,step)
);
CREATE TABLE request_limits (
    key text PRIMARY KEY,
    hits integer NOT NULL,
    expires_at timestamptz NOT NULL
);
CREATE TABLE blocks (
    actor_id uuid NOT NULL REFERENCES users ON DELETE CASCADE,
    target_id uuid NOT NULL REFERENCES users ON DELETE CASCADE,
    created_at timestamptz NOT NULL DEFAULT now(),
    PRIMARY KEY(actor_id,target_id), CHECK(actor_id<>target_id)
);
CREATE INDEX blocks_target ON blocks(target_id,actor_id);
CREATE TABLE reports (
    id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    reporter_id uuid REFERENCES users ON DELETE SET NULL,
    target_user_id uuid NOT NULL REFERENCES users ON DELETE CASCADE,
    category text NOT NULL CHECK(category IN ('spam','harassment','inappropriate','privacy','other')),
    details text NOT NULL CHECK(char_length(details)<=1000),
    status text NOT NULL DEFAULT 'open' CHECK(status IN ('open','reviewed','actioned')),
    resolution text NOT NULL DEFAULT '',
    assigned_to uuid REFERENCES users ON DELETE SET NULL,
    created_at timestamptz NOT NULL DEFAULT now()
);
CREATE TABLE moderation_actions (
    id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    actor_id uuid REFERENCES users ON DELETE SET NULL,
    report_id uuid REFERENCES reports ON DELETE SET NULL,
    action text NOT NULL,
    note text NOT NULL,
    created_at timestamptz NOT NULL DEFAULT now()
);
CREATE TABLE media (
    id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    owner_id uuid NOT NULL REFERENCES users ON DELETE CASCADE,
    file_key text NOT NULL UNIQUE,
    created_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX media_owner ON media(owner_id);
