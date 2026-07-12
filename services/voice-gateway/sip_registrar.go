package main

import (
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"log/slog"
	"net"
	"net/http"
	"sync"
	"time"

	"github.com/emiago/sipgo"
	"github.com/emiago/sipgo/sip"
)

type SIPRegistrar struct {
	db      *sql.DB
	client  *sipgo.Client
	ua      *sipgo.UserAgent
	localIP string

	mu     sync.Mutex
	active map[string]context.CancelFunc // trunk ID → cancel
}

func NewSIPRegistrar(db *sql.DB, client *sipgo.Client, ua *sipgo.UserAgent) *SIPRegistrar {
	return &SIPRegistrar{
		db:      db,
		client:  client,
		ua:      ua,
		localIP: detectLocalIP(),
		active:  make(map[string]context.CancelFunc),
	}
}

func detectLocalIP() string {
	conn, err := net.Dial("udp", "8.8.8.8:80")
	if err != nil {
		return "0.0.0.0"
	}
	defer conn.Close()
	addr := conn.LocalAddr().(*net.UDPAddr)
	return addr.IP.String()
}

type registrationTarget struct {
	TrunkID  string
	Name     string
	Address  string
	Port     int
	Username string
	Password string
}

func (r *SIPRegistrar) Start(ctx context.Context) {
	go r.syncLoop(ctx)
}

func (r *SIPRegistrar) syncLoop(ctx context.Context) {
	r.refresh(ctx)

	ticker := time.NewTicker(30 * time.Second)
	defer ticker.Stop()

	for {
		select {
		case <-ctx.Done():
			r.stopAll()
			return
		case <-ticker.C:
			r.refresh(ctx)
		}
	}
}

func (r *SIPRegistrar) refresh(ctx context.Context) {
	if r.db == nil {
		return
	}

	rows, err := r.db.QueryContext(ctx,
		`SELECT id, name, address, port, username, COALESCE(password,'')
		 FROM sip_trunks WHERE register = true AND status = 'active'`)
	if err != nil {
		slog.Error("sip registrar: query trunks", "err", err)
		return
	}
	defer rows.Close()

	wanted := map[string]registrationTarget{}
	for rows.Next() {
		var t registrationTarget
		if err := rows.Scan(&t.TrunkID, &t.Name, &t.Address, &t.Port, &t.Username, &t.Password); err != nil {
			continue
		}
		if t.Port == 0 {
			t.Port = 5060
		}
		wanted[t.TrunkID] = t
	}

	r.mu.Lock()
	defer r.mu.Unlock()

	// Stop registrations for removed/disabled trunks
	for id, cancel := range r.active {
		if _, ok := wanted[id]; !ok {
			slog.Info("sip registrar: stopping registration", "trunk", id)
			cancel()
			delete(r.active, id)
		}
	}

	// Start registrations for new trunks
	for id, t := range wanted {
		if _, ok := r.active[id]; !ok {
			regCtx, cancel := context.WithCancel(context.Background())
			r.active[id] = cancel
			go r.registerLoop(regCtx, t)
		}
	}
}

func (r *SIPRegistrar) stopAll() {
	r.mu.Lock()
	defer r.mu.Unlock()
	for id, cancel := range r.active {
		cancel()
		delete(r.active, id)
	}
}

func (r *SIPRegistrar) registerLoop(ctx context.Context, t registrationTarget) {
	slog.Info("sip registrar: starting", "trunk", t.Name, "addr", t.Address, "user", t.Username)

	for {
		err := r.sendRegister(ctx, t)
		if err != nil {
			slog.Error("sip registrar: REGISTER failed", "trunk", t.Name, "err", err)
		} else {
			slog.Info("sip registrar: registered", "trunk", t.Name, "user", t.Username)
		}

		select {
		case <-ctx.Done():
			r.sendUnregister(t)
			return
		case <-time.After(55 * time.Second):
		}
	}
}

