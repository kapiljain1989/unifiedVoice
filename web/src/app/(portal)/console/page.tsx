"use client";

import { useState, useEffect, useRef, useCallback } from "react";
import {
  Phone,
  PhoneOff,
  PhoneOutgoing,
  Mic,
  MicOff,
  Pause,
  Play,
  ArrowRightLeft,
  Grid3x3,
  ChevronUp,
  PenLine,
  Radio,
  Sparkles,
  Users,
  Headset,
} from "lucide-react";
import type {
  CallState,
  AgentStatus,
  QueueCaller,
  TranscriptEntry,
  AIInsight,
  CopilotSuggestion,
  VoiceSentimentData,
} from "@/lib/api/console-types";
import { STATUS_COLORS } from "@/lib/api/console-types";
import { Input } from "@/components/ui/input";
import { Card } from "@/components/ui/card";
import apiClient from "@/lib/api/client";
import {
  holdCall,
  resumeCall,
  transferCall,
  conferenceCall,
  conferenceCallDrop,
} from "@/lib/api/console";
import {
  useQueues,
  useAgentDirectory,
  useSSEStream,
} from "@/hooks/use-console";
import { useWebRTC } from "@/hooks/use-webrtc";
import { StatusDot, ConsoleBadge, IconBtn } from "@/components/console/Primitives";
import { WebRTCHealth } from "@/components/console/WebRTCHealth";
import { DialPad } from "@/components/console/DialPad";
import { TransferPanel } from "@/components/console/TransferPanel";
import { QueueMonitor } from "@/components/console/QueueMonitor";
import { AgentDirectory } from "@/components/console/AgentDirectory";
import { CallerMoodGauge } from "@/components/console/CallerMoodGauge";
import { AICopilotPanel } from "@/components/console/AICopilotPanel";
import { PostCallSummary } from "@/components/console/PostCallSummary";
import { TranscriptPanel } from "@/components/console/TranscriptPanel";

const AGENT_STATUSES: AgentStatus[] = ["Available", "Busy", "On Break", "Wrap-up"];

const STATE_DISPLAY: Record<CallState, { label: string; color: string }> = {
  idle: { label: "READY", color: "slate" },
  dialing: { label: "DIALING", color: "cyan" },
  connected: { label: "CONNECTED", color: "emerald" },
  hold: { label: "ON HOLD", color: "amber" },
  muted: { label: "MUTED", color: "amber" },
  disconnected: { label: "ENDED", color: "rose" },
};

interface AgentProfileData {
  id: string;
  name: string;
  extension: string;
  department: string;
  status: string;
  queues: string[];
}

function formatTime(seconds: number) {
  const m = Math.floor(seconds / 60);
  const s = seconds % 60;
  return `${m}:${s.toString().padStart(2, "0")}`;
}

