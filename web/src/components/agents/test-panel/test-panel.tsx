"use client";

import { useState, type KeyboardEvent } from "react";
import { X, FlaskConical, Send } from "lucide-react";
import { Button } from "@/components/ui/button";
import { Badge } from "@/components/ui/badge";
import { Input } from "@/components/ui/input";
import { useAgentTest } from "@/hooks/use-agent-test";
import { TestTranscript } from "./test-transcript";
import { TestAudioControls } from "./test-audio-controls";

interface TestPanelProps {
  agentId: string;
  latestVersion?: number;
  onClose: () => void;
}

export function TestPanel({ agentId, latestVersion, onClose }: TestPanelProps) {
  const {
    isConnected,
    isRecording,
    isSpeaking,
    sessionId,
    agentName,
    transcript,
    error,
    connect,
    disconnect,
    sendText,
  } = useAgentTest(agentId, latestVersion);

  const [textInput, setTextInput] = useState("");

  const handleClose = () => {
    if (isConnected) disconnect();
    onClose();
  };

  const handleSend = () => {
    const text = textInput.trim();
    if (!text || !isConnected) return;
    sendText(text);
    setTextInput("");
  };

  const handleKeyDown = (e: KeyboardEvent<HTMLInputElement>) => {
    if (e.key === "Enter" && !e.shiftKey) {
      e.preventDefault();
      handleSend();
    }
  };

  return (
    <div className="w-80 border-l bg-background flex flex-col">
      <div className="flex items-center justify-between border-b px-3 py-2">
        <div className="flex items-center gap-2">
          <FlaskConical className="h-4 w-4" />
          <span className="text-sm font-medium">Test</span>
          {isConnected && (
            <Badge variant="default" className="text-[10px]">
              Live
            </Badge>
          )}
        </div>
        <Button variant="ghost" size="icon-xs" onClick={handleClose}>
          <X className="h-3.5 w-3.5" />
        </Button>
      </div>

      {sessionId && (
        <div className="border-b px-3 py-1.5 text-[10px] text-muted-foreground">
          Session: {sessionId.slice(0, 16)}...
          {agentName && <span className="ml-2">({agentName})</span>}
        </div>
      )}

      {error && (
        <div className="mx-3 mt-2 rounded border border-destructive/50 bg-destructive/10 px-3 py-2 text-xs text-destructive">
          {error}
        </div>
      )}

      <TestTranscript transcript={transcript} />

      {isConnected && (
        <div className="flex items-center gap-1.5 border-t px-3 py-2">
          <Input
            value={textInput}
            onChange={(e) => setTextInput(e.target.value)}
            onKeyDown={handleKeyDown}
            placeholder="Type a message..."
            className="h-7 text-xs flex-1"
          />
          <Button
            variant="ghost"
            size="icon-xs"
            onClick={handleSend}
            disabled={!textInput.trim()}
          >
            <Send className="h-3.5 w-3.5" />
          </Button>
        </div>
      )}

      <TestAudioControls
        isConnected={isConnected}
        isRecording={isRecording}
        isSpeaking={isSpeaking}
        onConnect={() => connect(true)}
        onConnectTextOnly={() => connect(false)}
        onDisconnect={disconnect}
      />
    </div>
  );
}