func (r *SIPRegistrar) sendRegister(ctx context.Context, t registrationTarget) error {
	target := fmt.Sprintf("%s:%d", t.Address, t.Port)
	reqURI := sip.Uri{Host: t.Address, Port: t.Port, User: t.Username}

	req := sip.NewRequest(sip.REGISTER, reqURI)
	req.SetDestination(target)

	from := sip.FromHeader{Address: sip.Uri{User: t.Username, Host: t.Address}, Params: sip.NewParams()}
	from.Params.Add("tag", sip.GenerateTagN(16))
	req.AppendHeader(&from)

	to := sip.ToHeader{Address: sip.Uri{User: t.Username, Host: t.Address}}
	req.AppendHeader(&to)

	callID := sip.CallIDHeader(fmt.Sprintf("reg-%s-%d", t.TrunkID[:8], time.Now().UnixNano()))
	req.AppendHeader(&callID)

	cseq := sip.CSeqHeader{SeqNo: 1, MethodName: sip.REGISTER}
	req.AppendHeader(&cseq)

	contact := sip.ContactHeader{Address: sip.Uri{User: t.Username, Host: r.localIP, Port: 5060}}
	req.AppendHeader(&contact)

	expires := sip.ExpiresHeader(60)
	req.AppendHeader(&expires)

	tx, err := r.client.TransactionRequest(ctx, req)
	if err != nil {
		return fmt.Errorf("transaction: %w", err)
	}

	select {
	case <-ctx.Done():
		return ctx.Err()
	case res := <-tx.Responses():
		if res.StatusCode == 401 || res.StatusCode == 407 {
			return r.sendAuthRegister(ctx, t, res, req)
		}
		if res.StatusCode >= 200 && res.StatusCode < 300 {
			return nil
		}
		return fmt.Errorf("status %d %s", res.StatusCode, res.Reason)
	case <-time.After(5 * time.Second):
		return fmt.Errorf("timeout")
	}
}

func (r *SIPRegistrar) sendAuthRegister(ctx context.Context, t registrationTarget, challengeRes *sip.Response, origReq *sip.Request) error {
	wwwAuth := challengeRes.GetHeader("WWW-Authenticate")
	if wwwAuth == nil {
		wwwAuth = challengeRes.GetHeader("Proxy-Authenticate")
	}
	if wwwAuth == nil {
		return fmt.Errorf("no auth challenge header")
	}

	authHeader := buildDigestResponse(t.Username, t.Password, wwwAuth.Value(), "REGISTER",
		fmt.Sprintf("sip:%s", t.Address))

	target := fmt.Sprintf("%s:%d", t.Address, t.Port)
	reqURI := sip.Uri{Host: t.Address, Port: t.Port, User: t.Username}

	req := sip.NewRequest(sip.REGISTER, reqURI)
	req.SetDestination(target)

	from := sip.FromHeader{Address: sip.Uri{User: t.Username, Host: t.Address}, Params: sip.NewParams()}
	from.Params.Add("tag", sip.GenerateTagN(16))
	req.AppendHeader(&from)

	to := sip.ToHeader{Address: sip.Uri{User: t.Username, Host: t.Address}}
	req.AppendHeader(&to)

	callID := sip.CallIDHeader(fmt.Sprintf("reg-%s-%d", t.TrunkID[:8], time.Now().UnixNano()))
	req.AppendHeader(&callID)

	cseq := sip.CSeqHeader{SeqNo: 2, MethodName: sip.REGISTER}
	req.AppendHeader(&cseq)

	contact := sip.ContactHeader{Address: sip.Uri{User: t.Username, Host: r.localIP, Port: 5060}}
	req.AppendHeader(&contact)

	expires := sip.ExpiresHeader(60)
	req.AppendHeader(&expires)

	req.AppendHeader(sip.NewHeader("Authorization", authHeader))

	tx, err := r.client.TransactionRequest(ctx, req)
	if err != nil {
		return fmt.Errorf("auth transaction: %w", err)
	}

	select {
	case <-ctx.Done():
		return ctx.Err()
	case res := <-tx.Responses():
		if res.StatusCode >= 200 && res.StatusCode < 300 {
			return nil
		}
		return fmt.Errorf("auth failed: %d %s", res.StatusCode, res.Reason)
	case <-time.After(5 * time.Second):
		return fmt.Errorf("auth timeout")
	}
}

