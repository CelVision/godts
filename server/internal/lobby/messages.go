package lobby

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"strconv"
	"strings"
	"unicode/utf8"

	"dts2d/internal/config"
	"dts2d/internal/protocol"
	"dts2d/internal/store"
)

const MessageRecoverCostQiegao = 100

type MessageEnclosure struct {
	Credits  int   `json:"credits,omitempty"`
	Qiegao   int   `json:"qiegao,omitempty"`
	TitleIDs []int `json:"titleIds,omitempty"`
}

func (e MessageEnclosure) IsEmpty() bool {
	return e.Credits <= 0 && e.Qiegao <= 0 && len(e.TitleIDs) == 0
}

type MessageEnclosureTitleView struct {
	ID       int    `json:"id"`
	Name     string `json:"name"`
	CSSClass string `json:"cssClass,omitempty"`
}

type MessageEnclosureView struct {
	HasEnclosure bool                        `json:"hasEnclosure"`
	Credits      int                         `json:"credits,omitempty"`
	Qiegao       int                         `json:"qiegao,omitempty"`
	Titles       []MessageEnclosureTitleView `json:"titles,omitempty"`
}

type MailMessageView struct {
	store.MessageRecord
	EnclosureData MessageEnclosureView `json:"enclosureData"`
}

// ParseMessageEnclosure decodes either JSON MessageEnclosure or legacy PHPDTS tokens (`getqiegao_N;gettitle_ID;`).
func ParseMessageEnclosure(raw string) MessageEnclosure {
	s := strings.TrimSpace(raw)
	if s == "" {
		return MessageEnclosure{}
	}
	var out MessageEnclosure
	if strings.HasPrefix(s, "{") {
		_ = json.Unmarshal([]byte(s), &out)
		return out
	}
	for _, part := range strings.Split(s, ";") {
		p := strings.TrimSpace(part)
		switch {
		case strings.HasPrefix(p, "getqiegao_"):
			if n, err := strconv.Atoi(strings.TrimPrefix(p, "getqiegao_")); err == nil && n > 0 {
				out.Qiegao += n
			}
		case strings.HasPrefix(p, "getcredits_"):
			if n, err := strconv.Atoi(strings.TrimPrefix(p, "getcredits_")); err == nil && n > 0 {
				out.Credits += n
			}
		case strings.HasPrefix(p, "gettitle_"):
			if tid, err := strconv.Atoi(strings.TrimPrefix(p, "gettitle_")); err == nil && tid > 0 {
				out.TitleIDs = append(out.TitleIDs, tid)
			}
		}
	}
	return out
}

func buildEnclosureView(raw string, gd *config.GameData) MessageEnclosureView {
	enc := ParseMessageEnclosure(raw)
	if enc.IsEmpty() {
		return MessageEnclosureView{HasEnclosure: false}
	}
	view := MessageEnclosureView{
		HasEnclosure: true,
		Credits:      enc.Credits,
		Qiegao:       enc.Qiegao,
	}
	if len(enc.TitleIDs) > 0 {
		view.Titles = make([]MessageEnclosureTitleView, 0, len(enc.TitleIDs))
		for _, tid := range enc.TitleIDs {
			name := fmt.Sprintf("头衔 #%d", tid)
			css := ""
			if gd != nil && gd.TitlesByID != nil {
				if ts := gd.TitlesByID[tid]; ts != nil {
					name = ts.Name
					css = ts.CSSClass
				}
			}
			view.Titles = append(view.Titles, MessageEnclosureTitleView{
				ID:       tid,
				Name:     name,
				CSSClass: css,
			})
		}
	}
	return view
}

