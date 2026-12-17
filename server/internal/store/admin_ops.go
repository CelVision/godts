package store

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"os"
	"regexp"
	"strings"
	"time"
)

var (
	// ErrDisallowedAdminTable marks DB inspection requests for non-whitelisted tables.
	ErrDisallowedAdminTable = errors.New("disallowed admin table")
	// ErrInvalidReadOnlySQL marks SQL queries rejected by the read-only admin guardrail.
	ErrInvalidReadOnlySQL = errors.New("invalid read-only sql")
)

var adminTableWhitelist = []string{
	"users",
	"matches",
	"match_participants",
	"messages",
	"del_messages",
	"user_achievements",
	"user_titles",
	"user_reward_logs",
	"admin_audit_logs",
}

var adminTableSearchCols = map[string][]string{
	"users":              {"CAST(id AS TEXT)", "username", "display_name", "role"},
	"matches":            {"CAST(id AS TEXT)", "room_id", "mode", "ending_type"},
	"match_participants": {"CAST(match_id AS TEXT)", "CAST(user_id AS TEXT)"},
	"messages":           {"CAST(id AS TEXT)", "sender_name", "title", "CAST(receiver_id AS TEXT)"},
	"del_messages":       {"CAST(id AS TEXT)", "sender_name", "title", "CAST(receiver_id AS TEXT)"},
	"user_achievements":  {"CAST(user_id AS TEXT)", "CAST(ach_id AS TEXT)"},
	"user_titles":        {"CAST(user_id AS TEXT)", "CAST(title_id AS TEXT)", "source"},
	"user_reward_logs":   {"CAST(id AS TEXT)", "CAST(user_id AS TEXT)", "kind", "note"},
	"admin_audit_logs":   {"CAST(id AS TEXT)", "admin_name", "action", "target", "status"},
}

var adminTableOrderBy = map[string]string{
	"users":              "id DESC",
	"matches":            "id DESC",
	"match_participants": "match_id DESC, user_id ASC",
	"messages":           "id DESC",
	"del_messages":       "id DESC",
	"user_achievements":  "updated_at DESC, user_id DESC",
	"user_titles":        "unlocked_at DESC, user_id DESC",
	"user_reward_logs":   "id DESC",
	"admin_audit_logs":   "id DESC",
}

var sqlForbiddenKeywordRe = regexp.MustCompile(`(?i)\b(attach|detach|pragma|vacuum|reindex|load_extension|insert|update|delete|replace|create|drop|alter)\b`)

func isAllowedAdminTable(name string) bool {
	for _, t := range adminTableWhitelist {
		if t == name {
			return true
		}
	}
	return false
}

func isRedactedColumnName(col string) bool {
	return strings.EqualFold(strings.TrimSpace(col), "password_hash")
}

func normalizeSQLCellValue(col string, raw any) any {
	if isRedactedColumnName(col) {
		return "[REDACTED]"
	}
	switch v := raw.(type) {
	case nil:
		return nil
	case []byte:
		return string(v)
	case time.Time:
		return v.UTC().Format(time.RFC3339)
	default:
		return v
	}
}

func (s *SQLiteStore) AddAdminAuditLog(ctx context.Context, entry AdminAuditLog) error {
	if s == nil || s.db == nil {
		return nil
	}
	status := strings.TrimSpace(entry.Status)
	if status == "" {
		status = "ok"
	}
	detail := strings.TrimSpace(entry.DetailJSON)
	if detail == "" {
		detail = "{}"
	}
	_, err := s.db.ExecContext(ctx, `
		INSERT INTO admin_audit_logs (admin_user_id, admin_name, action, target, detail_json, remote_addr, status)
		VALUES (?, ?, ?, ?, ?, ?, ?)`,
		entry.AdminUserID, entry.AdminName, entry.Action, entry.Target, detail, entry.RemoteAddr, status,
	)
	return err
}

