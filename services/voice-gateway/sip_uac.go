package main

import (
	"context"
	"crypto/md5"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"log/slog"
	"math/rand"
	"net"
	"net/http"
	"strings"
	"time"

	"github.com/emiago/sipgo/sip"
)

// OutboundCall handles agent-initiated outbound calls through SIP trunks.

type outboundCallRequest struct {
	Number   string `json:"number"`
	TrunkID  string `json:"trunk_id"`
	CallerID string `json:"caller_id"`
	AgentID  string `json:"agent_id"`
}

// RegisterOutboundRoutes adds outbound call API
func (s *SIPServer) RegisterOutboundRoutes(mux *http.ServeMux) {
	mux.HandleFunc("/api/call/outbound", s.handleOutboundCall)
}

func (s *SIPServer) handleOutboundCall(w http.ResponseWriter, r *http.Request) {
	if r.Method != "POST" {
		http.Error(w, "POST required", http.StatusMethodNotAllowed)
		return
	}

	var req outboundCallRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid JSON"})
		return
	}
	if req.Number == "" {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "number required"})
		return
	}

	// Check if number matches a registered user (direct call)
	s.regMu.RLock()
	registeredAddr, isRegistered := s.registrations[req.Number]
	s.regMu.RUnlock()

	// Find outbound trunk
	trunk := s.findOutboundTrunk(req.TrunkID)
	if trunk == nil && !isRegistered {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "no outbound trunk configured and number not registered"})
		return
	}

	callerID := req.CallerID
	if callerID == "" && trunk != nil {
		callerID = trunk.CallerID
	}
	if callerID == "" {
		callerID = "voiceagent"
	}

	callID := fmt.Sprintf("outbound-%d", time.Now().UnixMilli())

	if isRegistered {
		// Direct call to registered user — override trunk address
		slog.Info("outbound call to registered user", "call_id", callID, "number", req.Number, "contact", registeredAddr)
		if trunk == nil {
			trunk = &SIPTrunk{Name: "direct", Address: "", Port: 5060, Codecs: "PCMU,PCMA"}
		}
		parts := strings.SplitN(registeredAddr, ":", 2)
		trunk.Address = parts[0]
		if len(parts) > 1 {
			fmt.Sscanf(parts[1], "%d", &trunk.Port)
		}
	}

	log := slog.With("call_id", callID, "number", req.Number, "trunk", trunk.Name, "dest", fmt.Sprintf("%s:%d", trunk.Address, trunk.Port))
	log.Info("outbound call initiated")

	// Start the outbound call in background
	go s.makeOutboundCall(callID, req.Number, callerID, trunk, req.AgentID)

	writeJSON(w, http.StatusOK, map[string]string{
		"call_id": callID,
		"status":  "dialing",
	})
}

func (s *SIPServer) findOutboundTrunk(trunkID string) *SIPTrunk {
	if s.gw == nil || database == nil {
		return nil
	}

	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()

	var query string
	var args []any
	if trunkID != "" {
		query = `SELECT id, name, address, port, transport, caller_id, codecs, COALESCE(username,''), COALESCE(password,'') FROM sip_trunks WHERE id=$1 AND status='active' LIMIT 1`
		args = []any{trunkID}
	} else {
		query = `SELECT id, name, address, port, transport, caller_id, codecs, COALESCE(username,''), COALESCE(password,'') FROM sip_trunks WHERE status='active' LIMIT 1`
	}

	var t SIPTrunk
	err := database.DB().QueryRowContext(ctx, query, args...).Scan(
		&t.ID, &t.Name, &t.Address, &t.Port, &t.Transport, &t.CallerID, &t.Codecs,
		&t.Username, &t.Password)
	if err != nil {
		return nil
	}
	if t.Port == 0 {
		t.Port = 5060
	}
	return &t
}