// SendSystemMessage creates an inbox message from the system with optional rewards attachment.
func (s *Server) SendSystemMessage(ctx context.Context, receiverID int64, title, content string, enc *MessageEnclosure) (*store.MessageRecord, error) {
	if s == nil || s.Store == nil {
		return nil, errors.New("store unavailable")
	}
	rawEnc := ""
	if enc != nil && !enc.IsEmpty() {
		b, err := json.Marshal(enc)
		if err != nil {
			return nil, err
		}
		rawEnc = string(b)
	}
	return s.Store.CreateMessage(ctx, store.MessageRecord{
		SenderUID:  0,
		SenderName: "系统",
		ReceiverID: receiverID,
		Title:      title,
		Content:    content,
		Enclosure:  rawEnc,
	})
}

func (s *Server) handleMessagesList(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		writeError(w, http.StatusMethodNotAllowed, "method not allowed")
		return
	}
	if s.Auth == nil || s.Store == nil {
		writeError(w, http.StatusServiceUnavailable, "auth unavailable")
		return
	}
	user, err := s.Auth.ExtractUser(r)
	if err != nil {
		writeError(w, http.StatusUnauthorized, "请先登录账号")
		return
	}

	q := r.URL.Query()
	box := strings.ToLower(strings.TrimSpace(q.Get("box")))
	if box != "trash" {
		box = "inbox"
	}
	limit := 50
	if rawLim := strings.TrimSpace(q.Get("limit")); rawLim != "" {
		if n, err := strconv.Atoi(rawLim); err == nil && n > 0 {
			if n > 100 {
				n = 100
			}
			limit = n
		}
	}
	offset := 0
	if rawOff := strings.TrimSpace(q.Get("offset")); rawOff != "" {
		if n, err := strconv.Atoi(rawOff); err == nil && n >= 0 {
			offset = n
		}
	}

	recs, total, err := s.Store.ListMessages(r.Context(), user.ID, box, limit, offset)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "读取站内信失败")
		return
	}
	unread, err := s.Store.CountUnreadMessages(r.Context(), user.ID)
	if err != nil {
		unread = 0
	}

	gd := s.currentGameData()
	items := make([]MailMessageView, 0, len(recs))
	for _, rec := range recs {
		items = append(items, MailMessageView{
			MessageRecord: rec,
			EnclosureData: buildEnclosureView(rec.Enclosure, gd),
		})
	}

	writeJSON(w, http.StatusOK, protocol.MessagesListResponse[MailMessageView]{
		Box:               box,
		Total:             total,
		UnreadCount:       unread,
		RecoverCostQiegao: MessageRecoverCostQiegao,
		Items:             items,
	})
}

func (s *Server) handleMessagesUnreadCount(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		writeError(w, http.StatusMethodNotAllowed, "method not allowed")
		return
	}
	if s.Auth == nil || s.Store == nil {
		writeError(w, http.StatusServiceUnavailable, "auth unavailable")
		return
	}
	user, err := s.Auth.ExtractUser(r)
	if err != nil {
		writeError(w, http.StatusUnauthorized, "未登录或令牌已失效")
		return
	}
	unread, err := s.Store.CountUnreadMessages(r.Context(), user.ID)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "查询未读信件失败")
		return
	}
	writeJSON(w, http.StatusOK, protocol.UnreadCountResponse{UnreadCount: unread})
}

type messageSendRequest struct {
	ToUsername   string            `json:"toUsername"`
	Title        string            `json:"title"`
	Content      string            `json:"content"`
	AsSystem     bool              `json:"asSystem"`
	BroadcastAll bool              `json:"broadcastAll"`
	Enclosure    *MessageEnclosure `json:"enclosure"`
}

func (s *Server) handleMessagesSend(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeError(w, http.StatusMethodNotAllowed, "method not allowed")
		return
	}
	if s.Auth == nil || s.Store == nil {
		writeError(w, http.StatusServiceUnavailable, "auth unavailable")
		return
	}
	user, err := s.Auth.ExtractUser(r)
	if err != nil {
		writeError(w, http.StatusUnauthorized, "请先登录账号")
		return
	}
	if s.Security != nil {
		if ok, retryAfter := s.Security.AllowMailSend(user.ID, s.clientIP(r)); !ok {
			writeTooManyRequests(w, retryAfter, "发送站内信过于频繁，请稍后再试")
			return
		}
	}
	var req messageSendRequest
	if !decodeJSONBody(w, r, &req) {
		return
	}
	s.sendMessageFromActor(w, r, user, req, false)
}

