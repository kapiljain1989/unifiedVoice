"use client";

import { create } from "zustand";
import {
  type Node,
  type Edge,
  type OnNodesChange,
  type OnEdgesChange,
  type Connection,
  applyNodeChanges,
  applyEdgeChanges,
  addEdge,
} from "@xyflow/react";
import type {
  GraphDefinition,
  NodeType,
  EdgeType,
  ValidationError,
} from "@/lib/api/types";

export interface AgentNodeData extends Record<string, unknown> {
  label: string;
  config: Record<string, unknown>;
  output_mapping?: Record<string, string>;
}

export type AgentNode = Node<AgentNodeData>;
export type AgentEdge = Edge & { data?: { edgeType?: EdgeType } };

interface UndoEntry {
  nodes: AgentNode[];
  edges: AgentEdge[];
}

export interface TraceEntry {
  nodeId: string;
  nodeType: string;
  event: string;
  durationMs?: number;
  timestamp: number;
}

interface AgentCanvasState {
  nodes: AgentNode[];
  edges: AgentEdge[];
  selectedNodeId: string | null;
  isDirty: boolean;
  validationErrors: ValidationError[];
  undoStack: UndoEntry[];
  redoStack: UndoEntry[];
  activeTraceNodeId: string | null;
  traceLog: TraceEntry[];

  setNodes: (nodes: AgentNode[]) => void;
  setEdges: (edges: AgentEdge[]) => void;
  onNodesChange: OnNodesChange<AgentNode>;
  onEdgesChange: OnEdgesChange<AgentEdge>;
  onConnect: (connection: Connection) => void;

  addNode: (type: NodeType, position: { x: number; y: number }, label: string) => void;
  removeNode: (nodeId: string) => void;
  removeEdge: (edgeId: string) => void;
  selectNode: (nodeId: string | null) => void;
  updateNodeConfig: (nodeId: string, config: Record<string, unknown>) => void;
  updateNodeLabel: (nodeId: string, label: string) => void;
  updateNodeOutputMapping: (nodeId: string, mapping: Record<string, string>) => void;

  pushUndo: () => void;
  undo: () => void;
  redo: () => void;

  loadFromVersion: (graph: GraphDefinition) => void;
  serializeForSave: () => GraphDefinition;
  setValidationErrors: (errors: ValidationError[]) => void;
  clearDirty: () => void;
  reset: () => void;
  pushTraceEvent: (entry: TraceEntry) => void;
  clearTrace: () => void;
}

let nodeCounter = 0;

