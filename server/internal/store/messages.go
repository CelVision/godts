package store

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"strings"
)

func dedupePositiveIDs(ids []int64) []int64 {
	if len(ids) == 0 {
		return nil
	}
	seen := make(map[int64]bool, len(ids))
	out := make([]int64, 0, len(ids))
	for _, id := range ids {
		if id > 0 && !seen[id] {
			seen[id] = true
			out = append(out, id)
		}
	}
	return out
}

func makeIDPlaceholders(ids []int64) (string, []any) {
	ph := make([]string, len(ids))
	args := make([]any, len(ids))
	for i, id := range ids {
		ph[i] = "?"
		args[i] = id
	}
	return strings.Join(ph, ","), args
}

// CreateMessage persists a new inbox message and returns the created record with timestamp.
func (s *SQLiteStore) CreateMessage(ctx context.Context, msg MessageRecord) (*MessageRecord, error) {
	title := strings.TrimSpace(msg.Title)
	if title == "" {
		return nil, fmt.Errorf("%w: 邮件标题不能为空", ErrMessageValidation)
	}
	if msg.ReceiverID <= 0 {
		return nil, fmt.Errorf("%w: 收件人无效", ErrMessageValidation)
	}
	senderName := strings.TrimSpace(msg.SenderName)
	if senderName == "" {
		if msg.SenderUID == 0 {
			senderName = "系统"
		} else {
			senderName = fmt.Sprintf("用户 #%d", msg.SenderUID)
		}
	}

	res, err := s.db.ExecContext(ctx,
		`INSERT INTO messages (sender_uid, sender_name, receiver_id, title, content, enclosure)
		 VALUES (?, ?, ?, ?, ?, ?)`,
		msg.SenderUID, senderName, msg.ReceiverID, title, msg.Content, msg.Enclosure,
	)
	if err != nil {
		return nil, err
	}
	id, err := res.LastInsertId()
	if err != nil {
		return nil, err
	}
	var out MessageRecord
	var isRead, isClaimed int
	err = s.db.QueryRowContext(ctx,
		`SELECT id, sender_uid, sender_name, receiver_id, title, content, enclosure, is_read, is_claimed, created_at
		 FROM messages WHERE id = ?`,
		id,
	).Scan(&out.ID, &out.SenderUID, &out.SenderName, &out.ReceiverID, &out.Title, &out.Content, &out.Enclosure, &isRead, &isClaimed, &out.CreatedAt)
	if err != nil {
		return nil, err
	}
	out.IsRead = isRead != 0
	out.IsClaimed = isClaimed != 0
	return &out, nil
}

