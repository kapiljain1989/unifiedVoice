"use client";

import { type ReactNode } from "react";
import { Handle, Position } from "@xyflow/react";
import { cn } from "@/lib/utils";
import { useAgentCanvasStore, type AgentNodeData } from "@/stores/agent-canvas-store";

const fixedOutputVars: Record<string, string> = {
  stt: "user_input",
  llmBrain: "llm_response",
  conversationMemory: "memory",
  conference: "conference_id",
};

function getOutputVariable(nodeType: string, config: Record<string, unknown>): string | null {
  if (fixedOutputVars[nodeType]) return fixedOutputVars[nodeType];
  if (nodeType === "tts" && config?.output_mode === "wav") return "tts_audio";
  if (nodeType === "translate") {
    const v = config?.output_variable;
    if (typeof v === "string" && v) return v;
  }
  if (nodeType === "textTemplate" || nodeType === "ragflow" || nodeType === "dtmf" || nodeType === "dtmfSurvey") {
    const v = config?.output_variable;
    if (typeof v === "string" && v) return v;
  }
  if (nodeType === "outputVoice" || nodeType === "outputText") {
    const v = config?.source_variable;
    if (typeof v === "string" && v) return `← ${v}`;
  }
  return null;
}

const categoryColors: Record<string, string> = {
  trigger: "border-green-500/50 bg-green-50 dark:bg-green-950/30",
  speech: "border-blue-500/50 bg-blue-50 dark:bg-blue-950/30",
  intelligence: "border-purple-500/50 bg-purple-50 dark:bg-purple-950/30",
  tools: "border-orange-500/50 bg-orange-50 dark:bg-orange-950/30",
  logic: "border-yellow-500/50 bg-yellow-50 dark:bg-yellow-950/30",
  telephony: "border-red-500/50 bg-red-50 dark:bg-red-950/30",
  output: "border-emerald-500/50 bg-emerald-50 dark:bg-emerald-950/30",
};

const categoryByType: Record<string, string> = {
  voiceTrigger: "trigger",
  stt: "speech",
  tts: "speech",
  llmBrain: "intelligence",
  conversationMemory: "intelligence",
  translate: "intelligence",
  ragflow: "tools",
  mcpTool: "tools",
  function: "tools",
  database: "tools",
  conditional: "logic",
  variable: "logic",
  humanHandoff: "logic",
  wait: "logic",
  text: "trigger",
  sipGateway: "telephony",
  dtmf: "telephony",
  callTransfer: "telephony",
  callControl: "telephony",
  outboundDial: "telephony",
  conference: "telephony",
  dtmfSurvey: "telephony",
  textTemplate: "logic",
  outputText: "output",
  outputVoice: "output",
  outputEnd: "output",
  startTrigger: "trigger",
};

interface BaseAgentNodeProps {
  id: string;
  data: AgentNodeData;
  icon: ReactNode;
  hasInput?: boolean;
  hasOutput?: boolean;
  nodeType: string;
  children?: ReactNode;
}

export function BaseAgentNode({
  id,
  data,
  icon,
  hasInput = true,
  hasOutput = true,
  nodeType,
  children,
}: BaseAgentNodeProps) {
  const selectedNodeId = useAgentCanvasStore((s) => s.selectedNodeId);
  const selectNode = useAgentCanvasStore((s) => s.selectNode);
  const activeTraceNodeId = useAgentCanvasStore((s) => s.activeTraceNodeId);
  const category = categoryByType[nodeType] ?? "logic";
  const colorClass = categoryColors[category] ?? categoryColors.logic;
  const isSelected = selectedNodeId === id;
  const isTraceActive = activeTraceNodeId === id;
  const outputVar = getOutputVariable(nodeType, data.config ?? {});

  return (
    <div
      className={cn(
        "rounded-lg border-2 px-3 py-2 shadow-sm min-w-[140px] max-w-[200px] transition-shadow",
        colorClass,
        isSelected && "ring-2 ring-primary shadow-md",
        isTraceActive && "ring-2 ring-green-400 shadow-lg shadow-green-400/30 animate-pulse"
      )}
      onClick={(e) => {
        e.stopPropagation();
        selectNode(id);
      }}
    >
      {hasInput && (
        <Handle
          type="target"
          position={Position.Left}
          className="!w-2.5 !h-2.5 !bg-muted-foreground/50 !border-background"
        />
      )}
      <div className="flex items-center gap-2">
        <div className="shrink-0">{icon}</div>
        <span className="text-xs font-medium truncate">{data.label}</span>
      </div>
      {outputVar && (
        <div className="mt-1 flex">
          <span className="inline-block rounded bg-black/10 dark:bg-white/10 px-1.5 py-0.5 text-[9px] font-mono text-muted-foreground leading-tight truncate max-w-full">
            {outputVar}
          </span>
        </div>
      )}
      {children}
      {hasOutput && (
        <Handle
          type="source"
          position={Position.Right}
          className="!w-2.5 !h-2.5 !bg-muted-foreground/50 !border-background"
        />
      )}
    </div>
  );
}

export function makeAgentNode(
  icon: ReactNode,
  nodeType: string,
  options?: { hasInput?: boolean; hasOutput?: boolean }
) {
  return function AgentNode(props: { id: string; data: Record<string, unknown> }) {
    return (
      <BaseAgentNode
        id={props.id}
        data={props.data as AgentNodeData}
        icon={icon}
        nodeType={nodeType}
        hasInput={options?.hasInput}
        hasOutput={options?.hasOutput}
      />
    );
  };
}