func (s *SIPServer) makeOutboundCall(callID, number, callerID string, trunk *SIPTrunk, agentID string) {
	log := slog.With("call_id", callID, "number", number)

	// Create copilot session EARLY so Console SSE can connect immediately
	copilot := getOrCreateSIPRECSession(s.gw, callID)
	copilot.callerNumber = number
	copilot.agentNumber = callerID

	// Allocate local RTP port
	localPort := s.allocateRTPPort()
	localIP := getLocalIP()

	// Create RTP listener
	ctx, cancel := context.WithCancel(context.Background())
	listener, err := NewRTPListener(localPort, "PCMU")
	if err != nil {
		log.Error("RTP listener failed", "err", err)
		cancel()
		return
	}

	// Build SDP offer
	sdp := fmt.Sprintf("v=0\r\n"+
		"o=VoiceAgent %d %d IN IP4 %s\r\n"+
		"s=VoiceAgent\r\n"+
		"c=IN IP4 %s\r\n"+
		"t=0 0\r\n"+
		"m=audio %d RTP/AVP 0 101\r\n"+
		"a=rtpmap:0 PCMU/8000\r\n"+
		"a=rtpmap:101 telephone-event/8000\r\n"+
		"a=fmtp:101 0-16\r\n"+
		"a=sendrecv\r\n"+
		"a=ptime:20\r\n",
		time.Now().UnixMilli(), time.Now().UnixMilli(), localIP,
		localIP, localPort)

	// Build SIP INVITE
	trunkAddr := fmt.Sprintf("%s:%d", trunk.Address, trunk.Port)
	requestURI := fmt.Sprintf("sip:%s@%s", number, trunkAddr)
	fromURI := fmt.Sprintf("<sip:%s@%s>", callerID, localIP)
	toURI := fmt.Sprintf("<sip:%s@%s>", number, trunk.Address)
	contactURI := fmt.Sprintf("<sip:%s@%s%s>", callerID, localIP, s.addr)
	branch := fmt.Sprintf("z9hG4bK-%d", time.Now().UnixNano())
	fromTag := fmt.Sprintf("outbound-%d", time.Now().UnixMilli())

	invite := fmt.Sprintf(
		"INVITE %s SIP/2.0\r\n"+
			"Via: SIP/2.0/UDP %s%s;rport;branch=%s\r\n"+
			"From: %s;tag=%s\r\n"+
			"To: %s\r\n"+
			"Call-ID: %s\r\n"+
			"CSeq: 1 INVITE\r\n"+
			"Contact: %s\r\n"+
			"Max-Forwards: 70\r\n"+
			"Content-Type: application/sdp\r\n"+
			"Content-Length: %d\r\n"+
			"\r\n%s",
		requestURI,
		localIP, s.addr, branch,
		fromURI, fromTag,
		toURI,
		callID,
		contactURI,
		len(sdp), sdp,
	)

	// Send INVITE via UDP
	addr, err := net.ResolveUDPAddr("udp4", trunkAddr)
	if err != nil {
		log.Error("resolve trunk address", "err", err)
		cancel()
		listener.Close()
		return
	}

	conn, err := net.DialUDP("udp4", nil, addr)
	if err != nil {
		log.Error("dial trunk", "err", err)
		cancel()
		listener.Close()
		return
	}

	response, cseq, err := s.sendInviteWithAuth(conn, invite, trunk,
		requestURI, fromURI, toURI, contactURI, callID, fromTag, localIP, sdp)
	if err != nil {
		log.Error("outbound INVITE failed", "err", err)
		cancel()
		listener.Close()
		conn.Close()
		return
	}

	remoteRTPAddr := ""
	remoteRTPPort := 0
	if idx := strings.Index(response, "m=audio"); idx >= 0 {
		fmt.Sscanf(response[idx:], "m=audio %d", &remoteRTPPort)
	}
	if idx := strings.Index(response, "c=IN IP4"); idx >= 0 {
		fmt.Sscanf(response[idx:], "c=IN IP4 %s", &remoteRTPAddr)
		remoteRTPAddr = strings.TrimSpace(remoteRTPAddr)
	}

	toTag := ""
	if idx := strings.Index(response, "To:"); idx >= 0 {
		toLine := response[idx:]
		if tagIdx := strings.Index(toLine, "tag="); tagIdx >= 0 {
			toTag = strings.TrimSpace(strings.SplitN(toLine[tagIdx+4:], "\r\n", 2)[0])
			toTag = strings.Split(toTag, ";")[0]
			toTag = strings.Split(toTag, ">")[0]
		}
	}

	log.Info("outbound call answered",
		"remote_rtp", fmt.Sprintf("%s:%d", remoteRTPAddr, remoteRTPPort),
		"to_tag", toTag)

	ack := fmt.Sprintf(
		"ACK %s SIP/2.0\r\n"+
			"Via: SIP/2.0/UDP %s%s;rport;branch=z9hG4bK-%d\r\n"+
			"From: %s;tag=%s\r\n"+
			"To: %s;tag=%s\r\n"+
			"Call-ID: %s\r\n"+
			"CSeq: %d ACK\r\n"+
			"Max-Forwards: 70\r\n"+
			"Content-Length: 0\r\n"+
			"\r\n",
		requestURI,
		localIP, s.addr, time.Now().UnixNano(),
		fromURI, fromTag,
		toURI, toTag,
		callID, cseq,
	)
	conn.Write([]byte(ack))

	// Set remote RTP address
	if remoteRTPAddr != "" && remoteRTPPort > 0 {
		listener.SetRemoteAddr(remoteRTPAddr, remoteRTPPort)
	}

	// Store session (copilot already created at start of makeOutboundCall)
	sess := &siprecRTPSession{
		callID:     callID,
		fromTag:    fromTag,
		toTag:      toTag,
		remoteAddr: remoteRTPAddr,
		remotePort: remoteRTPPort,
		codec:      "PCMU",
		localPort:  localPort,
		listener:   listener,
		copilot:    copilot,
		cancelFunc: cancel,
		sipFrom:    fromURI + ";tag=" + fromTag,
		sipTo:      toURI,
		sipCallID:  callID,
		sipSource:  trunkAddr,
		sipConn:    conn,
		isOutbound: true,
	}
	copilot.rtpSession = sess

	s.sessMu.Lock()
	s.sessions[callID+"_caller"] = sess
	s.sessMu.Unlock()

	// Start RTP receiver
	go listener.ReceiveAndDecode(ctx, copilot.pcmCaller, "caller", callID, copilot)

	// Add to queue so agent can pick on Console
	if s.gw.queueMgr != nil {
		s.gw.queueMgr.AddCaller("Outbound", queueEntry{
			ID:       fmt.Sprintf("q-%d", time.Now().UnixNano()),
			CallID:   callID,
			Number:   number,
			Reason:   "Outbound call",
			Priority: "high",
		})
	}

	// Ring the agent who initiated the call
	if agentID != "" && s.gw.acd != nil && s.gw.acd.agentMgr != nil {
		s.gw.acd.agentMgr.RingAgent(agentID, callID, number, "Outbound", 0)
	}

	log.Info("outbound call active")

	// Notify agent via SSE that call is answered — Console will auto-bridge
	if agentID != "" && s.gw.acd != nil && s.gw.acd.agentMgr != nil {
		s.gw.acd.agentMgr.RingAgent(agentID, callID, number, "Outbound-Answered", 0)
	}
	// Also broadcast via copilot SSE
	copilot.broadcastSSE(map[string]any{
		"type":    "call_answered",
		"call_id": callID,
		"number":  number,
	})

	// Keep connection alive for BYE
	go func() {
		defer conn.Close()
		defer listener.Close()
		defer cancel()

		buf := make([]byte, 4096)
		for {
			conn.SetReadDeadline(time.Now().Add(120 * time.Second))
			n, err := conn.Read(buf)
			if err != nil {
				log.Info("outbound call connection ended")
				return
			}
			msg := string(buf[:n])
			if strings.Contains(msg, "BYE") {
				log.Info("remote BYE received on outbound call")
				// Send 200 OK for BYE
				byeOK := fmt.Sprintf(
					"SIP/2.0 200 OK\r\n"+
						"Via: %s\r\n"+
						"Call-ID: %s\r\n"+
						"CSeq: 2 BYE\r\n"+
						"Content-Length: 0\r\n"+
						"\r\n",
					extractHeader(msg, "Via"),
					callID,
				)
				conn.Write([]byte(byeOK))

				// Close WebRTC bridge
				bridgeCallID := "bridge-" + callID
				if s.gw.webrtcMgr != nil {
					s.gw.webrtcMgr.mu.Lock()
					if wSess, ok := s.gw.webrtcMgr.sessions[bridgeCallID]; ok {
						wSess.close()
						delete(s.gw.webrtcMgr.sessions, bridgeCallID)
					}
					s.gw.webrtcMgr.mu.Unlock()
				}

				// Clean up
				if s.gw.queueMgr != nil {
					s.gw.queueMgr.RemoveCallerByCallID(callID)
				}
				if copilot != nil {
					copilot.cancel()
				}
				return
			}
		}
	}()
}

