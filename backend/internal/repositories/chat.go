package repositories

import (
	"context"
	"encoding/json"

	"fufu/backend/internal/models"
)

func NotificationPreferences(ctx context.Context, db DBTX, userID string) (json.RawMessage, error) {
	const query = `SELECT jsonb_build_object('community',COALESCE((SELECT community FROM notification_preferences WHERE user_id=$1),true),'dating',COALESCE((SELECT dating FROM notification_preferences WHERE user_id=$1),true))`
	return one[json.RawMessage](db.QueryRow(ctx, query, userID))
}

// A mutual like opens chat immediately. Otherwise both senders must have
// written, regardless of read receipts or which message page is loaded.
const conversationPhase = `CASE WHEN m.status='ended' THEN 'ended'
 WHEN m.mutual THEN 'open'
 WHEN EXISTS (SELECT FROM messages WHERE match_id=m.id AND sender_id=$1) THEN
    CASE WHEN EXISTS (SELECT FROM messages WHERE match_id=m.id AND sender_id=u.id) THEN 'open' ELSE 'waiting' END
 WHEN EXISTS (SELECT FROM messages WHERE match_id=m.id AND sender_id=u.id) THEN 'reply'
 ELSE 'new' END`

func PreviousMessage(ctx context.Context, db DBTX, matchID, senderID, clientID, body string) (string, error) {
	return one[string](db.QueryRow(ctx, `SELECT id FROM messages WHERE match_id=$1 AND sender_id=$2 AND client_id=$3 AND body=$4`, matchID, senderID, clientID, body))
}

func Match(ctx context.Context, db DBTX, userID, matchID string) (json.RawMessage, error) {
	const query = `SELECT jsonb_build_object('id',m.id,'user_id',u.id,'display_name',p.display_name,'status',m.status,'mutual',m.mutual,'phase',` + conversationPhase + `,'created_at',m.created_at)` + matchFrom + ` WHERE m.id=$2 AND ` + matchAccess
	return one[json.RawMessage](db.QueryRow(ctx, query, userID, matchID))
}

func ConversationStatus(ctx context.Context, db DBTX, userID, matchID string) (string, error) {
	const query = `SELECT m.status` + matchFrom + ` WHERE m.id=$2 AND ` + matchAccess
	return one[string](db.QueryRow(ctx, query, userID, matchID))
}

func Messages(ctx context.Context, db DBTX, userID, matchID, before, beforeID string) (*models.Page, error) {
	const query = `SELECT jsonb_build_object('id',ms.id,'sequence',ms.sequence::text,'client_id',ms.client_id,'body',ms.body,'mine',ms.sender_id=$1,'created_at',ms.created_at,'read',ms.sequence<=COALESCE((SELECT read_sequence FROM conversation_states cs WHERE cs.match_id=ms.match_id AND cs.user_id<>$1),0)) FROM messages ms WHERE ms.match_id=$2 AND (ms.created_at,ms.id)<($3::timestamptz,$4::uuid) ORDER BY ms.created_at DESC,ms.id DESC LIMIT 31`
	return page(ctx, db, query, userID, matchID, before, beforeID)
}

func OtherParticipant(ctx context.Context, db DBTX, userID, matchID string) (string, error) {
	const query = `SELECT u.id` + matchFrom + ` WHERE m.id=$2 AND ` + matchAccess
	return one[string](db.QueryRow(ctx, query, userID, matchID))
}

func WritableConversation(ctx context.Context, db DBTX, userID, matchID, sessionID string) (string, error) {
	const query = `SELECT ` + conversationPhase + matchFrom + ` WHERE m.id=$2 AND ` + matchAccess + ` AND EXISTS(SELECT 1 FROM users WHERE id=$1 AND status='active') AND EXISTS(SELECT 1 FROM sessions WHERE id=$3 AND expires_at>now())`
	return one[string](db.QueryRow(ctx, query, userID, matchID, sessionID))
}

func InsertMessage(ctx context.Context, db DBTX, matchID, senderID, clientID, body string) (string, error) {
	const query = `INSERT INTO messages(match_id,sender_id,client_id,body) VALUES($1,$2,$3,$4) ON CONFLICT(sender_id,client_id) DO UPDATE SET client_id=excluded.client_id WHERE messages.match_id=excluded.match_id AND messages.body=excluded.body RETURNING id`
	return one[string](db.QueryRow(ctx, query, matchID, senderID, clientID, body))
}

func NotifyMessage(ctx context.Context, db DBTX, recipient, senderID, matchID, messageID string) error {
	const query = `INSERT INTO notifications(user_id,actor_id,kind,match_id,message_id,dedupe_key) SELECT $1,$2,'message',$3::uuid,$4::uuid,'message:'||($4::uuid)::text WHERE COALESCE((SELECT dating FROM notification_preferences WHERE user_id=$1),true) ON CONFLICT DO NOTHING`
	_, err := db.Exec(ctx, query, recipient, senderID, matchID, messageID)
	return err
}

func MarkRead(ctx context.Context, db DBTX, userID, messageID, matchID string) (int64, error) {
	const query = `INSERT INTO conversation_states(match_id,user_id,read_sequence) SELECT match_id,$1,sequence FROM messages WHERE id=$2 AND match_id=$3 ON CONFLICT(match_id,user_id) DO UPDATE SET read_sequence=GREATEST(conversation_states.read_sequence,excluded.read_sequence)`
	result, err := db.Exec(ctx, query, userID, messageID, matchID)
	return result.RowsAffected(), err
}

func HideConversation(ctx context.Context, db DBTX, matchID, userID string) error {
	const query = `INSERT INTO conversation_states(match_id,user_id,hidden) VALUES($1,$2,true) ON CONFLICT(match_id,user_id) DO UPDATE SET hidden=true`
	_, err := db.Exec(ctx, query, matchID, userID)
	return err
}

func SaveNotificationPreferences(ctx context.Context, db DBTX, userID string, community, dating bool) error {
	const query = `INSERT INTO notification_preferences(user_id,community,dating) VALUES($1,$2,$3) ON CONFLICT(user_id) DO UPDATE SET community=excluded.community,dating=excluded.dating`
	_, err := db.Exec(ctx, query, userID, community, dating)
	return err
}
