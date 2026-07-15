"use client";

import { use, useState } from "react";
import Link from "next/link";
import { ArrowLeft, History } from "lucide-react";
import { Button } from "@/components/ui/button";
import {
  Select,
  SelectContent,
  SelectItem,
  SelectTrigger,
  SelectValue,
} from "@/components/ui/select";
import { SessionList } from "@/components/agents/sessions/session-list";
import { useAgent } from "@/hooks/use-agents";
import { useAgentSessions } from "@/hooks/use-agent-sessions";
import type { SessionFilters, SessionStatus } from "@/lib/api/types";

export default function AgentSessionsPage({
  params,
}: {
  params: Promise<{ id: string }>;
}) {
  const { id: agentId } = use(params);
  const { data: agent } = useAgent(agentId);
  const [filters, setFilters] = useState<SessionFilters>({
    page: 1,
    page_size: 50,
    sort_by: "started_at",
    sort_order: "desc",
  });

  const { data, isLoading } = useAgentSessions(agentId, filters);

  const handleStatusFilter = (status: string | null) => {
    if (!status) return;
    setFilters((prev) => ({
      ...prev,
      status: status === "all" ? undefined : (status as SessionStatus),
      page: 1,
    }));
  };

  return (
    <div className="space-y-6">
      <div className="flex items-center gap-3">
        <Button
          variant="ghost"
          size="icon-sm"
          nativeButton={false}
          render={<Link href={`/agents/${agentId}`} />}
        >
          <ArrowLeft className="h-4 w-4" />
        </Button>
        <div>
          <h1 className="text-xl font-semibold flex items-center gap-2">
            <History className="h-5 w-5" />
            Sessions
          </h1>
          {agent && (
            <p className="text-sm text-muted-foreground">{agent.name}</p>
          )}
        </div>
      </div>

      <div className="flex items-center gap-3">
        <Select
          value={filters.status ?? "all"}
          onValueChange={handleStatusFilter}
        >
          <SelectTrigger className="w-36">
            <SelectValue />
          </SelectTrigger>
          <SelectContent>
            <SelectItem value="all">All Statuses</SelectItem>
            <SelectItem value="active">Active</SelectItem>
            <SelectItem value="ended">Ended</SelectItem>
            <SelectItem value="error">Error</SelectItem>
          </SelectContent>
        </Select>
        {data?.total != null && (
          <span className="text-xs text-muted-foreground">
            {data.total} session{data.total !== 1 ? "s" : ""}
          </span>
        )}
      </div>

      <SessionList sessions={data?.sessions} isLoading={isLoading} />
    </div>
  );
}
