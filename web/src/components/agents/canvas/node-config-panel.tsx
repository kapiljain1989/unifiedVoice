"use client";

import { X, Trash2 } from "lucide-react";
import { Button } from "@/components/ui/button";
import { Input } from "@/components/ui/input";
import { Label } from "@/components/ui/label";
import { ScrollArea } from "@/components/ui/scroll-area";
import { useAgentCanvasStore } from "@/stores/agent-canvas-store";
import { VoiceTriggerConfig } from "./configs/voice-trigger-config";
import { STTConfigPanel } from "./configs/stt-config";
import { LLMBrainConfig } from "./configs/llm-brain-config";
import { TTSConfigPanel } from "./configs/tts-config";
import { RAGFlowConfig } from "./configs/ragflow-config";
import { MCPToolConfig } from "./configs/mcp-tool-config";
import { ConditionalConfig } from "./configs/conditional-config";
import { VariableConfig } from "./configs/variable-config";
import { ConversationMemoryConfig } from "./configs/conversation-memory-config";
import { HumanHandoffConfig } from "./configs/human-handoff-config";
import { FunctionConfig } from "./configs/function-config";
import { DatabaseNodeConfig } from "./configs/database-config";
import { WaitConfig } from "./configs/wait-config";
import { TextConfig } from "./configs/text-config";
import { SIPGatewayConfig } from "./configs/sip-gateway-config";
import { DTMFConfig } from "./configs/dtmf-config";
import { CallTransferConfig } from "./configs/call-transfer-config";
import { CallControlConfig } from "./configs/call-control-config";
import { OutboundDialConfig } from "./configs/outbound-dial-config";
import { ConferenceConfig } from "./configs/conference-config";
import { DTMFSurveyConfig } from "./configs/dtmf-survey-config";
import { TextTemplateConfig } from "./configs/text-template-config";
import { OutputTextConfig } from "./configs/output-text-config";
import { OutputVoiceConfig } from "./configs/output-voice-config";
import { OutputEndConfig } from "./configs/output-end-config";
import { TranslateConfig } from "./configs/translate-config";
import { NodeOutputMapping } from "./configs/node-output-mapping";

const nodeTypeLabels: Record<string, string> = {
  voiceTrigger: "Voice Trigger",
  stt: "Speech-to-Text",
  llmBrain: "LLM Brain",
  tts: "Text-to-Speech",
  ragflow: "Knowledge Base",
  mcpTool: "MCP Tool",
  conditional: "Conditional",
  variable: "Variable",
  conversationMemory: "Conversation Memory",
  humanHandoff: "Human Handoff",
  function: "Function",
  database: "Database",
  wait: "Wait",
  text: "Text Trigger",
  sipGateway: "SIP Gateway",
  dtmf: "DTMF Input",
  callTransfer: "Call Transfer",
  callControl: "Call Control",
  outboundDial: "Outbound Dial",
  conference: "Conference",
  dtmfSurvey: "DTMF Survey",
  translate: "Translate",
  textTemplate: "Text Template",
  outputText: "Text Output",
  outputVoice: "Voice Output",
  outputEnd: "End",
  startTrigger: "Start",
};