func (s *Server) handleAdminMessagesSend(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeError(w, http.StatusMethodNotAllowed, "method not allowed")
		return
	}
	admin, ok := s.requireAdmin(w, r)
	if !ok {
		return
	}
	var req messageSendRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "请求格式错误")
		return
	}
	s.sendMessageFromActor(w, r, admin, req, true)
}

func (s *Server) sendMessageFromActor(w http.ResponseWriter, r *http.Request, user *store.User, req messageSendRequest, allowAdminOptions bool) {
	title := strings.TrimSpace(req.Title)
	if title == "" || utf8.RuneCountInString(title) > 80 {
		writeError(w, http.StatusBadRequest, "标题长度需在 1~80 字之间")
		return
	}
	content := strings.TrimSpace(req.Content)
	if utf8.RuneCountInString(content) > 2000 {
		writeError(w, http.StatusBadRequest, "正文长度不能超过 2000 字")
		return
	}

	hasAttachment := req.Enclosure != nil && !req.Enclosure.IsEmpty()
	if !allowAdminOptions {
		if req.AsSystem || req.BroadcastAll || hasAttachment {
			writeError(w, http.StatusForbidden, "仅管理员后台可发送系统邮件、全服群发或附带奖励附件")
			return
		}
	}

	var rawEnc string
	if hasAttachment {
		gd := s.currentGameData()
		if req.Enclosure.Credits < 0 || req.Enclosure.Qiegao < 0 {
			writeError(w, http.StatusBadRequest, "附件奖励数值不能为负数")
			return
		}
		for _, tid := range req.Enclosure.TitleIDs {
			if tid <= 0 || gd == nil || gd.TitlesByID == nil || gd.TitlesByID[tid] == nil {
				writeError(w, http.StatusBadRequest, fmt.Sprintf("未知头衔 ID: %d", tid))
				return
			}
		}
		b, err := json.Marshal(req.Enclosure)
		if err != nil {
			writeError(w, http.StatusBadRequest, "附件序列化失败")
			return
		}
		rawEnc = string(b)
	}

	senderUID := user.ID
	senderName := user.DisplayName
	if senderName == "" {
		senderName = user.Username
	}
	if allowAdminOptions && req.AsSystem {
		senderUID = 0
		senderName = "系统"
	}

	if allowAdminOptions && req.BroadcastAll {
		users, err := s.Store.ListUsers(r.Context())
		if err != nil {
			writeError(w, http.StatusInternalServerError, "读取收件人列表失败")
			return
		}
		sentCount := 0
		for _, target := range users {
			if _, err := s.Store.CreateMessage(r.Context(), store.MessageRecord{
				SenderUID:  senderUID,
				SenderName: senderName,
				ReceiverID: target.ID,
				Title:      title,
				Content:    content,
				Enclosure:  rawEnc,
			}); err == nil {
				sentCount++
			}
		}
		s.recordAdminAudit(r, user, "mail.broadcast", "all", struct {
			Title     string `json:"title"`
			SentCount int    `json:"sentCount"`
		}{Title: title, SentCount: sentCount}, "ok")
		writeJSON(w, http.StatusCreated, protocol.MessagesSendBroadcastResponse{
			SentCount:    sentCount,
			BroadcastAll: true,
		})
		return
	}

	toUsername := strings.TrimSpace(req.ToUsername)
	if toUsername == "" {
		writeError(w, http.StatusBadRequest, "请填写收件人用户名")
		return
	}
	target, err := s.Store.GetUserByUsername(r.Context(), toUsername)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			writeError(w, http.StatusNotFound, "找不到该收件人账号")
			return
		}
		writeError(w, http.StatusInternalServerError, "查询收件人失败")
		return
	}

	created, err := s.Store.CreateMessage(r.Context(), store.MessageRecord{
		SenderUID:  senderUID,
		SenderName: senderName,
		ReceiverID: target.ID,
		Title:      title,
		Content:    content,
		Enclosure:  rawEnc,
	})
	if err != nil {
		writeError(w, http.StatusInternalServerError, "发送站内信失败")
		return
	}

	if allowAdminOptions {
		s.recordAdminAudit(r, user, "mail.send", target.Username, struct {
			Title    string `json:"title"`
			AsSystem bool   `json:"asSystem"`
		}{Title: title, AsSystem: req.AsSystem}, "ok")
	}
	writeJSON(w, http.StatusCreated, protocol.MessagesSendSingleResponse[MailMessageView]{
		SentCount: 1,
		Message: MailMessageView{
			MessageRecord: *created,
			EnclosureData: buildEnclosureView(created.Enclosure, s.currentGameData()),
		},
	})
}