func (s *SQLiteStore) ListAdminAuditLogs(ctx context.Context, actionFilter string, limit, offset int) ([]AdminAuditLog, int, error) {
	if limit <= 0 || limit > 200 {
		limit = 50
	}
	if offset < 0 {
		offset = 0
	}
	actionFilter = strings.TrimSpace(actionFilter)

	whereSQL := ""
	var args []any
	if actionFilter != "" {
		whereSQL = " WHERE action LIKE ?"
		args = append(args, "%"+actionFilter+"%")
	}

	var total int
	if err := s.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM admin_audit_logs`+whereSQL, args...).Scan(&total); err != nil {
		return nil, 0, err
	}

	queryArgs := append([]any(nil), args...)
	queryArgs = append(queryArgs, limit, offset)
	rows, err := s.db.QueryContext(ctx, `
		SELECT id, admin_user_id, admin_name, action, target, detail_json, remote_addr, status, created_at
		FROM admin_audit_logs`+whereSQL+`
		ORDER BY id DESC
		LIMIT ? OFFSET ?`, queryArgs...)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	out := make([]AdminAuditLog, 0)
	for rows.Next() {
		var rec AdminAuditLog
		if err := rows.Scan(
			&rec.ID, &rec.AdminUserID, &rec.AdminName, &rec.Action,
			&rec.Target, &rec.DetailJSON, &rec.RemoteAddr, &rec.Status, &rec.CreatedAt,
		); err != nil {
			return nil, 0, err
		}
		out = append(out, rec)
	}
	return out, total, rows.Err()
}

func (s *SQLiteStore) ListAdminTables(ctx context.Context) ([]AdminTableMeta, error) {
	out := make([]AdminTableMeta, 0, len(adminTableWhitelist))
	for _, table := range adminTableWhitelist {
		var count int64
		if err := s.db.QueryRowContext(ctx, fmt.Sprintf(`SELECT COUNT(*) FROM %s`, table)).Scan(&count); err != nil {
			return nil, err
		}
		rows, err := s.db.QueryContext(ctx, fmt.Sprintf(`PRAGMA table_info(%s)`, table))
		if err != nil {
			return nil, err
		}
		var cols []AdminTableColumn
		for rows.Next() {
			var cid, notNull, pk int
			var name, colType string
			var dflt sql.NullString
			if err := rows.Scan(&cid, &name, &colType, &notNull, &dflt, &pk); err != nil {
				_ = rows.Close()
				return nil, err
			}
			cols = append(cols, AdminTableColumn{
				Name:       name,
				Type:       colType,
				NotNull:    notNull != 0,
				PrimaryKey: pk != 0,
				Redacted:   isRedactedColumnName(name),
			})
		}
		if err := rows.Err(); err != nil {
			_ = rows.Close()
			return nil, err
		}
		_ = rows.Close()
		out = append(out, AdminTableMeta{
			Name:     table,
			RowCount: count,
			Columns:  cols,
		})
	}
	return out, nil
}

func (s *SQLiteStore) QueryAdminTableRows(ctx context.Context, table, search string, limit, offset int) (*AdminTableRowsResult, error) {
	table = strings.TrimSpace(table)
	if !isAllowedAdminTable(table) {
		return nil, fmt.Errorf("%w: %s", ErrDisallowedAdminTable, table)
	}
	if limit <= 0 || limit > 200 {
		limit = 50
	}
	if offset < 0 {
		offset = 0
	}

	search = strings.TrimSpace(search)
	whereSQL := ""
	var args []any
	if search != "" {
		cols := adminTableSearchCols[table]
		parts := make([]string, 0, len(cols))
		likePat := "%" + search + "%"
		for _, expr := range cols {
			parts = append(parts, fmt.Sprintf("(%s LIKE ?)", expr))
			args = append(args, likePat)
		}
		if len(parts) > 0 {
			whereSQL = " WHERE " + strings.Join(parts, " OR ")
		}
	}

	var total int
	if err := s.db.QueryRowContext(ctx, fmt.Sprintf(`SELECT COUNT(*) FROM %s%s`, table, whereSQL), args...).Scan(&total); err != nil {
		return nil, err
	}

	orderBy := adminTableOrderBy[table]
	if orderBy == "" {
		orderBy = "rowid DESC"
	}
	queryArgs := append([]any(nil), args...)
	queryArgs = append(queryArgs, limit, offset)
	rows, err := s.db.QueryContext(ctx, fmt.Sprintf(`SELECT * FROM %s%s ORDER BY %s LIMIT ? OFFSET ?`, table, whereSQL, orderBy), queryArgs...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	colNames, dataRows, _, err := scanDynamicRows(rows, limit)
	if err != nil {
		return nil, err
	}

	return &AdminTableRowsResult{
		Table:   table,
		Total:   total,
		Limit:   limit,
		Offset:  offset,
		Columns: colNames,
		Rows:    dataRows,
	}, nil
}

func (s *SQLiteStore) RunAdminReadOnlySQL(ctx context.Context, query string, maxRows int) (*AdminSQLQueryResult, error) {
	if maxRows <= 0 || maxRows > 200 {
		maxRows = 200
	}
	trimmed := strings.TrimSpace(query)
	trimmed = strings.TrimRight(trimmed, " \t\r\n;")
	if trimmed == "" {
		return nil, fmt.Errorf("%w: empty query", ErrInvalidReadOnlySQL)
	}
	if strings.Contains(trimmed, ";") {
		return nil, fmt.Errorf("%w: multiple SQL statements are not allowed", ErrInvalidReadOnlySQL)
	}
	if strings.Contains(trimmed, "--") || strings.Contains(trimmed, "/*") {
		return nil, fmt.Errorf("%w: SQL comments are not allowed in diagnostic console", ErrInvalidReadOnlySQL)
	}
	upper := strings.ToUpper(trimmed)
	if !strings.HasPrefix(upper, "SELECT ") &&
		!strings.HasPrefix(upper, "WITH ") &&
		!strings.HasPrefix(upper, "EXPLAIN ") {
		return nil, fmt.Errorf("%w: only SELECT / WITH / EXPLAIN queries are permitted", ErrInvalidReadOnlySQL)
	}
	if sqlForbiddenKeywordRe.MatchString(trimmed) {
		return nil, fmt.Errorf("%w: query contains forbidden keyword", ErrInvalidReadOnlySQL)
	}

	targetDB := s.roDB
	if targetDB == nil {
		targetDB = s.db
	}
	qCtx, cancel := context.WithTimeout(ctx, 2*time.Second)
	defer cancel()

	start := time.Now()
	rows, err := targetDB.QueryContext(qCtx, trimmed)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	cols, dataRows, truncated, err := scanDynamicRows(rows, maxRows)
	if err != nil {
		return nil, err
	}
	return &AdminSQLQueryResult{
		Columns:    cols,
		Rows:       dataRows,
		RowCount:   len(dataRows),
		Truncated:  truncated,
		DurationMs: time.Since(start).Milliseconds(),
	}, nil
}

func scanDynamicRows(rows *sql.Rows, maxRows int) ([]string, [][]any, bool, error) {
	cols, err := rows.Columns()
	if err != nil {
		return nil, nil, false, err
	}
	out := make([][]any, 0)
	truncated := false
	for rows.Next() {
		if len(out) >= maxRows {
			truncated = true
			break
		}
		rawVals := make([]any, len(cols))
		ptrs := make([]any, len(cols))
		for i := range rawVals {
			ptrs[i] = &rawVals[i]
		}
		if err := rows.Scan(ptrs...); err != nil {
			return nil, nil, false, err
		}
		row := make([]any, len(cols))
		for i, colName := range cols {
			row[i] = normalizeSQLCellValue(colName, rawVals[i])
		}
		out = append(out, row)
	}
	if err := rows.Err(); err != nil {
		return nil, nil, false, err
	}
	return cols, out, truncated, nil
}

func (s *SQLiteStore) AdminResetUserPassword(ctx context.Context, userID int64, passwordHash string) error {
	res, err := s.db.ExecContext(ctx, `UPDATE users SET password_hash = ?, updated_at = CURRENT_TIMESTAMP WHERE id = ?`, passwordHash, userID)
	if err != nil {
		return err
	}
	affected, _ := res.RowsAffected()
	if affected == 0 {
		return sql.ErrNoRows
	}
	return nil
}

func (s *SQLiteStore) BackupSQLiteSnapshot(ctx context.Context, destPath string) error {
	if _, err := os.Stat(destPath); err == nil {
		_ = os.Remove(destPath)
	}
	_, err := s.db.ExecContext(ctx, `VACUUM INTO ?`, destPath)
	return err
}