// dialSIPCall sets up a SIP call and returns the RTP session (used by conference for external third party).
func (s *SIPServer) dialSIPCall(callID, number, callerID string, trunk *SIPTrunk) (*siprecRTPSession, error) {
	log := slog.With("call_id", callID, "number", number)

	localPort := s.allocateRTPPort()
	localIP := getLocalIP()

	ctx, cancel := context.WithCancel(context.Background())
	listener, err := NewRTPListener(localPort, "PCMU")
	if err != nil {
		cancel()
		return nil, fmt.Errorf("rtp listener: %w", err)
	}

	sdpBody := fmt.Sprintf("v=0\r\no=VoiceAgent %d %d IN IP4 %s\r\ns=VoiceAgent\r\nc=IN IP4 %s\r\nt=0 0\r\nm=audio %d RTP/AVP 0 101\r\na=rtpmap:0 PCMU/8000\r\na=rtpmap:101 telephone-event/8000\r\na=fmtp:101 0-16\r\na=sendrecv\r\na=ptime:20\r\n",
		time.Now().UnixMilli(), time.Now().UnixMilli(), localIP, localIP, localPort)

	trunkAddr := fmt.Sprintf("%s:%d", trunk.Address, trunk.Port)
	requestURI := fmt.Sprintf("sip:%s@%s", number, trunkAddr)
	fromURI := fmt.Sprintf("<sip:%s@%s>", callerID, localIP)
	toURI := fmt.Sprintf("<sip:%s@%s>", number, trunk.Address)
	contactURI := fmt.Sprintf("<sip:%s@%s%s>", callerID, localIP, s.addr)
	branch := fmt.Sprintf("z9hG4bK-%d", time.Now().UnixNano())
	fromTag := fmt.Sprintf("conf-%d", time.Now().UnixMilli())

	invite := fmt.Sprintf("INVITE %s SIP/2.0\r\nVia: SIP/2.0/UDP %s%s;rport;branch=%s\r\nFrom: %s;tag=%s\r\nTo: %s\r\nCall-ID: %s\r\nCSeq: 1 INVITE\r\nContact: %s\r\nMax-Forwards: 70\r\nContent-Type: application/sdp\r\nContent-Length: %d\r\n\r\n%s",
		requestURI, localIP, s.addr, branch, fromURI, fromTag, toURI, callID, contactURI, len(sdpBody), sdpBody)

	addr, err := net.ResolveUDPAddr("udp4", trunkAddr)
	if err != nil {
		cancel()
		listener.Close()
		return nil, fmt.Errorf("resolve: %w", err)
	}

	conn, err := net.DialUDP("udp4", nil, addr)
	if err != nil {
		cancel()
		listener.Close()
		return nil, fmt.Errorf("dial: %w", err)
	}

	response, cseq, err := s.sendInviteWithAuth(conn, invite, trunk,
		requestURI, fromURI, toURI, contactURI, callID, fromTag, localIP, sdpBody)
	if err != nil {
		cancel()
		listener.Close()
		conn.Close()
		return nil, fmt.Errorf("conference INVITE failed: %w", err)
	}

	remoteRTPAddr := ""
	remoteRTPPort := 0
	if idx := strings.Index(response, "m=audio"); idx >= 0 {
		fmt.Sscanf(response[idx:], "m=audio %d", &remoteRTPPort)
	}
	if idx := strings.Index(response, "c=IN IP4"); idx >= 0 {
		fmt.Sscanf(response[idx:], "c=IN IP4 %s", &remoteRTPAddr)
		remoteRTPAddr = strings.TrimSpace(remoteRTPAddr)
	}

	toTag := ""
	if idx := strings.Index(response, "To:"); idx >= 0 {
		toLine := response[idx:]
		if tagIdx := strings.Index(toLine, "tag="); tagIdx >= 0 {
			toTag = strings.TrimSpace(strings.SplitN(toLine[tagIdx+4:], "\r\n", 2)[0])
			toTag = strings.Split(toTag, ";")[0]
			toTag = strings.Split(toTag, ">")[0]
		}
	}

	ack := fmt.Sprintf("ACK %s SIP/2.0\r\nVia: SIP/2.0/UDP %s%s;rport;branch=z9hG4bK-%d\r\nFrom: %s;tag=%s\r\nTo: %s;tag=%s\r\nCall-ID: %s\r\nCSeq: %d ACK\r\nMax-Forwards: 70\r\nContent-Length: 0\r\n\r\n",
		requestURI, localIP, s.addr, time.Now().UnixNano(), fromURI, fromTag, toURI, toTag, callID, cseq)
	conn.Write([]byte(ack))

	if remoteRTPAddr != "" && remoteRTPPort > 0 {
		listener.SetRemoteAddr(remoteRTPAddr, remoteRTPPort)
	}

	sess := &siprecRTPSession{
		callID:     callID,
		fromTag:    fromTag,
		toTag:      toTag,
		remoteAddr: remoteRTPAddr,
		remotePort: remoteRTPPort,
		codec:      "PCMU",
		localPort:  localPort,
		listener:   listener,
		cancelFunc: cancel,
		sipFrom:    fromURI + ";tag=" + fromTag,
		sipTo:      toURI,
		sipCallID:  callID,
		sipSource:  trunkAddr,
		sipConn:    conn,
		isOutbound: true,
	}

	s.sessMu.Lock()
	s.sessions[callID+"_conf"] = sess
	s.sessMu.Unlock()

	log.Info("conference call answered", "remote_rtp", fmt.Sprintf("%s:%d", remoteRTPAddr, remoteRTPPort))
	_ = ctx
	return sess, nil
}