func (s *Server) handleMessagesRead(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeError(w, http.StatusMethodNotAllowed, "method not allowed")
		return
	}
	if s.Auth == nil || s.Store == nil {
		writeError(w, http.StatusServiceUnavailable, "auth unavailable")
		return
	}
	user, err := s.Auth.ExtractUser(r)
	if err != nil {
		writeError(w, http.StatusUnauthorized, "请先登录账号")
		return
	}
	var req struct {
		IDs []int64 `json:"ids"`
		All bool    `json:"all"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "请求格式错误")
		return
	}
	updated, err := s.Store.MarkMessagesRead(r.Context(), user.ID, req.IDs, req.All)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "更新已读状态失败")
		return
	}
	unread, _ := s.Store.CountUnreadMessages(r.Context(), user.ID)
	writeJSON(w, http.StatusOK, protocol.MessagesReadResponse{
		UpdatedCount: updated,
		UnreadCount:  unread,
	})
}

func (s *Server) handleMessagesClaim(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeError(w, http.StatusMethodNotAllowed, "method not allowed")
		return
	}
	if s.Auth == nil || s.Store == nil {
		writeError(w, http.StatusServiceUnavailable, "auth unavailable")
		return
	}
	user, err := s.Auth.ExtractUser(r)
	if err != nil {
		writeError(w, http.StatusUnauthorized, "请先登录账号")
		return
	}

	var req struct {
		IDs []int64 `json:"ids"`
		All bool    `json:"all"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "请求格式错误")
		return
	}

	targetIDs := req.IDs
	if req.All || len(targetIDs) == 0 {
		list, err := s.Store.ListUnclaimedInboxMessageIDs(r.Context(), user.ID)
		if err != nil {
			writeError(w, http.StatusInternalServerError, "检索待领附件信件失败")
			return
		}
		targetIDs = list
	}

	claimedCount := 0
	totalCredits := 0
	totalQiegao := 0
	grantedTitles := make([]TitleGrantResult, 0)

	for _, id := range targetIDs {
		rec, ok, err := s.Store.ClaimInboxMessageAtomic(r.Context(), user.ID, id)
		if err != nil {
			writeError(w, http.StatusInternalServerError, "核销信件附件失败")
			return
		}
		if !ok || rec == nil {
			continue
		}
		claimedCount++
		enc := ParseMessageEnclosure(rec.Enclosure)
		if enc.Credits > 0 || enc.Qiegao > 0 {
			if _, _, err := s.Store.AddUserCredits(r.Context(), user.ID, enc.Credits, enc.Qiegao); err != nil {
				writeError(w, http.StatusInternalServerError, "发放邮件货币附件失败")
				return
			}
			_ = s.Store.AddUserRewardLog(r.Context(), store.UserRewardLog{
				UserID:        user.ID,
				Kind:          "mail_claim",
				DeltaCredits:  enc.Credits,
				DeltaCredits2: enc.Qiegao,
				Note:          fmt.Sprintf("查收站内信《%s》附件", rec.Title),
			})
			totalCredits += enc.Credits
			totalQiegao += enc.Qiegao
		}
		for _, tid := range enc.TitleIDs {
			res, err := s.GrantTitleWithLegacyFallback(r.Context(), user.ID, tid, "mail")
			if err != nil {
				continue
			}
			grantedTitles = append(grantedTitles, *res)
			if res.DuplicateConverted {
				totalQiegao += res.ConvertedQiegao
			}
		}
	}

	freshUser, _ := s.Store.GetUserByID(r.Context(), user.ID)
	curCredits, curCredits2 := user.Credits, user.Credits2
	if freshUser != nil {
		curCredits = freshUser.Credits
		curCredits2 = freshUser.Credits2
	}
	unread, _ := s.Store.CountUnreadMessages(r.Context(), user.ID)

	writeJSON(w, http.StatusOK, protocol.MessagesClaimResponse[TitleGrantResult]{
		ClaimedCount:  claimedCount,
		TotalCredits:  totalCredits,
		TotalQiegao:   totalQiegao,
		GrantedTitles: grantedTitles,
		UserCredits:   curCredits,
		UserCredits2:  curCredits2,
		UnreadCount:   unread,
	})
}