func (r *SIPRegistrar) sendUnregister(t registrationTarget) {
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()

	target := fmt.Sprintf("%s:%d", t.Address, t.Port)
	reqURI := sip.Uri{Host: t.Address, Port: t.Port, User: t.Username}

	req := sip.NewRequest(sip.REGISTER, reqURI)
	req.SetDestination(target)

	from := sip.FromHeader{Address: sip.Uri{User: t.Username, Host: t.Address}, Params: sip.NewParams()}
	from.Params.Add("tag", sip.GenerateTagN(16))
	req.AppendHeader(&from)

	to := sip.ToHeader{Address: sip.Uri{User: t.Username, Host: t.Address}}
	req.AppendHeader(&to)

	callID := sip.CallIDHeader(fmt.Sprintf("unreg-%s-%d", t.TrunkID[:8], time.Now().UnixNano()))
	req.AppendHeader(&callID)

	cseq := sip.CSeqHeader{SeqNo: 3, MethodName: sip.REGISTER}
	req.AppendHeader(&cseq)

	contact := sip.ContactHeader{Address: sip.Uri{User: t.Username, Host: "*"}}
	req.AppendHeader(&contact)

	expires := sip.ExpiresHeader(0)
	req.AppendHeader(&expires)

	tx, err := r.client.TransactionRequest(ctx, req)
	if err != nil {
		slog.Warn("sip registrar: unregister failed", "trunk", t.Name, "err", err)
		return
	}

	select {
	case res := <-tx.Responses():
		slog.Info("sip registrar: unregistered", "trunk", t.Name, "status", res.StatusCode)
	case <-ctx.Done():
	}
}

type RegistrationStatus struct {
	TrunkID  string `json:"trunk_id"`
	Name     string `json:"name"`
	Username string `json:"username"`
	Address  string `json:"address"`
	Port     int    `json:"port"`
	Status   string `json:"status"` // "registered" or "inactive"
}

func (r *SIPRegistrar) Status(tenantID string) []RegistrationStatus {
	r.mu.Lock()
	defer r.mu.Unlock()

	if r.db == nil {
		return nil
	}

	query := `SELECT id, name, address, port, username FROM sip_trunks WHERE register = true AND status = 'active'`
	var args []any
	if tenantID != "" {
		query += ` AND tenant_id = $1`
		args = append(args, tenantID)
	}

	rows, err := r.db.Query(query, args...)
	if err != nil {
		return nil
	}
	defer rows.Close()

	var result []RegistrationStatus
	for rows.Next() {
		var s RegistrationStatus
		if err := rows.Scan(&s.TrunkID, &s.Name, &s.Address, &s.Port, &s.Username); err != nil {
			continue
		}
		if _, ok := r.active[s.TrunkID]; ok {
			s.Status = "registered"
		} else {
			s.Status = "inactive"
		}
		result = append(result, s)
	}
	return result
}

func (r *SIPRegistrar) RegisterRoutes(mux *http.ServeMux) {
	mux.HandleFunc("/api/trunks/registrations", func(w http.ResponseWriter, req *http.Request) {
		if req.Method != "GET" {
			http.Error(w, `{"error":"method not allowed"}`, http.StatusMethodNotAllowed)
			return
		}
		tenantID := getTenantIDFromContext(req.Context())
		statuses := r.Status(tenantID)
		if statuses == nil {
			statuses = []RegistrationStatus{}
		}
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(statuses)
	})
}

func buildDigestResponse(username, password, wwwAuth, method, uri string) string {
	realm := extractParam(wwwAuth, "realm")
	nonce := extractParam(wwwAuth, "nonce")

	ha1 := md5hex(username + ":" + realm + ":" + password)
	ha2 := md5hex(method + ":" + uri)
	response := md5hex(ha1 + ":" + nonce + ":" + ha2)

	return fmt.Sprintf(`Digest username="%s", realm="%s", nonce="%s", uri="%s", response="%s", algorithm=MD5`,
		username, realm, nonce, uri, response)
}

func extractParam(header, key string) string {
	search := key + `="`
	idx := 0
	for i := 0; i <= len(header)-len(search); i++ {
		if header[i:i+len(search)] == search {
			idx = i + len(search)
			break
		}
	}
	if idx == 0 {
		return ""
	}
	end := idx
	for end < len(header) && header[end] != '"' {
		end++
	}
	return header[idx:end]
}