// makePlaybackCall sends a SIP INVITE to the destination, streams WAV audio
// as RTP when answered, then sends BYE. The wavData must be raw PCM 16-bit
// 16kHz mono (with or without 44-byte WAV header).
func sanitizeNumber(num string) string {
	var b strings.Builder
	for _, c := range num {
		if c >= '0' && c <= '9' || c == '+' {
			b.WriteRune(c)
		}
	}
	return b.String()
}

func (s *SIPServer) makePlaybackCall(number, callerID string, trunk *SIPTrunk, wavData []byte) (callStatus string, retCallID string, retErr error) {
	number = sanitizeNumber(number)
	callerID = sanitizeNumber(callerID)
	if callerID == "" {
		callerID = "0000000000"
	}

	callID := fmt.Sprintf("playback-%d", time.Now().UnixMilli())
	log := slog.With("call_id", callID, "number", number)

	localPort := s.allocateRTPPort()
	localIP := getLocalIP()

	listener, err := NewRTPListener(localPort, "PCMU")
	if err != nil {
		return "failed", callID, fmt.Errorf("rtp listener: %w", err)
	}
	defer listener.Close()

	sdpBody := fmt.Sprintf("v=0\r\no=VoiceAgent %d %d IN IP4 %s\r\ns=VoiceAgent\r\nc=IN IP4 %s\r\nt=0 0\r\nm=audio %d RTP/AVP 0 101\r\na=rtpmap:0 PCMU/8000\r\na=rtpmap:101 telephone-event/8000\r\na=fmtp:101 0-16\r\na=sendonly\r\na=ptime:20\r\n",
		time.Now().UnixMilli(), time.Now().UnixMilli(), localIP, localIP, localPort)

	trunkAddr := fmt.Sprintf("%s:%d", trunk.Address, trunk.Port)
	requestURI := fmt.Sprintf("sip:%s@%s", number, trunkAddr)
	fromURI := fmt.Sprintf("<sip:%s@%s>", callerID, localIP)
	toURI := fmt.Sprintf("<sip:%s@%s>", number, trunk.Address)
	contactURI := fmt.Sprintf("<sip:%s@%s%s>", callerID, localIP, s.addr)
	branch := fmt.Sprintf("z9hG4bK-%d", time.Now().UnixNano())
	fromTag := fmt.Sprintf("play-%d", time.Now().UnixMilli())

	invite := fmt.Sprintf("INVITE %s SIP/2.0\r\nVia: SIP/2.0/UDP %s%s;rport;branch=%s\r\nFrom: %s;tag=%s\r\nTo: %s\r\nCall-ID: %s\r\nCSeq: 1 INVITE\r\nContact: %s\r\nMax-Forwards: 70\r\nContent-Type: application/sdp\r\nContent-Length: %d\r\n\r\n%s",
		requestURI, localIP, s.addr, branch, fromURI, fromTag, toURI, callID, contactURI, len(sdpBody), sdpBody)

	addr, err := net.ResolveUDPAddr("udp4", trunkAddr)
	if err != nil {
		return "failed", callID, fmt.Errorf("resolve: %w", err)
	}

	conn, err := net.DialUDP("udp4", nil, addr)
	if err != nil {
		return "failed", callID, fmt.Errorf("dial: %w", err)
	}
	defer conn.Close()

	response, cseq, err := s.sendInviteWithAuth(conn, invite, trunk,
		requestURI, fromURI, toURI, contactURI, callID, fromTag, localIP, sdpBody)
	if err != nil {
		return "failed", callID, fmt.Errorf("playback INVITE failed: %w", err)
	}

	remoteRTPAddr := ""
	remoteRTPPort := 0
	if idx := strings.Index(response, "m=audio"); idx >= 0 {
		fmt.Sscanf(response[idx:], "m=audio %d", &remoteRTPPort)
	}
	if idx := strings.Index(response, "c=IN IP4"); idx >= 0 {
		fmt.Sscanf(response[idx:], "c=IN IP4 %s", &remoteRTPAddr)
		remoteRTPAddr = strings.TrimSpace(remoteRTPAddr)
	}

	toTag := ""
	if idx := strings.Index(response, "To:"); idx >= 0 {
		toLine := response[idx:]
		if tagIdx := strings.Index(toLine, "tag="); tagIdx >= 0 {
			toTag = strings.TrimSpace(strings.SplitN(toLine[tagIdx+4:], "\r\n", 2)[0])
			toTag = strings.Split(toTag, ";")[0]
			toTag = strings.Split(toTag, ">")[0]
		}
	}

	ack := fmt.Sprintf("ACK %s SIP/2.0\r\nVia: SIP/2.0/UDP %s%s;rport;branch=z9hG4bK-%d\r\nFrom: %s;tag=%s\r\nTo: %s;tag=%s\r\nCall-ID: %s\r\nCSeq: %d ACK\r\nMax-Forwards: 70\r\nContent-Length: 0\r\n\r\n",
		requestURI, localIP, s.addr, time.Now().UnixNano(), fromURI, fromTag, toURI, toTag, callID, cseq)
	conn.Write([]byte(ack))

	log.Info("call answered, starting audio playback",
		"remote_rtp", fmt.Sprintf("%s:%d", remoteRTPAddr, remoteRTPPort))

	if remoteRTPAddr != "" && remoteRTPPort > 0 {
		listener.SetRemoteAddr(remoteRTPAddr, remoteRTPPort)
	}

	pcmData := wavData
	if len(pcmData) > 44 && string(pcmData[:4]) == "RIFF" {
		pcmData = pcmData[44:]
	}

	const chunkSize = 640
	for offset := 0; offset < len(pcmData); offset += chunkSize {
		end := offset + chunkSize
		if end > len(pcmData) {
			end = len(pcmData)
		}
		chunk := pcmData[offset:end]
		if err := listener.SendPCM(chunk); err != nil {
			log.Error("rtp send failed", "err", err)
			break
		}
		time.Sleep(20 * time.Millisecond)
	}

	log.Info("playback complete, sending BYE")

	byeCSeq := cseq + 1
	bye := fmt.Sprintf("BYE %s SIP/2.0\r\nVia: SIP/2.0/UDP %s%s;rport;branch=z9hG4bK-%d\r\nFrom: %s;tag=%s\r\nTo: %s;tag=%s\r\nCall-ID: %s\r\nCSeq: %d BYE\r\nMax-Forwards: 70\r\nContent-Length: 0\r\n\r\n",
		requestURI, localIP, s.addr, time.Now().UnixNano(), fromURI, fromTag, toURI, toTag, callID, byeCSeq)
	conn.Write([]byte(bye))

	buf := make([]byte, 4096)
	deadline := time.Now().Add(5 * time.Second)
	conn.SetReadDeadline(deadline)
	for time.Now().Before(deadline) {
		n, err := conn.Read(buf)
		if err != nil {
			conn.Write([]byte(bye))
			break
		}
		resp := string(buf[:n])
		if strings.Contains(resp, "200") {
			log.Info("BYE acknowledged (200 OK)")
			break
		}
		if strings.Contains(resp, "407") {
			continue
		}
		conn.Write([]byte(bye))
		time.Sleep(500 * time.Millisecond)
	}

	log.Info("playback call completed")
	return "answered", callID, nil
}

