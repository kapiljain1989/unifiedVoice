"use client";

import { Mic, Phone, PhoneOff, Volume2, MessageSquare } from "lucide-react";
import { cn } from "@/lib/utils";
import { Button } from "@/components/ui/button";

interface TestAudioControlsProps {
  isConnected: boolean;
  isRecording: boolean;
  isSpeaking: boolean;
  onConnect: () => void;
  onConnectTextOnly: () => void;
  onDisconnect: () => void;
}

export function TestAudioControls({
  isConnected,
  isRecording,
  isSpeaking,
  onConnect,
  onConnectTextOnly,
  onDisconnect,
}: TestAudioControlsProps) {
  return (
    <div className="flex items-center justify-between border-t px-3 py-2">
      <div className="flex items-center gap-2">
        {isRecording && (
          <div className="flex items-center gap-1.5">
            <div
              className={cn(
                "h-2 w-2 rounded-full",
                isRecording ? "bg-red-500 animate-pulse" : "bg-muted-foreground"
              )}
            />
            <span className="text-[10px] text-muted-foreground">
              {isRecording ? "Listening" : "Paused"}
            </span>
          </div>
        )}
        {isSpeaking && (
          <div className="flex items-center gap-1.5">
            <Volume2 className="h-3 w-3 text-purple-500 animate-pulse" />
            <span className="text-[10px] text-muted-foreground">Speaking</span>
          </div>
        )}
      </div>

      {isConnected ? (
        <Button variant="destructive" size="sm" onClick={onDisconnect}>
          <PhoneOff className="mr-1.5 h-3.5 w-3.5" />
          End
        </Button>
      ) : (
        <div className="flex items-center gap-1.5">
          <Button size="sm" variant="outline" onClick={onConnectTextOnly} title="Text only">
            <MessageSquare className="mr-1.5 h-3.5 w-3.5" />
            Text
          </Button>
          <Button size="sm" onClick={onConnect} title="Voice + Text">
            <Mic className="mr-1.5 h-3.5 w-3.5" />
            Voice
          </Button>
        </div>
      )}
    </div>
  );
}