func (s *Server) handleMessagesDelete(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeError(w, http.StatusMethodNotAllowed, "method not allowed")
		return
	}
	if s.Auth == nil || s.Store == nil {
		writeError(w, http.StatusServiceUnavailable, "auth unavailable")
		return
	}
	user, err := s.Auth.ExtractUser(r)
	if err != nil {
		writeError(w, http.StatusUnauthorized, "请先登录账号")
		return
	}
	var req struct {
		Box      string  `json:"box"`
		IDs      []int64 `json:"ids"`
		ClearAll bool    `json:"clearAll"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "请求格式错误")
		return
	}

	var affected int64
	if strings.ToLower(strings.TrimSpace(req.Box)) == "trash" {
		affected, err = s.Store.HardDeleteMessages(r.Context(), user.ID, req.IDs, req.ClearAll)
	} else {
		affected, err = s.Store.SoftDeleteMessages(r.Context(), user.ID, req.IDs)
	}
	if err != nil {
		writeError(w, http.StatusInternalServerError, "删除站内信失败")
		return
	}
	unread, _ := s.Store.CountUnreadMessages(r.Context(), user.ID)
	writeJSON(w, http.StatusOK, protocol.MessagesDeleteResponse{
		DeletedCount: affected,
		UnreadCount:  unread,
	})
}

func (s *Server) handleMessagesRecover(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeError(w, http.StatusMethodNotAllowed, "method not allowed")
		return
	}
	if s.Auth == nil || s.Store == nil {
		writeError(w, http.StatusServiceUnavailable, "auth unavailable")
		return
	}
	user, err := s.Auth.ExtractUser(r)
	if err != nil {
		writeError(w, http.StatusUnauthorized, "请先登录账号")
		return
	}
	var req struct {
		IDs []int64 `json:"ids"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "请求格式错误")
		return
	}

	recCnt, totalCost, nextCredits2, err := s.Store.RecoverDeletedMessages(r.Context(), user.ID, req.IDs, MessageRecoverCostQiegao)
	if err != nil {
		if errors.Is(err, store.ErrInsufficientQiegao) {
			writeError(w, http.StatusBadRequest, fmt.Sprintf("切糕不足，恢复每封信件需消耗 %d 切糕", MessageRecoverCostQiegao))
			return
		}
		writeError(w, http.StatusInternalServerError, "恢复站内信失败")
		return
	}
	unread, _ := s.Store.CountUnreadMessages(r.Context(), user.ID)
	writeJSON(w, http.StatusOK, protocol.MessagesRecoverResponse{
		RecoveredCount: recCnt,
		CostQiegao:     totalCost,
		UserCredits2:   nextCredits2,
		UnreadCount:    unread,
	})
}
