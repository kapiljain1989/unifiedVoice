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
  Hash,
  PhoneOff,
  PhoneOutgoing,
  Users,
  Star,
  FileText,
  MessageCircle,
  AudioLines,
  CircleStop,
  Play,
  Languages,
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

export const SIPGatewayNode = makeAgentNode(
  <Phone className="h-3.5 w-3.5 text-red-600" />,
  "sipGateway",
  { hasInput: false }
);

export const DTMFNode = makeAgentNode(
  <Hash className="h-3.5 w-3.5 text-red-600" />,
  "dtmf"
);

export const CallTransferNode = makeAgentNode(
  <PhoneForwarded className="h-3.5 w-3.5 text-red-600" />,
  "callTransfer",
  { hasOutput: false }
);

export const CallControlNode = makeAgentNode(
  <PhoneOff className="h-3.5 w-3.5 text-red-600" />,
  "callControl"
);

export const OutboundDialNode = makeAgentNode(
  <PhoneOutgoing className="h-3.5 w-3.5 text-red-600" />,
  "outboundDial"
);

export const ConferenceNode = makeAgentNode(
  <Users className="h-3.5 w-3.5 text-red-600" />,
  "conference"
);

export const DTMFSurveyNode = makeAgentNode(
  <Star className="h-3.5 w-3.5 text-amber-500" />,
  "dtmfSurvey"
);

export const TextTemplateNode = makeAgentNode(
  <FileText className="h-3.5 w-3.5 text-teal-600" />,
  "textTemplate"
);

export const OutputTextNode = makeAgentNode(
  <MessageCircle className="h-3.5 w-3.5 text-emerald-600" />,
  "outputText",
  { hasOutput: false }
);

export const OutputVoiceNode = makeAgentNode(
  <AudioLines className="h-3.5 w-3.5 text-blue-600" />,
  "outputVoice",
  { hasOutput: false }
);

export const StartTriggerNode = makeAgentNode(
  <Play className="h-3.5 w-3.5 text-green-600" />,
  "startTrigger",
  { hasInput: false }
);

export const TranslateNode = makeAgentNode(
  <Languages className="h-3.5 w-3.5 text-purple-600" />,
  "translate"
);

export const OutputEndNode = makeAgentNode(
  <CircleStop className="h-3.5 w-3.5 text-red-600" />,
  "outputEnd",
  { hasOutput: false }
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
  sipGateway: SIPGatewayNode,
  dtmf: DTMFNode,
  callTransfer: CallTransferNode,
  callControl: CallControlNode,
  outboundDial: OutboundDialNode,
  conference: ConferenceNode,
  dtmfSurvey: DTMFSurveyNode,
  textTemplate: TextTemplateNode,
  outputText: OutputTextNode,
  outputVoice: OutputVoiceNode,
  outputEnd: OutputEndNode,
  startTrigger: StartTriggerNode,
  translate: TranslateNode,
};
