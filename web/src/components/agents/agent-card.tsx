"use client";

import { useRouter } from "next/navigation";
import {
  Bot,
  MoreVertical,
  Play,
  Pause,
  Copy,
  Trash2,
  Rocket,
} from "lucide-react";
import { Card, CardContent, CardHeader } from "@/components/ui/card";
import { Badge } from "@/components/ui/badge";
import { Button } from "@/components/ui/button";
import {
  DropdownMenu,
  DropdownMenuContent,
  DropdownMenuItem,
  DropdownMenuSeparator,
  DropdownMenuTrigger,
} from "@/components/ui/dropdown-menu";
import type { Agent, AgentStatus } from "@/lib/api/types";

function statusVariant(
  status: AgentStatus
): "default" | "secondary" | "destructive" | "outline" {
  switch (status) {
    case "deployed":
      return "default";
    case "draft":
      return "secondary";
    case "paused":
      return "outline";
    case "archived":
      return "destructive";
    default:
      return "outline";
  }
}

interface AgentCardProps {
  agent: Agent;
  onDeploy?: (agentId: string) => void;
  onPause?: (agentId: string) => void;
  onClone?: (agentId: string) => void;
  onDelete?: (agentId: string) => void;
}

export function AgentCard({
  agent,
  onDeploy,
  onPause,
  onClone,
  onDelete,
}: AgentCardProps) {
  const router = useRouter();

  return (
    <Card
      className="cursor-pointer transition-shadow hover:shadow-md"
      onClick={() => router.push(`/agents/${agent.agent_id}`)}
    >
      <CardHeader className="flex flex-row items-start justify-between space-y-0 pb-2">
        <div className="flex items-center gap-2">
          <div className="flex h-8 w-8 items-center justify-center rounded-md bg-primary/10">
            <Bot className="h-4 w-4 text-primary" />
          </div>
          <div className="min-w-0">
            <h3 className="text-sm font-medium truncate">{agent.name}</h3>
          </div>
        </div>
        <div className="flex items-center gap-1" onClick={(e) => e.stopPropagation()}>
          <Badge variant={statusVariant(agent.status)}>{agent.status}</Badge>
          <DropdownMenu>
            <DropdownMenuTrigger
              render={<Button variant="ghost" size="icon-xs" />}
            >
              <MoreVertical className="h-3.5 w-3.5" />
            </DropdownMenuTrigger>
            <DropdownMenuContent align="end">
              {agent.status === "draft" && agent.deployed_version && (
                <DropdownMenuItem onClick={() => onDeploy?.(agent.agent_id)}>
                  <Rocket className="mr-2 h-3.5 w-3.5" />
                  Deploy
                </DropdownMenuItem>
              )}
              {agent.status === "deployed" && (
                <DropdownMenuItem onClick={() => onPause?.(agent.agent_id)}>
                  <Pause className="mr-2 h-3.5 w-3.5" />
                  Pause
                </DropdownMenuItem>
              )}
              {agent.status === "paused" && (
                <DropdownMenuItem onClick={() => onDeploy?.(agent.agent_id)}>
                  <Play className="mr-2 h-3.5 w-3.5" />
                  Resume
                </DropdownMenuItem>
              )}
              <DropdownMenuItem onClick={() => onClone?.(agent.agent_id)}>
                <Copy className="mr-2 h-3.5 w-3.5" />
                Clone
              </DropdownMenuItem>
              <DropdownMenuSeparator />
              <DropdownMenuItem onClick={() => onDelete?.(agent.agent_id)}>
                <Trash2 className="mr-2 h-3.5 w-3.5" />
                Delete
              </DropdownMenuItem>
            </DropdownMenuContent>
          </DropdownMenu>
        </div>
      </CardHeader>
      <CardContent>
        {agent.description && (
          <p className="text-xs text-muted-foreground line-clamp-2 mb-3">
            {agent.description}
          </p>
        )}
        <div className="flex items-center gap-3 text-xs text-muted-foreground">
          {agent.deployed_version && (
            <span>v{agent.deployed_version}</span>
          )}
          {agent.tags?.length > 0 && (
            <div className="flex gap-1">
              {agent.tags.slice(0, 2).map((tag) => (
                <span
                  key={tag}
                  className="rounded bg-muted px-1.5 py-0.5 text-[10px]"
                >
                  {tag}
                </span>
              ))}
              {agent.tags.length > 2 && (
                <span className="text-[10px]">+{agent.tags.length - 2}</span>
              )}
            </div>
          )}
          <span className="ml-auto">
            {new Date(agent.updated_at).toLocaleDateString()}
          </span>
        </div>
      </CardContent>
    </Card>
  );
}
