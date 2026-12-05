CREATE TABLE messages (
 id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
 sequence bigint GENERATED ALWAYS AS IDENTITY UNIQUE,
 match_id uuid NOT NULL REFERENCES matches ON DELETE CASCADE,
 sender_id uuid NOT NULL REFERENCES users ON DELETE CASCADE,
 client_id uuid NOT NULL,
 body text NOT NULL CHECK(char_length(body) BETWEEN 1 AND 2000),
 created_at timestamptz NOT NULL DEFAULT clock_timestamp(),
 UNIQUE(sender_id,client_id)
);
CREATE INDEX messages_history ON messages(match_id,created_at DESC,id DESC);
CREATE TABLE conversation_states (
 match_id uuid NOT NULL REFERENCES matches ON DELETE CASCADE,
 user_id uuid NOT NULL REFERENCES users ON DELETE CASCADE,
 read_sequence bigint NOT NULL DEFAULT 0,
 hidden boolean NOT NULL DEFAULT false,
 PRIMARY KEY(match_id,user_id)
);
ALTER TABLE reports ADD COLUMN message_id uuid REFERENCES messages ON DELETE CASCADE;
ALTER TABLE reports DROP CONSTRAINT report_content_target;
ALTER TABLE reports ADD CONSTRAINT report_content_target CHECK (num_nonnulls(post_id,comment_id,message_id)<=1);
ALTER TABLE notifications ADD COLUMN message_id uuid REFERENCES messages ON DELETE CASCADE;
CREATE TABLE deletion_jobs (
 user_id uuid PRIMARY KEY REFERENCES users ON DELETE CASCADE,
 requested_at timestamptz NOT NULL DEFAULT now()
);
CREATE TABLE support_tickets (
 id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
 user_id uuid REFERENCES users ON DELETE CASCADE,
 email text NOT NULL,
 category text NOT NULL CHECK(category IN('help','appeal','feedback')),
 body text NOT NULL CHECK(char_length(body) BETWEEN 1 AND 2000),
 status text NOT NULL DEFAULT 'open' CHECK(status IN('open','resolved')),
 response text NOT NULL DEFAULT '',
 created_at timestamptz NOT NULL DEFAULT now()
);
