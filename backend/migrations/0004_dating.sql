CREATE TABLE dating_profiles (
 user_id uuid PRIMARY KEY REFERENCES users ON DELETE CASCADE,
 bio text NOT NULL DEFAULT '' CHECK (char_length(bio)<=500),
 prompt text NOT NULL DEFAULT '' CHECK (char_length(prompt)<=300),
 gender text NOT NULL CHECK (gender IN ('man','woman','nonbinary')),
 interested_in text[] NOT NULL CHECK (cardinality(interested_in) BETWEEN 1 AND 3 AND interested_in <@ ARRAY['man','woman','nonbinary']),
 min_age integer NOT NULL CHECK (min_age BETWEEN 18 AND 120),
 max_age integer NOT NULL CHECK (max_age BETWEEN min_age AND 120),
 intention text NOT NULL CHECK (intention IN ('relationship','casual','figuring_it_out')),
 discoverable boolean NOT NULL DEFAULT false,
 show_communities boolean NOT NULL DEFAULT false,
 updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE TABLE dating_actions (
 actor_id uuid NOT NULL REFERENCES users ON DELETE CASCADE,
 target_id uuid NOT NULL REFERENCES users ON DELETE CASCADE,
 action text NOT NULL CHECK (action IN ('like','pass')),
 created_at timestamptz NOT NULL DEFAULT now(),
 PRIMARY KEY(actor_id,target_id), CHECK (actor_id<>target_id)
);
CREATE TABLE matches (
 id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
 user_low uuid NOT NULL REFERENCES users ON DELETE CASCADE,
 user_high uuid NOT NULL REFERENCES users ON DELETE CASCADE,
 status text NOT NULL DEFAULT 'active' CHECK (status IN ('active','ended')),
 created_at timestamptz NOT NULL DEFAULT now(), ended_at timestamptz,
 CHECK(user_low<user_high), UNIQUE(user_low,user_high)
);
CREATE INDEX matches_high ON matches(user_high,created_at DESC);
CREATE INDEX matches_low ON matches(user_low,created_at DESC);
ALTER TABLE notifications ADD COLUMN match_id uuid REFERENCES matches ON DELETE CASCADE;
