"use client";

import { useState } from "react";
import { useRouter } from "next/navigation";
import { Bot, Plus, Search } from "lucide-react";
import { Button } from "@/components/ui/button";
import { Input } from "@/components/ui/input";
import {
  Select,
  SelectContent,
  SelectItem,
  SelectTrigger,
  SelectValue,
} from "@/components/ui/select";
import { AgentList } from "@/components/agents/agent-list";
import { CreateAgentDialog } from "@/components/agents/create-agent-dialog";
import {
  useAgents,
  useCreateAgent,
  useDeleteAgent,
  useCloneAgent,
  usePauseAgent,
  useDeployAgent,
} from "@/hooks/use-agents";
import type { AgentFilters, AgentStatus } from "@/lib/api/types";

export default function AgentsPage() {
  const router = useRouter();
  const [createOpen, setCreateOpen] = useState(false);
  const [filters, setFilters] = useState<AgentFilters>({
    page: 1,
    page_size: 30,
    sort_by: "updated_at",
    sort_order: "desc",
  });
  const [searchInput, setSearchInput] = useState("");
  const [deployTarget, setDeployTarget] = useState<string | null>(null);
  const [pauseTarget, setPauseTarget] = useState<string | null>(null);

  const { data, isLoading } = useAgents(filters);
  const createAgent = useCreateAgent();
  const deleteAgent = useDeleteAgent();
  const cloneAgent = useCloneAgent();

  const deployAgentMut = useDeployAgent(deployTarget ?? "");
  const pauseAgentMut = usePauseAgent(pauseTarget ?? "");

  const handleSearch = () => {
    setFilters((prev) => ({
      ...prev,
      search: searchInput || undefined,
      page: 1,
    }));
  };

  const handleStatusFilter = (status: string | null) => {
    if (!status) return;
    setFilters((prev) => ({
      ...prev,
      status: status === "all" ? undefined : (status as AgentStatus),
      page: 1,
    }));
  };

  const handleCreate = (form: {
    name: string;
    description: string;
    template_id?: string;
  }) => {
    createAgent.mutate(form, {
      onSuccess: (agent) => {
        setCreateOpen(false);
        router.push(`/agents/${agent.agent_id}`);
      },
    });
  };

  const handleDeploy = (agentId: string) => {
    const agent = data?.agents.find((a) => a.agent_id === agentId);
    if (!agent?.deployed_version) return;
    setDeployTarget(agentId);
    deployAgentMut.mutate(agent.deployed_version);
  };

  const handlePause = (agentId: string) => {
    setPauseTarget(agentId);
    pauseAgentMut.mutate();
  };

  return (
    <div className="space-y-6">
      <div className="flex items-center justify-between">
        <div>
          <h1 className="text-2xl font-semibold tracking-tight flex items-center gap-2">
            <Bot className="h-6 w-6" />
            Agents
          </h1>
          <p className="text-sm text-muted-foreground mt-1">
            Build and manage your voice agents
          </p>
        </div>
        <Button onClick={() => setCreateOpen(true)}>
          <Plus className="mr-2 h-4 w-4" />
          New Agent
        </Button>
      </div>

      <div className="flex items-center gap-3">
        <div className="relative flex-1 max-w-sm">
          <Search className="absolute left-2.5 top-1/2 h-4 w-4 -translate-y-1/2 text-muted-foreground" />
          <Input
            placeholder="Search agents..."
            value={searchInput}
            onChange={(e) => setSearchInput(e.target.value)}
            onKeyDown={(e) => e.key === "Enter" && handleSearch()}
            className="pl-8"
          />
        </div>
        <Select
          value={filters.status ?? "all"}
          onValueChange={handleStatusFilter}
        >
          <SelectTrigger className="w-36">
            <SelectValue />
          </SelectTrigger>
          <SelectContent>
            <SelectItem value="all">All Statuses</SelectItem>
            <SelectItem value="draft">Draft</SelectItem>
            <SelectItem value="deployed">Deployed</SelectItem>
            <SelectItem value="paused">Paused</SelectItem>
            <SelectItem value="archived">Archived</SelectItem>
          </SelectContent>
        </Select>
      </div>

      <AgentList
        agents={data?.agents}
        isLoading={isLoading}
        onDeploy={handleDeploy}
        onPause={handlePause}
        onClone={(id) => cloneAgent.mutate(id)}
        onDelete={(id) => deleteAgent.mutate(id)}
      />

      <CreateAgentDialog
        open={createOpen}
        onOpenChange={setCreateOpen}
        onSubmit={handleCreate}
        isPending={createAgent.isPending}
      />
    </div>
  );
}