export const useAgentCanvasStore = create<AgentCanvasState>()((set, get) => ({
  nodes: [],
  edges: [],
  selectedNodeId: null,
  isDirty: false,
  validationErrors: [],
  undoStack: [],
  redoStack: [],

  setNodes: (nodes) => set({ nodes, isDirty: true }),
  setEdges: (edges) => set({ edges, isDirty: true }),

  onNodesChange: (changes) => {
    const structural = changes.some(
      (c) => c.type === "add" || c.type === "remove" || c.type === "replace" || c.type === "position"
    );
    set({
      nodes: applyNodeChanges(changes, get().nodes),
      ...(structural ? { isDirty: true } : {}),
    });
  },

  onEdgesChange: (changes) => {
    const structural = changes.some(
      (c) => c.type === "add" || c.type === "remove" || c.type === "replace"
    );
    set({
      edges: applyEdgeChanges(changes, get().edges),
      ...(structural ? { isDirty: true } : {}),
    });
  },

  onConnect: (connection) => {
    get().pushUndo();
    const edgeType = inferEdgeType(connection, get().nodes);
    set({
      edges: addEdge(
        {
          ...connection,
          type: edgeType,
          data: { edgeType: edgeType as EdgeType },
        },
        get().edges
      ),
      isDirty: true,
    });
  },

  addNode: (type, position, label) => {
    get().pushUndo();
    const id = `${type}_${++nodeCounter}`;
    const newNode: AgentNode = {
      id,
      type,
      position,
      data: { label, config: {} },
    };
    set({
      nodes: [...get().nodes, newNode],
      isDirty: true,
    });
  },

  removeNode: (nodeId) => {
    get().pushUndo();
    set({
      nodes: get().nodes.filter((n) => n.id !== nodeId),
      edges: get().edges.filter(
        (e) => e.source !== nodeId && e.target !== nodeId
      ),
      selectedNodeId:
        get().selectedNodeId === nodeId ? null : get().selectedNodeId,
      isDirty: true,
    });
  },

  removeEdge: (edgeId) => {
    get().pushUndo();
    set({
      edges: get().edges.filter((e) => e.id !== edgeId),
      isDirty: true,
    });
  },

  selectNode: (nodeId) => set({ selectedNodeId: nodeId }),

  updateNodeConfig: (nodeId, config) => {
    set({
      nodes: get().nodes.map((n) =>
        n.id === nodeId
          ? { ...n, data: { ...n.data, config: { ...n.data.config, ...config } } }
          : n
      ),
      isDirty: true,
    });
  },

  updateNodeLabel: (nodeId, label) => {
    set({
      nodes: get().nodes.map((n) =>
        n.id === nodeId ? { ...n, data: { ...n.data, label } } : n
      ),
      isDirty: true,
    });
  },

  updateNodeOutputMapping: (nodeId, mapping) => {
    set({
      nodes: get().nodes.map((n) =>
        n.id === nodeId
          ? { ...n, data: { ...n.data, output_mapping: Object.keys(mapping).length > 0 ? mapping : undefined } }
          : n
      ),
      isDirty: true,
    });
  },

  pushUndo: () => {
    const { nodes, edges, undoStack } = get();
    const stack = [...undoStack, { nodes: [...nodes], edges: [...edges] }];
    if (stack.length > 50) stack.shift();
    set({ undoStack: stack, redoStack: [] });
  },

  undo: () => {
    const { nodes, edges, undoStack, redoStack } = get();
    if (undoStack.length === 0) return;
    const prev = undoStack[undoStack.length - 1];
    set({
      nodes: prev.nodes,
      edges: prev.edges,
      undoStack: undoStack.slice(0, -1),
      redoStack: [...redoStack, { nodes, edges }],
      isDirty: true,
    });
  },

  redo: () => {
    const { nodes, edges, undoStack, redoStack } = get();
    if (redoStack.length === 0) return;
    const next = redoStack[redoStack.length - 1];
    set({
      nodes: next.nodes,
      edges: next.edges,
      redoStack: redoStack.slice(0, -1),
      undoStack: [...undoStack, { nodes, edges }],
      isDirty: true,
    });
  },

  loadFromVersion: (graph) => {
    nodeCounter = 0;
    const nodes: AgentNode[] = graph.nodes.map((n) => {
      const numMatch = n.id.match(/_(\d+)$/);
      if (numMatch) {
        const num = parseInt(numMatch[1], 10);
        if (num > nodeCounter) nodeCounter = num;
      }
      return {
        id: n.id,
        type: n.type,
        position: n.position,
        data: {
          label: n.data.label,
          config: (n.data.config ?? {}) as Record<string, unknown>,
          output_mapping: n.data.output_mapping,
        },
      };
    });
    const edges: AgentEdge[] = graph.edges.map((e) => ({
      id: e.id,
      source: e.source,
      target: e.target,
      sourceHandle: e.sourceHandle ?? undefined,
      targetHandle: e.targetHandle ?? undefined,
      type: e.type,
      data: { edgeType: e.type },
    }));
    set({
      nodes,
      edges,
      selectedNodeId: null,
      isDirty: false,
      validationErrors: [],
      undoStack: [],
      redoStack: [],
    });
  },

  serializeForSave: () => {
    const { nodes, edges } = get();
    return {
      nodes: nodes.map((n) => ({
        id: n.id,
        type: (n.type ?? "voiceTrigger") as NodeType,
        position: n.position,
        data: {
          label: n.data.label,
          config: n.data.config,
          ...(n.data.output_mapping && { output_mapping: n.data.output_mapping }),
        },
      })),
      edges: edges.map((e) => ({
        id: e.id,
        source: e.source,
        target: e.target,
        sourceHandle: e.sourceHandle ?? undefined,
        targetHandle: e.targetHandle ?? undefined,
        type: (e.data?.edgeType ?? e.type ?? "text") as EdgeType,
      })),
      viewport: { x: 0, y: 0, zoom: 1 },
    };
  },

  setValidationErrors: (errors) => set({ validationErrors: errors }),
  clearDirty: () => set({ isDirty: false }),
  activeTraceNodeId: null,
  traceLog: [],

  pushTraceEvent: (entry) => {
    set((state) => ({
      activeTraceNodeId: entry.nodeId,
      traceLog: [...state.traceLog, entry],
    }));
  },

  clearTrace: () => set({ activeTraceNodeId: null, traceLog: [] }),

  reset: () =>
    set({
      nodes: [],
      edges: [],
      selectedNodeId: null,
      isDirty: false,
      validationErrors: [],
      undoStack: [],
      redoStack: [],
      activeTraceNodeId: null,
      traceLog: [],
    }),
}));

function inferEdgeType(connection: Connection, nodes: AgentNode[]): string {
  const sourceNode = nodes.find((n) => n.id === connection.source);
  if (!sourceNode) return "text";
  switch (sourceNode.type) {
    case "voiceTrigger":
    case "stt":
    case "tts":
      return "audio";
    case "mcpTool":
    case "ragflow":
    case "function":
    case "database":
      return "tool";
    default:
      return "text";
  }
}
