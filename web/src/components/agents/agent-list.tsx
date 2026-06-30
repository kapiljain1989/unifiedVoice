"use client";

import { Bot } from "lucide-react";
import { Skeleton } from "@/components/ui/skeleton";
import { EmptyState } from "@/components/empty-state";
import { AgentCard } from "./agent-card";
import type { Agent } from "@/lib/api/types";

interface AgentListProps {
  agents: Agent[] | undefined;
  isLoading: boolean;
  onDeploy: (agentId: string) => void;
  onPause: (agentId: string) => void;
  onClone: (agentId: string) => void;
  onDelete: (agentId: string) => void;
}

export function AgentList({
  agents,
  isLoading,
  onDeploy,
  onPause,
  onClone,
  onDelete,
}: AgentListProps) {
  if (isLoading) {
    return (
      <div className="grid gap-4 sm:grid-cols-2 lg:grid-cols-3">
        {Array.from({ length: 6 }).map((_, i) => (
          <Skeleton key={i} className="h-40 w-full rounded-xl" />
        ))}
      </div>
    );
  }

  if (!agents?.length) {
    return (
      <EmptyState
        icon={Bot}
        title="No agents yet"
        description="Create your first voice agent to get started with the visual builder."
      />
    );
  }

  return (
    <div className="grid gap-4 sm:grid-cols-2 lg:grid-cols-3">
      {agents.map((agent) => (
        <AgentCard
          key={agent.agent_id}
          agent={agent}
          onDeploy={onDeploy}
          onPause={onPause}
          onClone={onClone}
          onDelete={onDelete}
        />
      ))}
    </div>
  );
}