// ListMessages lists a user's inbox ("inbox") or trash ("trash") messages.
func (s *SQLiteStore) ListMessages(ctx context.Context, userID int64, box string, limit, offset int) ([]MessageRecord, int, error) {
	if limit <= 0 {
		limit = 50
	} else if limit > 100 {
		limit = 100
	}
	if offset < 0 {
		offset = 0
	}
	normBox := strings.ToLower(strings.TrimSpace(box))
	if normBox != "trash" {
		normBox = "inbox"
	}

	if normBox == "trash" {
		var total int
		if err := s.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM del_messages WHERE receiver_id = ?`, userID).Scan(&total); err != nil {
			return nil, 0, err
		}
		rows, err := s.db.QueryContext(ctx, `
			SELECT id, orig_id, sender_uid, sender_name, receiver_id, title, content, enclosure, is_read, is_claimed, created_at, deleted_at
			FROM del_messages
			WHERE receiver_id = ?
			ORDER BY deleted_at DESC, id DESC
			LIMIT ? OFFSET ?`,
			userID, limit, offset,
		)
		if err != nil {
			return nil, 0, err
		}
		defer rows.Close()

		out := make([]MessageRecord, 0, limit)
		for rows.Next() {
			var r MessageRecord
			var isRead, isClaimed int
			var delAt sql.NullTime
			if err := rows.Scan(&r.ID, &r.OrigID, &r.SenderUID, &r.SenderName, &r.ReceiverID, &r.Title, &r.Content, &r.Enclosure, &isRead, &isClaimed, &r.CreatedAt, &delAt); err != nil {
				return nil, 0, err
			}
			r.IsRead = isRead != 0
			r.IsClaimed = isClaimed != 0
			if delAt.Valid {
				t := delAt.Time
				r.DeletedAt = &t
			}
			out = append(out, r)
		}
		return out, total, rows.Err()
	}

	var total int
	if err := s.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM messages WHERE receiver_id = ?`, userID).Scan(&total); err != nil {
		return nil, 0, err
	}
	rows, err := s.db.QueryContext(ctx, `
		SELECT id, sender_uid, sender_name, receiver_id, title, content, enclosure, is_read, is_claimed, created_at
		FROM messages
		WHERE receiver_id = ?
		ORDER BY id DESC
		LIMIT ? OFFSET ?`,
		userID, limit, offset,
	)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	out := make([]MessageRecord, 0, limit)
	for rows.Next() {
		var r MessageRecord
		var isRead, isClaimed int
		if err := rows.Scan(&r.ID, &r.SenderUID, &r.SenderName, &r.ReceiverID, &r.Title, &r.Content, &r.Enclosure, &isRead, &isClaimed, &r.CreatedAt); err != nil {
			return nil, 0, err
		}
		r.IsRead = isRead != 0
		r.IsClaimed = isClaimed != 0
		out = append(out, r)
	}
	return out, total, rows.Err()
}