export default function ConsolePage() {
  const webrtc = useWebRTC();

  const [agentProfile, setAgentProfile] = useState<AgentProfileData | null>(null);
  const [profileLinked, setProfileLinked] = useState(true);

  const [callState, setCallState] = useState<CallState>("idle");
  const [callId, setCallId] = useState<string | null>(null);
  const [siprecCallId, setSiprecCallId] = useState<string | null>(null);
  const [agentStatus, setAgentStatus] = useState<AgentStatus>("Available");
  const [showStatusMenu, setShowStatusMenu] = useState(false);
  const [phoneNumber, setPhoneNumber] = useState("");
  const [showDialpad, setShowDialpad] = useState(false);
  const [showTransfer, setShowTransfer] = useState(false);
  const [callDuration, setCallDuration] = useState(0);
  const [notes, setNotes] = useState("");
  const [showNotesDrawer, setShowNotesDrawer] = useState(false);

  const [transcriptEntries, setTranscriptEntries] = useState<TranscriptEntry[]>([]);
  const [aiInsights, setAiInsights] = useState<AIInsight[]>([]);
  const [copilotSuggestions, setCopilotSuggestions] = useState<CopilotSuggestion[]>([]);
  const [voiceSentiment, setVoiceSentiment] = useState<VoiceSentimentData | null>(null);

  const [showPostCallSummary, setShowPostCallSummary] = useState(false);
  const [finalCallDuration, setFinalCallDuration] = useState(0);

  const [conferenceActive, setConferenceActive] = useState(false);
  const [conferenceParty, setConferenceParty] = useState<string | null>(null);
  const [transferTarget, setTransferTarget] = useState<string | null>(null);
  const [notification, setNotification] = useState<{ msg: string; color: string } | null>(null);

  const { data: queues = [] } = useQueues();
  const { data: teamMembers = [] } = useAgentDirectory();

  const isCallActive = callState === "connected" || callState === "hold" || callState === "muted";
  const cs = STATE_DISPLAY[callState];

  useEffect(() => {
    async function loadProfile() {
      try {
        const res = await apiClient.get("/gateway/api/agent/me");
        if (res.data?.linked && res.data?.profile) {
          setAgentProfile(res.data.profile);
          setProfileLinked(true);
          if (res.data.profile.status) setAgentStatus(res.data.profile.status as AgentStatus);
        } else {
          setProfileLinked(false);
        }
      } catch {
        setProfileLinked(false);
      }
    }
    loadProfile();
  }, []);

  useEffect(() => {
    if (!isCallActive) return;
    const iv = setInterval(() => setCallDuration((d) => d + 1), 1000);
    return () => clearInterval(iv);
  }, [isCallActive]);

  useEffect(() => {
    setCallState(webrtc.callState);
    if (webrtc.callId) setCallId(webrtc.callId);
    if (webrtc.callState === "connected") setAgentStatus("On Call");
  }, [webrtc.callState, webrtc.callId]);

  const [pendingSummaryCallId, setPendingSummaryCallId] = useState<string | null>(null);
  const sseCallId = pendingSummaryCallId
    || ((webrtc.callState === "connected" || callState === "dialing")
      ? (siprecCallId || webrtc.callId)
      : null);
  const sseStream = useSSEStream(sseCallId);

  useEffect(() => {
    setTranscriptEntries(sseStream.transcripts);
    setCopilotSuggestions(sseStream.suggestions);
    setVoiceSentiment(sseStream.voiceSentiment);
    if (sseStream.summary) {
      setShowPostCallSummary(true);
      setPendingSummaryCallId(null);
    }
  }, [sseStream.transcripts, sseStream.suggestions, sseStream.summary, sseStream.voiceSentiment]);

  useEffect(() => {
    if (sseStream.conferenceState?.active) {
      setConferenceActive(true);
      setConferenceParty(sseStream.conferenceState.thirdParty || null);
    } else if (sseStream.conferenceState === null && conferenceActive) {
      setConferenceActive(false);
      setConferenceParty(null);
    }
  }, [sseStream.conferenceState, conferenceActive]);

  useEffect(() => {
    if (sseStream.callStateFromSSE === "ended") {
      // Keep SSE alive to receive post-call summary
      const keepAliveId = siprecCallId || webrtc.callId;
      webrtc.hangup();
      setCallState("disconnected");
      setAgentStatus("Available");
      setTranscriptEntries([]);
      setAiInsights([]);
      setVoiceSentiment(null);
      setCopilotSuggestions([]);
      setSiprecCallId(null);
      setConferenceActive(false);
      setConferenceParty(null);
      // Don't clear pendingSummaryCallId — set it to keep SSE alive for summary
      if (keepAliveId && !pendingSummaryCallId) {
        setPendingSummaryCallId(keepAliveId);
        setTimeout(() => setPendingSummaryCallId(null), 30000);
      }
      setTimeout(() => setCallState("idle"), 1500);
    }
  }, [sseStream.callStateFromSSE]);

  function showNotif(msg: string, color = "cyan") {
    setNotification({ msg, color });
    setTimeout(() => setNotification(null), 3000);
  }

  function resetCallData() {
    setTranscriptEntries([]);
    setAiInsights([]);
    setVoiceSentiment(null);
    setCopilotSuggestions([]);
    setShowPostCallSummary(false);
    setSiprecCallId(null);
    setPendingSummaryCallId(null);
    setConferenceActive(false);
    setConferenceParty(null);
  }

  async function handleDial() {
    if (!phoneNumber) return;
    setCallDuration(0);
    resetCallData();
    try {
      setCallState("dialing");
      const res = await apiClient.post("/gateway/api/call/outbound", {
        number: phoneNumber,
        agent_id: agentProfile?.id,
      });
      if (res.data.call_id) {
        setSiprecCallId(res.data.call_id);
        showNotif(`Dialing ${phoneNumber}...`, "cyan");
        setTimeout(async () => {
          try {
            await apiClient.post("/gateway/api/queue/pick", {
              call_id: res.data.call_id,
              agent_id: agentProfile?.id,
              webrtc_bridge: true,
            });
            await webrtc.bridge(res.data.call_id, agentProfile?.id);
          } catch {}
        }, 3000);
      } else {
        showNotif("Dial failed", "rose");
        setCallState("idle");
      }
    } catch {
      setCallState("idle");
    }
  }

  function handleEndCall() {
    setFinalCallDuration(callDuration);
    // Capture call ID before resetCallData clears it
    const keepAliveId = siprecCallId || webrtc.callId;
    webrtc.hangup();
    setCallState("disconnected");
    resetCallData();
    setShowTransfer(false);
    setAgentStatus("Available");
    // Keep SSE alive to receive post-call summary from server
    if (keepAliveId) setPendingSummaryCallId(keepAliveId);
    // Clear SSE keepalive after 15s if summary hasn't arrived
    setTimeout(() => setPendingSummaryCallId(null), 30000);
    setTimeout(() => setCallState("idle"), 1500);
  }

  function handleMute() {
    if (callState === "muted") {
      webrtc.unmute();
      setCallState("connected");
    } else if (callState === "connected") {
      webrtc.mute();
      setCallState("muted");
    }
  }

  function handleHold() {
    if (callState === "hold") {
      if (callId) resumeCall(callId);
      setCallState("connected");
    } else if (callState === "connected" || callState === "muted") {
      if (callId) holdCall(callId);
      setCallState("hold");
    }
  }

  function handleDigit(d: string) {
    setPhoneNumber((prev) => prev + d);
    if (isCallActive) webrtc.sendDTMF(d);
  }

  async function handleBlindTransfer(target: string) {
    setShowTransfer(false);
    const cid = webrtc.callId || callId;
    if (!cid) return;
    try {
      await transferCall(cid, target, "blind");
      showNotif(`Transferred to ${target}`, "cyan");
      setCallState("idle");
      setSiprecCallId(null);
      resetCallData();
    } catch {
      showNotif("Transfer failed", "rose");
    }
  }

  function handleAttendedTransfer(target: string) {
    setTransferTarget(target);
    setCallState("hold");
    showNotif(`Consulting ${target}... Customer on hold`, "amber");
    setShowTransfer(false);
  }

  async function handleConference(agent: { name: string }) {
    const cid = siprecCallId || webrtc.callId;
    if (!cid) return;
    try {
      await conferenceCall(cid, agent.name, "agent");
      setConferenceActive(true);
      setConferenceParty(agent.name);
      showNotif(`Ringing ${agent.name} for conference...`, "violet");
    } catch {
      showNotif("Conference failed", "rose");
    }
  }

  async function handleDropThird() {
    const cid = siprecCallId || webrtc.callId;
    if (!cid) return;
    try {
      await conferenceCallDrop(cid, "third");
      setConferenceActive(false);
      setConferenceParty(null);
      showNotif("Third party dropped", "cyan");
    } catch {
      showNotif("Drop failed", "rose");
    }
  }

  async function handleLeaveConference() {
    const cid = siprecCallId || webrtc.callId;
    if (!cid) return;
    try {
      await conferenceCallDrop(cid, "self");
      setConferenceActive(false);
      setConferenceParty(null);
      webrtc.hangup();
      setCallState("disconnected");
      showNotif("Left conference", "cyan");
    } catch {
      showNotif("Leave failed", "rose");
    }
  }

  async function handlePickCall(caller: QueueCaller, queueName: string) {
    if (isCallActive) return;
    setPhoneNumber(caller.number);
    showNotif(`Picked up ${caller.number} from ${queueName} queue`, "emerald");
    setCallDuration(0);
    resetCallData();
    if (caller.call_id) {
      setSiprecCallId(caller.call_id);
      try {
        await apiClient.post("/gateway/api/queue/pick", {
          call_id: caller.call_id,
          agent_id: agentProfile?.id,
          webrtc_bridge: true,
        });
        await webrtc.bridge(caller.call_id, agentProfile?.id);
      } catch (err) {
        const msg = err instanceof Error ? err.message : "Bridge failed";
        console.error("Queue pick/bridge error:", msg);
        showNotif(`Bridge failed: ${msg}`, "rose");
        setCallState("idle");
        setSiprecCallId(null);
      }
    }
  }

  return (
    <div className="space-y-4">
      {/* ── PAGE HEADER ── */}
      <div className="flex items-center justify-between">
        <div>
          <h1 className="text-2xl font-semibold tracking-tight flex items-center gap-2">
            <Headset className="h-6 w-6" />
            Agent Console
          </h1>
          <p className="text-sm text-muted-foreground mt-1">
            {agentProfile ? `${agentProfile.name} — EXT ${agentProfile.extension || "?"}` : "Handle calls, monitor queues, and collaborate with your team"}
          </p>
        </div>
        <div className="flex items-center gap-3">
          <WebRTCHealth callState={callState} />
          <div className="relative">
            <button
              onClick={() => setShowStatusMenu(!showStatusMenu)}
              className="flex items-center gap-2 px-3 py-1.5 rounded-lg bg-muted border border-border hover:bg-muted/80 transition-colors"
            >
              <StatusDot status={agentStatus} size={7} pulse={agentStatus === "Available"} />
              <span className="text-xs font-medium text-foreground">{agentStatus}</span>
            </button>
            {showStatusMenu && (
              <div className="absolute right-0 top-full mt-1 w-40 py-1 rounded-lg bg-popover border border-border shadow-lg z-50 animate-[slide-up_0.3s_ease-out]">
                {AGENT_STATUSES.map((s) => (
                  <button
                    key={s}
                    onClick={async () => {
                      setAgentStatus(s);
                      setShowStatusMenu(false);
                      try {
                        await apiClient.post("/gateway/api/agent/me/status", { status: s });
                      } catch {}
                    }}
                    className={`w-full flex items-center gap-2 px-3 py-2 text-xs hover:bg-muted transition-colors ${agentStatus === s ? "text-cyan-600 dark:text-cyan-400" : "text-muted-foreground"}`}
                  >
                    <StatusDot status={s} size={6} />
                    {s}
                  </button>
                ))}
              </div>
            )}
          </div>
        </div>
      </div>

      {!profileLinked && (
        <div className="rounded-lg border border-amber-500/20 bg-amber-500/10 px-4 py-2.5 text-amber-700 dark:text-amber-400 text-xs font-medium">
          No agent profile linked to your account. Ask an admin to link your user to an agent profile.
        </div>
      )}

      {notification && (
        <div
          className={`rounded-lg px-4 py-2 text-[11px] font-mono tracking-wide animate-[slide-up_0.3s_ease-out] ${
            notification.color === "emerald" ? "bg-emerald-500/10 text-emerald-700 dark:text-emerald-400 border border-emerald-500/20" :
            notification.color === "amber" ? "bg-amber-500/10 text-amber-700 dark:text-amber-400 border border-amber-500/20" :
            notification.color === "violet" ? "bg-violet-500/10 text-violet-700 dark:text-violet-400 border border-violet-500/20" :
            notification.color === "rose" ? "bg-rose-500/10 text-rose-700 dark:text-rose-400 border border-rose-500/20" :
            "bg-cyan-500/10 text-cyan-700 dark:text-cyan-400 border border-cyan-500/20"
          }`}
        >
          {notification.msg}
        </div>
      )}

      {/* ── MAIN WORKSPACE ── */}
      <Card className="overflow-hidden !p-0 !gap-0">
        <div className="flex" style={{ height: "calc(100vh - 13rem)" }}>
          {/* LEFT: Dialer + Directory */}
          <div className="w-72 shrink-0 border-r border-border flex flex-col">
            <div className="px-4 py-5 border-b border-border">
              <div className="flex items-center justify-between mb-3">
                <ConsoleBadge color={cs.color}>{cs.label}</ConsoleBadge>
                {isCallActive && (
                  <span className="text-lg font-mono font-semibold text-foreground tabular-nums">
                    {formatTime(callDuration)}
                  </span>
                )}
              </div>

              <div className="flex items-center gap-2 mb-3">
                <Input
                  value={phoneNumber}
                  onChange={(e) => setPhoneNumber(e.target.value)}
                  placeholder="+1 (555) 000-0000"
                  className="flex-1 font-mono tabular-nums"
                  onKeyDown={(e) => e.key === "Enter" && handleDial()}
                  disabled={isCallActive}
                />
                <button
                  onClick={() => setShowDialpad(!showDialpad)}
                  className={`w-10 h-10 rounded-lg border flex items-center justify-center transition-colors ${showDialpad ? "bg-cyan-500/15 border-cyan-500/20 text-cyan-600 dark:text-cyan-400" : "bg-muted border-border text-muted-foreground hover:text-foreground"}`}
                >
                  <Grid3x3 size={16} />
                </button>
              </div>

              <DialPad visible={showDialpad} onDigit={handleDigit} />

              {conferenceActive && (
                <div className="mb-3 px-2.5 py-2 rounded-lg bg-violet-500/[0.06] border border-violet-500/15 animate-[slide-up_0.3s_ease-out]">
                  <div className="flex items-center gap-1.5 mb-1">
                    <Users size={12} strokeWidth={2} className="text-violet-500" />
                    <span className="text-[10px] font-mono text-violet-600 dark:text-violet-400 tracking-wider">3-WAY CONFERENCE</span>
                  </div>
                  <span className="text-xs text-muted-foreground block mb-2">{conferenceParty} connected</span>
                  <div className="flex gap-2">
                    <button onClick={handleDropThird} className="flex-1 px-2 py-1 text-[9px] font-mono rounded bg-rose-500/10 text-rose-600 dark:text-rose-400 border border-rose-500/20 hover:bg-rose-500/20 transition-colors">
                      DROP {conferenceParty?.toUpperCase()}
                    </button>
                    <button onClick={handleLeaveConference} className="flex-1 px-2 py-1 text-[9px] font-mono rounded bg-muted text-muted-foreground border border-border hover:bg-muted/80 transition-colors">
                      LEAVE
                    </button>
                  </div>
                </div>
              )}

              <div className="flex items-center justify-between">
                {callState === "idle" || callState === "disconnected" ? (
                  <button
                    onClick={handleDial}
                    disabled={!phoneNumber}
                    className={`w-full h-12 rounded-xl font-mono text-sm tracking-wider flex items-center justify-center gap-2 border transition-all active:scale-95 cursor-pointer ${phoneNumber ? "bg-emerald-500/15 text-emerald-600 dark:text-emerald-400 border-emerald-500/20 hover:bg-emerald-500/25 shadow-[0_0_20px_rgba(16,185,129,0.12)]" : "bg-muted text-muted-foreground/40 border-border cursor-not-allowed"}`}
                  >
                    <Phone size={18} strokeWidth={2} />
                    DIAL
                  </button>
                ) : callState === "dialing" ? (
                  <button
                    onClick={handleEndCall}
                    className="w-full h-12 rounded-xl bg-rose-500/15 text-rose-600 dark:text-rose-400 border border-rose-500/20 font-mono text-sm tracking-wider flex items-center justify-center gap-2 hover:bg-rose-500/25 shadow-[0_0_20px_rgba(244,63,94,0.12)] transition-all active:scale-95 cursor-pointer"
                  >
                    <PhoneOff size={18} strokeWidth={2} />
                    CANCEL
                  </button>
                ) : (
                  <div className="flex gap-2 w-full">
                    <IconBtn Icon={callState === "muted" ? MicOff : Mic} label="MUTE" onClick={handleMute} active={callState === "muted"} color="amber" />
                    <IconBtn Icon={callState === "hold" ? Play : Pause} label={callState === "hold" ? "RESUME" : "HOLD"} onClick={handleHold} active={callState === "hold"} color="amber" />
                    <IconBtn Icon={ArrowRightLeft} label="XFER" onClick={() => setShowTransfer(!showTransfer)} active={showTransfer} color="cyan" />
                    <button
                      onClick={handleEndCall}
                      className="flex-1 h-12 rounded-xl bg-rose-500/15 text-rose-600 dark:text-rose-400 border border-rose-500/20 font-mono text-[10px] tracking-wider flex flex-col items-center justify-center gap-0.5 hover:bg-rose-500/25 shadow-[0_0_20px_rgba(244,63,94,0.12)] transition-all active:scale-95 cursor-pointer"
                    >
                      <PhoneOff size={18} strokeWidth={2} />
                      <span>END</span>
                    </button>
                  </div>
                )}
              </div>
            </div>

            <div className="px-3 pt-2">
              <TransferPanel
                visible={showTransfer}
                agents={teamMembers}
                onBlindTransfer={handleBlindTransfer}
                onAttendedTransfer={handleAttendedTransfer}
                onClose={() => setShowTransfer(false)}
              />
            </div>

            {callState === "dialing" && (
              <div className="flex-1 flex items-center justify-center">
                <div className="relative">
                  <div className="w-16 h-16 rounded-full bg-cyan-500/20 flex items-center justify-center">
                    <PhoneOutgoing size={24} strokeWidth={1.8} className="text-cyan-500" />
                  </div>
                </div>
              </div>
            )}

            {callState !== "dialing" && (
              <div className="flex-1 flex flex-col min-h-0 border-t border-border">
                <div className="px-4 py-2.5 flex items-center justify-between">
                  <span className="text-[10px] font-mono text-muted-foreground tracking-wider">TEAM DIRECTORY</span>
                  <span className="text-[10px] font-mono text-muted-foreground/60">
                    {teamMembers.filter((a) => a.status === "Available").length} online
                  </span>
                </div>
                <div className="flex-1 overflow-y-auto px-2 pb-2">
                  <AgentDirectory
                    agents={[...teamMembers].sort((a, b) => {
                      const order: Record<string, number> = { "Available": 0, "On Call": 1, "Busy": 2, "On Break": 3, "Wrap-up": 4, "Offline": 5 };
                      return (order[a.status] ?? 4) - (order[b.status] ?? 4);
                    })}
                    callActive={isCallActive}
                    onTransfer={(a) => handleBlindTransfer(a.name)}
                    onConference={handleConference}
                  />
                </div>
              </div>
            )}
          </div>

          {/* CENTER: Transcript + Copilot */}
          <div className="flex-1 flex flex-col min-w-0 relative">
            <PostCallSummary
              summary={sseStream.summary}
              duration={finalCallDuration}
              visible={showPostCallSummary}
              onDismiss={() => setShowPostCallSummary(false)}
            />

            <div className="h-10 shrink-0 flex items-center border-b border-border px-4">
              <div className="flex items-center gap-2">
                <Radio size={13} strokeWidth={1.8} className="text-cyan-500" />
                <span className="text-[10px] font-mono text-cyan-600 dark:text-cyan-400 tracking-wider">LIVE TRANSCRIPT</span>
              </div>
              <div className="flex items-center gap-2 ml-auto">
                {isCallActive && (
                  <div className="flex items-center gap-1.5 ml-1">
                    <span className="w-1.5 h-1.5 rounded-full bg-rose-500 animate-pulse" />
                    <span className="text-[9px] font-mono text-muted-foreground">REC</span>
                  </div>
                )}
                <span className="text-[10px] font-mono text-muted-foreground/60 ml-1">{transcriptEntries.length} entries</span>
              </div>
            </div>

            <div className="flex-1 flex overflow-hidden" style={{ minHeight: 0 }}>
              <div className="flex-[3] overflow-hidden p-4 border-r border-border">
                <TranscriptPanel entries={transcriptEntries} insights={aiInsights} />
              </div>
              <div className="flex-[2] overflow-hidden flex flex-col">
                <div className="h-8 shrink-0 flex items-center gap-2 px-4 border-b border-border">
                  <Sparkles size={12} strokeWidth={2} className="text-violet-500" />
                  <span className="text-[10px] font-mono text-violet-600 dark:text-violet-400 tracking-wider">AI COPILOT</span>
                  {copilotSuggestions.length > 0 && (
                    <span className="ml-auto text-[9px] font-mono text-muted-foreground">{copilotSuggestions.length} suggestions</span>
                  )}
                </div>
                <div className="flex-1 overflow-hidden p-3">
                  <AICopilotPanel suggestions={copilotSuggestions} isActive={isCallActive || copilotSuggestions.length > 0} />
                </div>
              </div>
            </div>

            <div className={`shrink-0 border-t border-border transition-all duration-300 ${showNotesDrawer ? "h-36" : "h-8"}`}>
              <button
                onClick={() => setShowNotesDrawer(!showNotesDrawer)}
                className="w-full h-8 flex items-center gap-2 px-4 text-[10px] font-mono text-muted-foreground hover:text-foreground transition-colors"
              >
                <PenLine size={12} strokeWidth={1.8} />
                <span className="tracking-wider">CALL NOTES</span>
                {notes && !showNotesDrawer && <span className="w-1.5 h-1.5 rounded-full bg-cyan-400 ml-1" />}
                <ChevronUp size={12} className={`ml-auto transition-transform duration-200 ${showNotesDrawer ? "rotate-180" : ""}`} />
              </button>
              {showNotesDrawer && (
                <div className="h-[calc(100%-2rem)] animate-[fade-in_0.2s_ease-out]">
                  <textarea
                    value={notes}
                    onChange={(e) => setNotes(e.target.value)}
                    placeholder="Type call notes here..."
                    className="w-full h-full px-3 py-2.5 bg-transparent text-sm text-foreground placeholder:text-muted-foreground leading-relaxed resize-none focus:outline-none"
                  />
                </div>
              )}
            </div>
          </div>

          {/* RIGHT: Mood + Queues */}
          <div className="w-64 shrink-0 border-l border-border flex flex-col">
            <CallerMoodGauge sentiment={voiceSentiment} isActive={isCallActive} />

            <div className="px-3 py-2.5 border-b border-border">
              <div className="flex items-center justify-between">
                <span className="text-[10px] font-mono text-muted-foreground tracking-wider">QUEUE MONITOR</span>
                <span className={`text-[10px] font-mono ${queues.reduce((s, q) => s + q.callers.length, 0) > 6 ? "text-rose-500" : "text-emerald-500"}`}>
                  {queues.reduce((s, q) => s + q.callers.length, 0)} total
                </span>
              </div>
            </div>
            <div className="px-3 py-3 border-b border-border flex-1 overflow-y-auto">
              <QueueMonitor queues={queues} onPickCall={handlePickCall} callActive={isCallActive} />
            </div>

            {isCallActive && (
              <div className="px-3 py-3 border-b border-border animate-[fade-in_0.2s_ease-out]">
                <span className="text-[10px] font-mono text-muted-foreground tracking-wider block mb-2">CALL INFO</span>
                <div className="space-y-2">
                  <div className="flex justify-between text-[11px]">
                    <span className="text-muted-foreground font-mono">Number</span>
                    <span className="text-foreground font-mono">{phoneNumber}</span>
                  </div>
                  <div className="flex justify-between text-[11px]">
                    <span className="text-muted-foreground font-mono">Duration</span>
                    <span className="text-cyan-600 dark:text-cyan-400 font-mono">{formatTime(callDuration)}</span>
                  </div>
                  <div className="flex justify-between text-[11px]">
                    <span className="text-muted-foreground font-mono">State</span>
                    <ConsoleBadge color={cs.color}>{cs.label}</ConsoleBadge>
                  </div>
                </div>
              </div>
            )}
          </div>
        </div>
      </Card>
    </div>
  );
}
