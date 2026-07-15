"use client";

import { type DragEvent } from "react";
import {
  Phone,
  Mic,
  Brain,
  Volume2,
  Database,
  Wrench,
  GitBranch,
  Variable,
  MessageSquare,
  PhoneForwarded,
  Code,
  Server,
  Timer,
  Type,
  Hash,
  PhoneOff,
  PhoneOutgoing,
  Play,
  Star,
  Users,
  FileText,
  MessageCircle,
  AudioLines,
  CircleStop,
  Languages,
  type LucideIcon,
} from "lucide-react";
import type { NodeType } from "@/lib/api/types";

interface PaletteItem {
  type: NodeType;
  label: string;
  icon: LucideIcon;
}

interface PaletteGroup {
  category: string;
  items: PaletteItem[];
}

const palette: PaletteGroup[] = [
  {
    category: "Trigger",
    items: [
      { type: "startTrigger", label: "Start", icon: Play },
      { type: "voiceTrigger", label: "Voice Trigger", icon: Phone },
      { type: "text", label: "Text Trigger", icon: Type },
    ],
  },
  {
    category: "Speech",
    items: [
      { type: "stt", label: "STT", icon: Mic },
      { type: "tts", label: "TTS", icon: Volume2 },
    ],
  },
  {
    category: "Intelligence",
    items: [
      { type: "llmBrain", label: "LLM Brain", icon: Brain },
      { type: "conversationMemory", label: "Memory", icon: MessageSquare },
      { type: "translate", label: "Translate", icon: Languages },
    ],
  },
  {
    category: "Tools",
    items: [
      { type: "ragflow", label: "Knowledge Base", icon: Database },
      { type: "database", label: "Database", icon: Server },
      { type: "mcpTool", label: "MCP Tool", icon: Wrench },
      { type: "function", label: "Function", icon: Code },
    ],
  },
  {
    category: "Telephony",
    items: [
      { type: "sipGateway", label: "SIP Gateway", icon: Phone },
      { type: "dtmf", label: "DTMF Input", icon: Hash },
      { type: "callTransfer", label: "Transfer", icon: PhoneForwarded },
      { type: "callControl", label: "Call Control", icon: PhoneOff },
      { type: "outboundDial", label: "Outbound Dial", icon: PhoneOutgoing },
      { type: "conference", label: "Conference", icon: Users },
      { type: "dtmfSurvey", label: "DTMF Survey", icon: Star },
    ],
  },
  {
    category: "Logic",
    items: [
      { type: "conditional", label: "Conditional", icon: GitBranch },
      { type: "variable", label: "Variable", icon: Variable },
      { type: "humanHandoff", label: "Handoff", icon: PhoneForwarded },
      { type: "wait", label: "Wait", icon: Timer },
      { type: "textTemplate", label: "Text Template", icon: FileText },
    ],
  },
  {
    category: "Output",
    items: [
      { type: "outputText", label: "Text Output", icon: MessageCircle },
      { type: "outputVoice", label: "Voice Output", icon: AudioLines },
      { type: "outputEnd", label: "End", icon: CircleStop },
    ],
  },
];

function onDragStart(event: DragEvent, nodeType: NodeType, label: string) {
  event.dataTransfer.setData("application/agentnode-type", nodeType);
  event.dataTransfer.setData("application/agentnode-label", label);
  event.dataTransfer.effectAllowed = "move";
}

export function NodePalette() {
  return (
    <div className="w-48 border-r bg-background p-3 space-y-4 overflow-y-auto">
      <h3 className="text-xs font-semibold text-muted-foreground uppercase tracking-wider">
        Nodes
      </h3>
      {palette.map((group) => (
        <div key={group.category}>
          <p className="text-[10px] font-medium text-muted-foreground uppercase tracking-wider mb-1.5">
            {group.category}
          </p>
          <div className="space-y-1">
            {group.items.map((item) => (
              <div
                key={item.type}
                draggable
                onDragStart={(e) => onDragStart(e, item.type, item.label)}
                className="flex items-center gap-2 rounded-md border px-2 py-1.5 text-xs cursor-grab hover:bg-muted active:cursor-grabbing transition-colors"
              >
                <item.icon className="h-3.5 w-3.5 shrink-0 text-muted-foreground" />
                <span>{item.label}</span>
              </div>
            ))}
          </div>
        </div>
      ))}
    </div>
  );
}