func extractHeader(msg, header string) string {
	for _, line := range strings.Split(msg, "\r\n") {
		if strings.HasPrefix(line, header+":") || strings.HasPrefix(line, header+" :") {
			return strings.TrimSpace(strings.SplitN(line, ":", 2)[1])
		}
	}
	return ""
}

// --- SIP Digest Authentication (RFC 2617) ---

func md5hex(s string) string {
	h := md5.Sum([]byte(s))
	return hex.EncodeToString(h[:])
}

type digestChallenge struct {
	realm     string
	nonce     string
	qop       string
	opaque    string
	algorithm string
}

func parseProxyAuthenticate(response string) *digestChallenge {
	hdr := extractHeader(response, "Proxy-Authenticate")
	if hdr == "" {
		return nil
	}
	hdr = strings.TrimPrefix(hdr, "Digest ")

	ch := &digestChallenge{}
	for _, part := range strings.Split(hdr, ",") {
		part = strings.TrimSpace(part)
		kv := strings.SplitN(part, "=", 2)
		if len(kv) != 2 {
			continue
		}
		key := strings.TrimSpace(kv[0])
		val := strings.Trim(strings.TrimSpace(kv[1]), "\"")
		switch key {
		case "realm":
			ch.realm = val
		case "nonce":
			ch.nonce = val
		case "qop":
			ch.qop = val
		case "opaque":
			ch.opaque = val
		case "algorithm":
			ch.algorithm = val
		}
	}
	if ch.realm == "" || ch.nonce == "" {
		return nil
	}
	return ch
}