export function NodeConfigPanel() {
  const selectedNodeId = useAgentCanvasStore((s) => s.selectedNodeId);
  const nodes = useAgentCanvasStore((s) => s.nodes);
  const selectNode = useAgentCanvasStore((s) => s.selectNode);
  const updateNodeConfig = useAgentCanvasStore((s) => s.updateNodeConfig);
  const updateNodeLabel = useAgentCanvasStore((s) => s.updateNodeLabel);
  const updateNodeOutputMapping = useAgentCanvasStore((s) => s.updateNodeOutputMapping);
  const removeNode = useAgentCanvasStore((s) => s.removeNode);

  if (!selectedNodeId) return null;
  const node = nodes.find((n) => n.id === selectedNodeId);
  if (!node) return null;

  const nodeType = node.type ?? "";
  const config = node.data.config;
  const supportsOutputMapping = nodeType === "ragflow" || nodeType === "database";

  const handleConfigChange = (partial: Record<string, unknown>) => {
    updateNodeConfig(selectedNodeId, partial);
  };

  const renderConfig = () => {
    switch (nodeType) {
      case "voiceTrigger":
        return <VoiceTriggerConfig config={config} onChange={handleConfigChange} />;
      case "stt":
        return <STTConfigPanel config={config} onChange={handleConfigChange} />;
      case "llmBrain":
        return <LLMBrainConfig config={config} onChange={handleConfigChange} />;
      case "tts":
        return <TTSConfigPanel config={config} onChange={handleConfigChange} />;
      case "ragflow":
        return <RAGFlowConfig config={config} onChange={handleConfigChange} />;
      case "mcpTool":
        return <MCPToolConfig config={config} onChange={handleConfigChange} />;
      case "conditional":
        return <ConditionalConfig config={config} onChange={handleConfigChange} />;
      case "variable":
        return <VariableConfig config={config} onChange={handleConfigChange} />;
      case "conversationMemory":
        return <ConversationMemoryConfig config={config} onChange={handleConfigChange} />;
      case "humanHandoff":
        return <HumanHandoffConfig config={config} onChange={handleConfigChange} />;
      case "function":
        return <FunctionConfig config={config} onChange={handleConfigChange} />;
      case "database":
        return <DatabaseNodeConfig config={config} onChange={handleConfigChange} />;
      case "wait":
        return <WaitConfig config={config} onChange={handleConfigChange} />;
      case "text":
        return <TextConfig config={config} onChange={handleConfigChange} />;
      case "sipGateway":
        return <SIPGatewayConfig config={config} onChange={handleConfigChange} />;
      case "dtmf":
        return <DTMFConfig config={config} onChange={handleConfigChange} />;
      case "callTransfer":
        return <CallTransferConfig config={config} onChange={handleConfigChange} />;
      case "callControl":
        return <CallControlConfig config={config} onChange={handleConfigChange} />;
      case "outboundDial":
        return <OutboundDialConfig config={config} onChange={handleConfigChange} />;
      case "conference":
        return <ConferenceConfig config={config} onChange={handleConfigChange} />;
      case "dtmfSurvey":
        return <DTMFSurveyConfig config={config} onChange={handleConfigChange} />;
      case "translate":
        return <TranslateConfig config={config} onChange={handleConfigChange} />;
      case "textTemplate":
        return <TextTemplateConfig config={config} onChange={handleConfigChange} />;
      case "outputText":
        return <OutputTextConfig config={config} onChange={handleConfigChange} />;
      case "outputVoice":
        return <OutputVoiceConfig config={config} onChange={handleConfigChange} />;
      case "outputEnd":
        return <OutputEndConfig config={config} onChange={handleConfigChange} />;
      default:
        return <p className="text-xs text-muted-foreground">No configuration available.</p>;
    }
  };

  return (
    <div className="w-80 border-l bg-background flex flex-col h-full overflow-hidden">
      <div className="flex items-center justify-between border-b px-3 py-2 shrink-0">
        <div>
          <p className="text-xs font-medium">
            {nodeTypeLabels[nodeType] ?? nodeType}
          </p>
          <p className="text-[10px] text-muted-foreground">{node.id}</p>
        </div>
        <Button
          variant="ghost"
          size="icon-xs"
          onClick={() => selectNode(null)}
        >
          <X className="h-3.5 w-3.5" />
        </Button>
      </div>

      <ScrollArea className="flex-1 min-h-0">
        <div className="p-3 space-y-4">
          <div className="space-y-1.5">
            <Label className="text-xs">Label</Label>
            <Input
              value={node.data.label}
              onChange={(e) => updateNodeLabel(selectedNodeId, e.target.value)}
              className="h-7 text-xs"
            />
          </div>

          {renderConfig()}
          {supportsOutputMapping && (
            <NodeOutputMapping
              nodeType={nodeType}
              config={config}
              mapping={node.data.output_mapping ?? {}}
              onChange={(m) => updateNodeOutputMapping(selectedNodeId, m)}
            />
          )}
        </div>
      </ScrollArea>

      <div className="border-t p-3 shrink-0">
        <Button
          variant="destructive"
          size="sm"
          className="w-full"
          onClick={() => {
            removeNode(selectedNodeId);
          }}
        >
          <Trash2 className="mr-1.5 h-3.5 w-3.5" />
          Delete Node
        </Button>
      </div>
    </div>
  );
}
