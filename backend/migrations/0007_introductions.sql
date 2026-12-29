-- Existing conversations are mutual matches. A first message can now start
-- a conversation before the second like, without granting match privileges.
ALTER TABLE matches ADD COLUMN mutual boolean NOT NULL DEFAULT true;
CREATE INDEX likes_received ON dating_actions(target_id,created_at DESC,actor_id DESC) WHERE action='like';
CREATE INDEX likes_sent ON dating_actions(actor_id,created_at DESC,target_id DESC) WHERE action='like';
CREATE INDEX messages_participants ON messages(match_id,sender_id);