func computeDigestResponse(username, password, realm, nonce, method, uri, qop, nc, cnonce string) string {
	ha1 := md5hex(username + ":" + realm + ":" + password)
	ha2 := md5hex(method + ":" + uri)
	if qop == "auth" {
		return md5hex(ha1 + ":" + nonce + ":" + nc + ":" + cnonce + ":" + qop + ":" + ha2)
	}
	return md5hex(ha1 + ":" + nonce + ":" + ha2)
}

func buildProxyAuthHeader(username, realm, nonce, uri, qop, nc, cnonce, response, opaque string) string {
	h := fmt.Sprintf(`Proxy-Authorization: Digest username="%s", realm="%s", nonce="%s", uri="%s", response="%s"`,
		username, realm, nonce, uri, response)
	if qop != "" {
		h += fmt.Sprintf(`, qop=%s, nc=%s, cnonce="%s"`, qop, nc, cnonce)
	}
	if opaque != "" {
		h += fmt.Sprintf(`, opaque="%s"`, opaque)
	}
	h += `, algorithm=MD5`
	return h
}

func (s *SIPServer) sendInviteWithAuth(conn *net.UDPConn, invite string, trunk *SIPTrunk,
	requestURI, fromURI, toURI, contactURI, callID, fromTag, localIP, sdpBody string) (response string, cseq int, err error) {

	log := slog.With("call_id", callID)
	buf := make([]byte, 4096)
	authAttempted := false
	cseq = 1

	log.Info("sending INVITE to trunk")
	conn.Write([]byte(invite))

	for {
		conn.SetReadDeadline(time.Now().Add(30 * time.Second))
		n, readErr := conn.Read(buf)
		if readErr != nil {
			return "", cseq, fmt.Errorf("no response: %w", readErr)
		}
		response = string(buf[:n])
		firstLine := strings.SplitN(response, "\r\n", 2)[0]
		log.Info("trunk response", "response", firstLine)

		statusCode := 0
		fmt.Sscanf(firstLine, "SIP/2.0 %d", &statusCode)

		switch {
		case statusCode >= 100 && statusCode < 200:
			continue

		case statusCode == 200:
			return response, cseq, nil

		case statusCode == 407 && !authAttempted:
			if trunk.Username == "" || trunk.Password == "" {
				return "", cseq, fmt.Errorf("407 auth required but trunk has no credentials")
			}
			ch := parseProxyAuthenticate(response)
			if ch == nil {
				return "", cseq, fmt.Errorf("407 but could not parse Proxy-Authenticate header")
			}
			nc := "00000001"
			cnonce := fmt.Sprintf("%08x", rand.Uint32())
			digestURI := requestURI
			resp := computeDigestResponse(trunk.Username, trunk.Password, ch.realm, ch.nonce,
				"INVITE", digestURI, ch.qop, nc, cnonce)
			authHdr := buildProxyAuthHeader(trunk.Username, ch.realm, ch.nonce, digestURI,
				ch.qop, nc, cnonce, resp, ch.opaque)

			// Send ACK for the 407
			ack407 := fmt.Sprintf("ACK %s SIP/2.0\r\nVia: SIP/2.0/UDP %s%s;rport;branch=z9hG4bK-%d\r\nFrom: %s;tag=%s\r\nTo: %s\r\nCall-ID: %s\r\nCSeq: 1 ACK\r\nMax-Forwards: 70\r\nContent-Length: 0\r\n\r\n",
				requestURI, localIP, s.addr, time.Now().UnixNano(), fromURI, fromTag, toURI, callID)
			conn.Write([]byte(ack407))

			branch2 := fmt.Sprintf("z9hG4bK-%d", time.Now().UnixNano())
			authInvite := fmt.Sprintf(
				"INVITE %s SIP/2.0\r\n"+
					"Via: SIP/2.0/UDP %s%s;rport;branch=%s\r\n"+
					"From: %s;tag=%s\r\n"+
					"To: %s\r\n"+
					"Call-ID: %s\r\n"+
					"CSeq: 2 INVITE\r\n"+
					"Contact: %s\r\n"+
					"Max-Forwards: 70\r\n"+
					"%s\r\n"+
					"Content-Type: application/sdp\r\n"+
					"Content-Length: %d\r\n"+
					"\r\n%s",
				requestURI,
				localIP, s.addr, branch2,
				fromURI, fromTag,
				toURI,
				callID,
				contactURI,
				authHdr,
				len(sdpBody), sdpBody,
			)

			log.Info("resending INVITE with digest auth", "realm", ch.realm)
			conn.Write([]byte(authInvite))
			authAttempted = true
			cseq = 2

		case statusCode == 407 && authAttempted:
			// Stale 407 from the first transaction relayed by proxy — skip it
			log.Info("ignoring stale 407 after auth retry")
			continue

		default:
			return "", cseq, fmt.Errorf("rejected: %s", firstLine)
		}
	}
}

// Ensure sip import is used
var _ sip.Request
