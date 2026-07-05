"use client";

import { useCallback, useRef, type DragEvent } from "react";
import {
  ReactFlow,
  Background,
  Controls,
  MiniMap,
  type ReactFlowInstance,
} from "@xyflow/react";
import "@xyflow/react/dist/style.css";

import { useAgentCanvasStore, type AgentNode, type AgentEdge } from "@/stores/agent-canvas-store";
import { nodeTypes } from "@/components/agents/nodes";
import { edgeTypes } from "@/components/agents/edges";
import type { NodeType } from "@/lib/api/types";

interface CanvasWorkspaceProps {
  readOnly?: boolean;
}

export function CanvasWorkspace({ readOnly }: CanvasWorkspaceProps = {}) {
  const reactFlowRef = useRef<ReactFlowInstance<AgentNode, AgentEdge> | null>(null);

  const nodes = useAgentCanvasStore((s) => s.nodes);
  const edges = useAgentCanvasStore((s) => s.edges);
  const onNodesChange = useAgentCanvasStore((s) => s.onNodesChange);
  const onEdgesChange = useAgentCanvasStore((s) => s.onEdgesChange);
  const onConnect = useAgentCanvasStore((s) => s.onConnect);
  const addNode = useAgentCanvasStore((s) => s.addNode);
  const selectNode = useAgentCanvasStore((s) => s.selectNode);
  const removeNode = useAgentCanvasStore((s) => s.removeNode);

  const onDragOver = useCallback((event: DragEvent) => {
    event.preventDefault();
    event.dataTransfer.dropEffect = "move";
  }, []);

  const onDrop = useCallback(
    (event: DragEvent) => {
      event.preventDefault();
      const type = event.dataTransfer.getData("application/agentnode-type") as NodeType;
      const label = event.dataTransfer.getData("application/agentnode-label");
      if (!type || !reactFlowRef.current) return;

      const position = reactFlowRef.current.screenToFlowPosition({
        x: event.clientX,
        y: event.clientY,
      });

      addNode(type, position, label || type);
    },
    [addNode]
  );

  const onNodeClick = useCallback(
    (_event: React.MouseEvent, node: AgentNode) => {
      selectNode(node.id);
    },
    [selectNode]
  );

  const onPaneClick = useCallback(() => {
    selectNode(null);
  }, [selectNode]);

  const removeEdge = useAgentCanvasStore((s) => s.removeEdge);

  const onKeyDown = useCallback(
    (event: React.KeyboardEvent) => {
      const target = event.target as HTMLElement;
      if (target.tagName === "INPUT" || target.tagName === "TEXTAREA") return;

      const { selectedNodeId, edges, undo, redo, pushUndo } = useAgentCanvasStore.getState();
      const isMod = event.metaKey || event.ctrlKey;

      if ((event.key === "Delete" || event.key === "Backspace") && selectedNodeId) {
        event.preventDefault();
        removeNode(selectedNodeId);
      }
      if ((event.key === "Delete" || event.key === "Backspace") && !selectedNodeId) {
        const selectedEdge = edges.find((e) => e.selected);
        if (selectedEdge) {
          event.preventDefault();
          removeEdge(selectedEdge.id);
        }
      }
      if (isMod && event.key === "z" && !event.shiftKey) {
        event.preventDefault();
        undo();
      }
      if (isMod && event.key === "z" && event.shiftKey) {
        event.preventDefault();
        redo();
      }
      if (isMod && event.key === "d" && selectedNodeId) {
        event.preventDefault();
        const node = useAgentCanvasStore.getState().nodes.find((n) => n.id === selectedNodeId);
        if (node) {
          pushUndo();
          addNode(
            node.type as NodeType,
            { x: node.position.x + 30, y: node.position.y + 30 },
            node.data.label
          );
        }
      }
    },
    [addNode, removeNode, removeEdge]
  );

  return (
    <div className="flex-1 h-full" onKeyDown={onKeyDown} tabIndex={0}>
      <ReactFlow
        nodes={nodes}
        edges={edges}
        onNodesChange={readOnly ? undefined : onNodesChange}
        onEdgesChange={readOnly ? undefined : onEdgesChange}
        onConnect={readOnly ? undefined : onConnect}
        onInit={(instance) => {
          reactFlowRef.current = instance;
        }}
        onDragOver={readOnly ? undefined : onDragOver}
        onDrop={readOnly ? undefined : onDrop}
        onNodeClick={readOnly ? undefined : onNodeClick}
        onPaneClick={onPaneClick}
        nodeTypes={nodeTypes}
        edgeTypes={edgeTypes}
        nodesDraggable={!readOnly}
        nodesConnectable={!readOnly}
        elementsSelectable={!readOnly}
        fitView
        snapToGrid
        snapGrid={[16, 16]}
        deleteKeyCode={null}
        proOptions={{ hideAttribution: true }}
      >
        <Background gap={16} size={1} />
        <Controls showInteractive={false} />
        <MiniMap
          nodeStrokeWidth={3}
          className="!bg-background"
          maskColor="rgba(0,0,0,0.1)"
        />
      </ReactFlow>
    </div>
  );
}
