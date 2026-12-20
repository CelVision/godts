package store

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"strings"
)

// SpendUserQiegao atomically deducts qiegao (credits2) from a user and records a user_reward_logs entry.
func (s *SQLiteStore) SpendUserQiegao(ctx context.Context, userID int64, amount int, kind, note string) (int, error) {
	if userID <= 0 || amount <= 0 {
		return 0, fmt.Errorf("%w: 扣除切糕参数无效", ErrExchangeValidation)
	}
	kind = strings.TrimSpace(kind)
	if kind == "" {
		kind = "qiegao_spend"
	}

	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return 0, err
	}
	defer func() { _ = tx.Rollback() }()

	var curCredits2 int
	err = tx.QueryRowContext(ctx, `SELECT credits2 FROM users WHERE id = ?`, userID).Scan(&curCredits2)
	if errors.Is(err, sql.ErrNoRows) {
		return 0, fmt.Errorf("用户不存在")
	}
	if err != nil {
		return 0, err
	}
	if curCredits2 < amount {
		return curCredits2, fmt.Errorf("%w: 需要 %d 切糕，当前仅余 %d 切糕", ErrInsufficientQiegao, amount, curCredits2)
	}

	nextCredits2 := curCredits2 - amount
	if _, err := tx.ExecContext(ctx,
		`UPDATE users SET credits2 = ?, updated_at = CURRENT_TIMESTAMP WHERE id = ?`,
		nextCredits2, userID,
	); err != nil {
		return 0, err
	}
	if _, err := tx.ExecContext(ctx,
		`INSERT INTO user_reward_logs (user_id, kind, delta_credits, delta_credits2, title_id, ach_id, ach_stage, note)
		 VALUES (?, ?, 0, ?, 0, 0, 0, ?)`,
		userID, kind, -amount, note,
	); err != nil {
		return 0, err
	}
	if err := tx.Commit(); err != nil {
		return 0, err
	}
	return nextCredits2, nil
}

// GrantUserQiegao atomically adds qiegao (credits2) to a user and records a user_reward_logs entry.
func (s *SQLiteStore) GrantUserQiegao(ctx context.Context, userID int64, amount int, kind, note string) (int, error) {
	if userID <= 0 || amount <= 0 {
		return 0, fmt.Errorf("%w: 发放切糕参数无效", ErrExchangeValidation)
	}
	kind = strings.TrimSpace(kind)
	if kind == "" {
		kind = "qiegao_grant"
	}

	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return 0, err
	}
	defer func() { _ = tx.Rollback() }()

	var curCredits2 int
	err = tx.QueryRowContext(ctx, `SELECT credits2 FROM users WHERE id = ?`, userID).Scan(&curCredits2)
	if errors.Is(err, sql.ErrNoRows) {
		return 0, fmt.Errorf("用户不存在")
	}
	if err != nil {
		return 0, err
	}

	nextCredits2 := curCredits2 + amount
	if _, err := tx.ExecContext(ctx,
		`UPDATE users SET credits2 = ?, updated_at = CURRENT_TIMESTAMP WHERE id = ?`,
		nextCredits2, userID,
	); err != nil {
		return 0, err
	}
	if _, err := tx.ExecContext(ctx,
		`INSERT INTO user_reward_logs (user_id, kind, delta_credits, delta_credits2, title_id, ach_id, ach_stage, note)
		 VALUES (?, ?, 0, ?, 0, 0, 0, ?)`,
		userID, kind, amount, note,
	); err != nil {
		return 0, err
	}
	if err := tx.Commit(); err != nil {
		return 0, err
	}
	return nextCredits2, nil
}
