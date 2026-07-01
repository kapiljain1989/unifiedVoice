"use client";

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
} from "lucide-react";
import { makeAgentNode } from "./base-agent-node";

export const VoiceTriggerNode = makeAgentNode(
  <Phone className="h-3.5 w-3.5 text-green-600" />,
  "voiceTrigger",
  { hasInput: false }
);

export const STTNode = makeAgentNode(
  <Mic className="h-3.5 w-3.5 text-blue-600" />,
  "stt"
);

export const LLMBrainNode = makeAgentNode(
  <Brain className="h-3.5 w-3.5 text-purple-600" />,
  "llmBrain"
);

export const TTSNode = makeAgentNode(
  <Volume2 className="h-3.5 w-3.5 text-blue-600" />,
  "tts"
);

export const RAGFlowNode = makeAgentNode(
  <Database className="h-3.5 w-3.5 text-orange-600" />,
  "ragflow"
);

export const MCPToolNode = makeAgentNode(
  <Wrench className="h-3.5 w-3.5 text-orange-600" />,
  "mcpTool"
);

export const ConditionalNode = makeAgentNode(
  <GitBranch className="h-3.5 w-3.5 text-yellow-600" />,
  "conditional"
);

export const VariableNode = makeAgentNode(
  <Variable className="h-3.5 w-3.5 text-yellow-600" />,
  "variable"
);

export const ConversationMemoryNode = makeAgentNode(
  <MessageSquare className="h-3.5 w-3.5 text-purple-600" />,
  "conversationMemory"
);

export const HumanHandoffNode = makeAgentNode(
  <PhoneForwarded className="h-3.5 w-3.5 text-yellow-600" />,
  "humanHandoff",
  { hasOutput: false }
);

export const FunctionNode = makeAgentNode(
  <Code className="h-3.5 w-3.5 text-orange-600" />,
  "function"
);

export const DatabaseNode = makeAgentNode(
  <Server className="h-3.5 w-3.5 text-orange-600" />,
  "database"
);

export const WaitNode = makeAgentNode(
  <Timer className="h-3.5 w-3.5 text-yellow-600" />,
  "wait"
);

export const TextNode = makeAgentNode(
  <Type className="h-3.5 w-3.5 text-green-600" />,
  "text",
  { hasInput: false }
);

export const nodeTypes = {
  voiceTrigger: VoiceTriggerNode,
  stt: STTNode,
  llmBrain: LLMBrainNode,
  tts: TTSNode,
  ragflow: RAGFlowNode,
  mcpTool: MCPToolNode,
  conditional: ConditionalNode,
  variable: VariableNode,
  conversationMemory: ConversationMemoryNode,
  humanHandoff: HumanHandoffNode,
  function: FunctionNode,
  database: DatabaseNode,
  wait: WaitNode,
  text: TextNode,
};
