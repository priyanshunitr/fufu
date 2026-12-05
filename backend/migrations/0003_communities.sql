CREATE TABLE communities (
    id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    slug text NOT NULL UNIQUE,
    name text NOT NULL CHECK(char_length(name) BETWEEN 2 AND 50),
    description text NOT NULL CHECK(char_length(description)<=500),
    icon text NOT NULL DEFAULT 'users',
    rules text NOT NULL DEFAULT 'Be respectful. Stay on topic. Share thoughtfully.',
    status text NOT NULL DEFAULT 'active' CHECK(status IN ('active','archived')),
    created_at timestamptz NOT NULL DEFAULT now()
);
INSERT INTO communities(slug,name,description,icon) VALUES
('developers','Developers','Build something, ask a question, share what you learned.','code'),
('designers','Designers','Design critiques, creative experiments, and fresh perspectives.','pen-tool'),
('music','Music','The songs, artists, and live moments worth sharing.','music'),
('gaming','Gaming','Find your next co-op partner or talk about your latest game.','monitor'),
('photography','Photography','Tell stories through your lens and plan your next photo walk.','camera'),
('sports','Sports','Talk games, training, and your favourite teams.','activity');
CREATE TABLE community_memberships (
    community_id uuid NOT NULL REFERENCES communities ON DELETE CASCADE,
    user_id uuid NOT NULL REFERENCES users ON DELETE CASCADE,
    role text NOT NULL DEFAULT 'member' CHECK(role IN ('member','moderator')),
    joined_at timestamptz NOT NULL DEFAULT now(),
    PRIMARY KEY(community_id,user_id)
);
CREATE INDEX memberships_user ON community_memberships(user_id,community_id);
CREATE TABLE posts (
    id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    community_id uuid NOT NULL REFERENCES communities,
    author_id uuid REFERENCES users ON DELETE SET NULL,
    client_id uuid NOT NULL,
    title text NOT NULL DEFAULT '' CHECK(char_length(title)<=120),
    body text NOT NULL CHECK(char_length(body)<=4000),
    status text NOT NULL DEFAULT 'active' CHECK(status IN ('active','deleted','removed')),
    created_at timestamptz NOT NULL DEFAULT now(),
    updated_at timestamptz,
    UNIQUE(author_id,client_id)
);
CREATE INDEX posts_feed ON posts(community_id,created_at DESC,id DESC) WHERE status='active';
CREATE TABLE comments (
    id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    post_id uuid NOT NULL REFERENCES posts ON DELETE CASCADE,
    author_id uuid REFERENCES users ON DELETE SET NULL,
    parent_id uuid,
    client_id uuid NOT NULL,
    body text NOT NULL CHECK(char_length(body)<=1000),
    status text NOT NULL DEFAULT 'active' CHECK(status IN ('active','deleted','removed')),
    created_at timestamptz NOT NULL DEFAULT now(),
    updated_at timestamptz,
    UNIQUE(author_id,client_id), UNIQUE(post_id,id),
    FOREIGN KEY(post_id,parent_id) REFERENCES comments(post_id,id)
);
CREATE INDEX comments_post ON comments(post_id,created_at DESC,id DESC);
CREATE TABLE post_reactions (
    post_id uuid NOT NULL REFERENCES posts ON DELETE CASCADE,
    user_id uuid NOT NULL REFERENCES users ON DELETE CASCADE,
    PRIMARY KEY(post_id,user_id)
);
ALTER TABLE reports ADD COLUMN post_id uuid REFERENCES posts ON DELETE CASCADE;
ALTER TABLE reports ADD COLUMN comment_id uuid REFERENCES comments ON DELETE CASCADE;
ALTER TABLE reports ADD COLUMN evidence jsonb NOT NULL DEFAULT '{}';
ALTER TABLE reports ADD CONSTRAINT report_content_target CHECK (NOT (post_id IS NOT NULL AND comment_id IS NOT NULL));
CREATE TABLE notification_preferences (
    user_id uuid PRIMARY KEY REFERENCES users ON DELETE CASCADE,
    community boolean NOT NULL DEFAULT true,
    dating boolean NOT NULL DEFAULT true
);
CREATE TABLE notifications (
    id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    user_id uuid NOT NULL REFERENCES users ON DELETE CASCADE,
    actor_id uuid REFERENCES users ON DELETE SET NULL,
    kind text NOT NULL,
    post_id uuid REFERENCES posts ON DELETE CASCADE,
    comment_id uuid REFERENCES comments ON DELETE CASCADE,
    dedupe_key text NOT NULL UNIQUE,
    read_at timestamptz,
    created_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX notifications_inbox ON notifications(user_id,created_at DESC,id DESC);