func (s *SQLiteStore) CountUnreadMessages(ctx context.Context, userID int64) (int, error) {
	if userID <= 0 {
		return 0, nil
	}
	var cnt int
	err := s.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM messages WHERE receiver_id = ? AND is_read = 0`, userID).Scan(&cnt)
	return cnt, err
}

func (s *SQLiteStore) MarkMessagesRead(ctx context.Context, userID int64, ids []int64, markAll bool) (int64, error) {
	if markAll {
		res, err := s.db.ExecContext(ctx, `UPDATE messages SET is_read = 1 WHERE receiver_id = ? AND is_read = 0`, userID)
		if err != nil {
			return 0, err
		}
		return res.RowsAffected()
	}
	clean := dedupePositiveIDs(ids)
	if len(clean) == 0 {
		return 0, nil
	}
	ph, idArgs := makeIDPlaceholders(clean)
	args := append([]any{userID}, idArgs...)
	res, err := s.db.ExecContext(ctx,
		fmt.Sprintf(`UPDATE messages SET is_read = 1 WHERE receiver_id = ? AND id IN (%s) AND is_read = 0`, ph),
		args...,
	)
	if err != nil {
		return 0, err
	}
	return res.RowsAffected()
}

func (s *SQLiteStore) ListUnclaimedInboxMessageIDs(ctx context.Context, userID int64) ([]int64, error) {
	rows, err := s.db.QueryContext(ctx,
		`SELECT id FROM messages WHERE receiver_id = ? AND is_claimed = 0 AND TRIM(enclosure) != '' ORDER BY id ASC`,
		userID,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	out := make([]int64, 0)
	for rows.Next() {
		var id int64
		if err := rows.Scan(&id); err != nil {
			return nil, err
		}
		out = append(out, id)
	}
	return out, rows.Err()
}

// ClaimInboxMessageAtomic atomically marks one inbox message as claimed+read when it has an unclaimed enclosure.
func (s *SQLiteStore) ClaimInboxMessageAtomic(ctx context.Context, userID, msgID int64) (*MessageRecord, bool, error) {
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return nil, false, err
	}
	defer func() { _ = tx.Rollback() }()

	res, err := tx.ExecContext(ctx,
		`UPDATE messages SET is_claimed = 1, is_read = 1
		 WHERE id = ? AND receiver_id = ? AND is_claimed = 0 AND TRIM(enclosure) != ''`,
		msgID, userID,
	)
	if err != nil {
		return nil, false, err
	}
	aff, err := res.RowsAffected()
	if err != nil {
		return nil, false, err
	}
	if aff == 0 {
		return nil, false, nil
	}

	var out MessageRecord
	var isRead, isClaimed int
	err = tx.QueryRowContext(ctx,
		`SELECT id, sender_uid, sender_name, receiver_id, title, content, enclosure, is_read, is_claimed, created_at
		 FROM messages WHERE id = ? AND receiver_id = ?`,
		msgID, userID,
	).Scan(&out.ID, &out.SenderUID, &out.SenderName, &out.ReceiverID, &out.Title, &out.Content, &out.Enclosure, &isRead, &isClaimed, &out.CreatedAt)
	if err != nil {
		return nil, false, err
	}
	out.IsRead = isRead != 0
	out.IsClaimed = isClaimed != 0

	if err := tx.Commit(); err != nil {
		return nil, false, err
	}
	return &out, true, nil
}

// SoftDeleteMessages moves matching inbox messages into del_messages atomically.
func (s *SQLiteStore) SoftDeleteMessages(ctx context.Context, userID int64, ids []int64) (int64, error) {
	clean := dedupePositiveIDs(ids)
	if len(clean) == 0 {
		return 0, nil
	}
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return 0, err
	}
	defer func() { _ = tx.Rollback() }()

	ph, idArgs := makeIDPlaceholders(clean)
	args := append([]any{userID}, idArgs...)

	if _, err := tx.ExecContext(ctx,
		fmt.Sprintf(`
			INSERT INTO del_messages (orig_id, sender_uid, sender_name, receiver_id, title, content, enclosure, is_read, is_claimed, created_at)
			SELECT id, sender_uid, sender_name, receiver_id, title, content, enclosure, is_read, is_claimed, created_at
			FROM messages
			WHERE receiver_id = ? AND id IN (%s)`, ph),
		args...,
	); err != nil {
		return 0, err
	}

	res, err := tx.ExecContext(ctx,
		fmt.Sprintf(`DELETE FROM messages WHERE receiver_id = ? AND id IN (%s)`, ph),
		args...,
	)
	if err != nil {
		return 0, err
	}
	moved, err := res.RowsAffected()
	if err != nil {
		return 0, err
	}
	if err := tx.Commit(); err != nil {
		return 0, err
	}
	return moved, nil
}

// HardDeleteMessages permanently deletes selected messages (or all) from del_messages.
func (s *SQLiteStore) HardDeleteMessages(ctx context.Context, userID int64, ids []int64, clearAll bool) (int64, error) {
	if clearAll {
		res, err := s.db.ExecContext(ctx, `DELETE FROM del_messages WHERE receiver_id = ?`, userID)
		if err != nil {
			return 0, err
		}
		return res.RowsAffected()
	}
	clean := dedupePositiveIDs(ids)
	if len(clean) == 0 {
		return 0, nil
	}
	ph, idArgs := makeIDPlaceholders(clean)
	args := append([]any{userID}, idArgs...)
	res, err := s.db.ExecContext(ctx,
		fmt.Sprintf(`DELETE FROM del_messages WHERE receiver_id = ? AND id IN (%s)`, ph),
		args...,
	)
	if err != nil {
		return 0, err
	}
	return res.RowsAffected()
}

// RecoverDeletedMessages restores messages from del_messages to messages in one transaction, charging costPerMsg qiegao per recovered message.
func (s *SQLiteStore) RecoverDeletedMessages(ctx context.Context, userID int64, ids []int64, costPerMsg int) (int, int, int, error) {
	if costPerMsg < 0 {
		costPerMsg = 0
	}
	clean := dedupePositiveIDs(ids)
	if len(clean) == 0 {
		var c2 int
		err := s.db.QueryRowContext(ctx, `SELECT credits2 FROM users WHERE id = ?`, userID).Scan(&c2)
		if errors.Is(err, sql.ErrNoRows) {
			return 0, 0, 0, err
		}
		return 0, 0, c2, err
	}

	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return 0, 0, 0, err
	}
	defer func() { _ = tx.Rollback() }()

	var curCredits2 int
	if err := tx.QueryRowContext(ctx, `SELECT credits2 FROM users WHERE id = ?`, userID).Scan(&curCredits2); err != nil {
		return 0, 0, 0, err
	}

	ph, idArgs := makeIDPlaceholders(clean)
	args := append([]any{userID}, idArgs...)
	rows, err := tx.QueryContext(ctx,
		fmt.Sprintf(`
			SELECT id, sender_uid, sender_name, receiver_id, title, content, enclosure, is_read, is_claimed, created_at
			FROM del_messages
			WHERE receiver_id = ? AND id IN (%s)
			ORDER BY id ASC`, ph),
		args...,
	)
	if err != nil {
		return 0, 0, 0, err
	}

	var matched []MessageRecord
	for rows.Next() {
		var r MessageRecord
		var isRead, isClaimed int
		if err := rows.Scan(&r.ID, &r.SenderUID, &r.SenderName, &r.ReceiverID, &r.Title, &r.Content, &r.Enclosure, &isRead, &isClaimed, &r.CreatedAt); err != nil {
			_ = rows.Close()
			return 0, 0, 0, err
		}
		r.IsRead = isRead != 0
		r.IsClaimed = isClaimed != 0
		matched = append(matched, r)
	}
	if err := rows.Err(); err != nil {
		_ = rows.Close()
		return 0, 0, 0, err
	}
	_ = rows.Close()

	if len(matched) == 0 {
		return 0, 0, curCredits2, nil
	}

	totalCost := len(matched) * costPerMsg
	if curCredits2 < totalCost {
		return 0, totalCost, curCredits2, fmt.Errorf("%w: 需要 %d 切糕，当前仅余 %d 切糕", ErrInsufficientQiegao, totalCost, curCredits2)
	}

	nextCredits2 := curCredits2 - totalCost
	if totalCost > 0 {
		if _, err := tx.ExecContext(ctx,
			`UPDATE users SET credits2 = ?, updated_at = CURRENT_TIMESTAMP WHERE id = ?`,
			nextCredits2, userID,
		); err != nil {
			return 0, 0, 0, err
		}
		if _, err := tx.ExecContext(ctx,
			`INSERT INTO user_reward_logs (user_id, kind, delta_credits, delta_credits2, title_id, ach_id, ach_stage, note)
			 VALUES (?, 'mail_recover', 0, ?, 0, 0, 0, ?)`,
			userID, -totalCost, fmt.Sprintf("回收站恢复 %d 封站内信消耗 %d 切糕", len(matched), totalCost),
		); err != nil {
			return 0, 0, 0, err
		}
	}

	for _, r := range matched {
		isRead, isClaimed := 0, 0
		if r.IsRead {
			isRead = 1
		}
		if r.IsClaimed {
			isClaimed = 1
		}
		if _, err := tx.ExecContext(ctx,
			`INSERT INTO messages (sender_uid, sender_name, receiver_id, title, content, enclosure, is_read, is_claimed, created_at)
			 VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?)`,
			r.SenderUID, r.SenderName, r.ReceiverID, r.Title, r.Content, r.Enclosure, isRead, isClaimed, r.CreatedAt,
		); err != nil {
			return 0, 0, 0, err
		}
	}

	if _, err := tx.ExecContext(ctx,
		fmt.Sprintf(`DELETE FROM del_messages WHERE receiver_id = ? AND id IN (%s)`, ph),
		args...,
	); err != nil {
		return 0, 0, 0, err
	}

	if err := tx.Commit(); err != nil {
		return 0, 0, 0, err
	}
	return len(matched), totalCost, nextCredits2, nil
}
