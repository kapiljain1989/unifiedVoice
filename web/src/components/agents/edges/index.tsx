"use client";

import { useState, useCallback } from "react";
import {
  BaseEdge,
  EdgeLabelRenderer,
  getSmoothStepPath,
  useReactFlow,
  type EdgeProps,
} from "@xyflow/react";
import { X } from "lucide-react";
import { useAgentCanvasStore } from "@/stores/agent-canvas-store";

function EdgeDeleteButton({
  id,
  labelX,
  labelY,
  visible,
}: {
  id: string;
  labelX: number;
  labelY: number;
  visible: boolean;
}) {
  const removeEdge = useAgentCanvasStore((s) => s.removeEdge);
  if (!visible) return null;

  return (
    <EdgeLabelRenderer>
      <button
        className="nodrag nopan absolute flex h-5 w-5 items-center justify-center rounded-full bg-red-500 text-white shadow-md hover:bg-red-600 hover:scale-110 transition-transform"
        style={{
          transform: `translate(-50%, -50%) translate(${labelX}px,${labelY}px)`,
          pointerEvents: "all",
        }}
        onClick={(e) => {
          e.stopPropagation();
          removeEdge(id);
        }}
      >
        <X className="h-3 w-3" />
      </button>
    </EdgeLabelRenderer>
  );
}

function useEdgeInteraction(id: string) {
  const [hovered, setHovered] = useState(false);
  const { setEdges } = useReactFlow();

  const onClick = useCallback(
    (e: React.MouseEvent) => {
      e.stopPropagation();
      setEdges((eds) =>
        eds.map((edge) => ({
          ...edge,
          selected: edge.id === id,
        }))
      );
    },
    [id, setEdges]
  );

  return { hovered, setHovered, onClick };
}

export function AudioEdge(props: EdgeProps) {
  const { hovered, setHovered, onClick } = useEdgeInteraction(props.id);
  const [edgePath, labelX, labelY] = getSmoothStepPath({
    sourceX: props.sourceX,
    sourceY: props.sourceY,
    targetX: props.targetX,
    targetY: props.targetY,
    sourcePosition: props.sourcePosition,
    targetPosition: props.targetPosition,
  });

  return (
    <>
      <path
        d={edgePath}
        fill="none"
        stroke="transparent"
        strokeWidth={20}
        style={{ cursor: "pointer" }}
        onMouseEnter={() => setHovered(true)}
        onMouseLeave={() => setHovered(false)}
        onClick={onClick}
      />
      <BaseEdge
        id={props.id}
        path={edgePath}
        style={{ stroke: "#3b82f6", strokeWidth: 2.5, pointerEvents: "none" }}
        className="animate-pulse"
      />
      <EdgeDeleteButton id={props.id} labelX={labelX} labelY={labelY} visible={hovered || !!props.selected} />
    </>
  );
}

export function TextEdge(props: EdgeProps) {
  const { hovered, setHovered, onClick } = useEdgeInteraction(props.id);
  const [edgePath, labelX, labelY] = getSmoothStepPath({
    sourceX: props.sourceX,
    sourceY: props.sourceY,
    targetX: props.targetX,
    targetY: props.targetY,
    sourcePosition: props.sourcePosition,
    targetPosition: props.targetPosition,
  });

  return (
    <>
      <path
        d={edgePath}
        fill="none"
        stroke="transparent"
        strokeWidth={20}
        style={{ cursor: "pointer" }}
        onMouseEnter={() => setHovered(true)}
        onMouseLeave={() => setHovered(false)}
        onClick={onClick}
      />
      <BaseEdge
        id={props.id}
        path={edgePath}
        style={{
          stroke: "#9ca3af",
          strokeWidth: 1.5,
          strokeDasharray: "4 4",
          pointerEvents: "none",
        }}
      />
      <EdgeDeleteButton id={props.id} labelX={labelX} labelY={labelY} visible={hovered || !!props.selected} />
    </>
  );
}

export function ToolEdge(props: EdgeProps) {
  const { hovered, setHovered, onClick } = useEdgeInteraction(props.id);
  const [edgePath, labelX, labelY] = getSmoothStepPath({
    sourceX: props.sourceX,
    sourceY: props.sourceY,
    targetX: props.targetX,
    targetY: props.targetY,
    sourcePosition: props.sourcePosition,
    targetPosition: props.targetPosition,
  });

  return (
    <>
      <path
        d={edgePath}
        fill="none"
        stroke="transparent"
        strokeWidth={20}
        style={{ cursor: "pointer" }}
        onMouseEnter={() => setHovered(true)}
        onMouseLeave={() => setHovered(false)}
        onClick={onClick}
      />
      <BaseEdge
        id={props.id}
        path={edgePath}
        style={{
          stroke: "#f97316",
          strokeWidth: 2,
          strokeDasharray: "6 3",
          pointerEvents: "none",
        }}
      />
      <EdgeDeleteButton id={props.id} labelX={labelX} labelY={labelY} visible={hovered || !!props.selected} />
    </>
  );
}

export const edgeTypes = {
  audio: AudioEdge,
  text: TextEdge,
  tool: ToolEdge,
};
