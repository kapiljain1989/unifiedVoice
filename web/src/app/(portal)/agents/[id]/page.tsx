"use client";

import { use, useEffect, useCallback, useState } from "react";
import Link from "next/link";
import { ArrowLeft, Loader2, FlaskConical, History, Clock, Activity, BarChart3 } from "lucide-react";
import { ReactFlowProvider } from "@xyflow/react";
import { TooltipProvider } from "@/components/ui/tooltip";
import { Button } from "@/components/ui/button";
import { Skeleton } from "@/components/ui/skeleton";
import { CanvasWorkspace } from "@/components/agents/canvas/canvas-workspace";
import { CanvasToolbar } from "@/components/agents/canvas/canvas-toolbar";
import { NodePalette } from "@/components/agents/canvas/node-palette";
import { NodeConfigPanel } from "@/components/agents/canvas/node-config-panel";
import { TestPanel } from "@/components/agents/test-panel/test-panel";
import { VersionHistoryPanel } from "@/components/agents/canvas/version-history-panel";
import { TraceLogPanel } from "@/components/agents/canvas/trace-log-panel";
import { RunCampaignPanel } from "@/components/agents/canvas/run-campaign-panel";
import { useAgent, useDeployAgent } from "@/hooks/use-agents";
import { useAgentVersions, useSaveVersion } from "@/hooks/use-agent-canvas";
import { useAgentCanvasStore } from "@/stores/agent-canvas-store";
import { useIsMobile } from "@/hooks/use-mobile";

export default function AgentCanvasPage({
  params,
}: {
  params: Promise<{ id: string }>;
}) {
  const { id: agentId } = use(params);
  const isMobile = useIsMobile();
  const [testPanelOpen, setTestPanelOpen] = useState(false);
  const [versionPanelOpen, setVersionPanelOpen] = useState(false);
  const [tracePanelOpen, setTracePanelOpen] = useState(false);
  const [campaignPanelOpen, setCampaignPanelOpen] = useState(false);
  const { data: agent, isLoading: agentLoading } = useAgent(agentId);
  const { data: versions } = useAgentVersions(agentId);
  const saveVersion = useSaveVersion(agentId);
  const deployAgent = useDeployAgent(agentId);

  const loadFromVersion = useAgentCanvasStore((s) => s.loadFromVersion);
  const serializeForSave = useAgentCanvasStore((s) => s.serializeForSave);
  const clearDirty = useAgentCanvasStore((s) => s.clearDirty);
  const setValidationErrors = useAgentCanvasStore((s) => s.setValidationErrors);

  useEffect(() => {
    if (versions && versions.length > 0) {
      const latest = versions[0];
      loadFromVersion(latest.graph_data);
      if (!latest.is_valid) {
        setValidationErrors(latest.validation_errors);
      }
    }
  }, [versions, loadFromVersion, setValidationErrors]);

  const handleSave = useCallback(() => {
    const graphData = serializeForSave();
    saveVersion.mutate(
      { graph_data: graphData },
      {
        onSuccess: (version) => {
          clearDirty();
          if (!version.is_valid) {
            setValidationErrors(version.validation_errors);
          } else {
            setValidationErrors([]);
          }
        },
      }
    );
  }, [serializeForSave, saveVersion, clearDirty, setValidationErrors]);

  const handleDeploy = useCallback(() => {
    if (!versions || versions.length === 0) return;
    const latest = versions[0];
    if (!latest.is_valid) return;
    deployAgent.mutate(latest.version);
  }, [versions, deployAgent]);

  useEffect(() => {
    const handler = (e: KeyboardEvent) => {
      if ((e.metaKey || e.ctrlKey) && e.key === "s") {
        e.preventDefault();
        handleSave();
      }
    };
    window.addEventListener("keydown", handler);
    return () => window.removeEventListener("keydown", handler);
  }, [handleSave]);

  if (agentLoading) {
    return (
      <div className="flex h-[calc(100vh-4rem)] items-center justify-center">
        <Loader2 className="h-6 w-6 animate-spin text-muted-foreground" />
      </div>
    );
  }

  if (!agent) {
    return (
      <div className="flex h-[calc(100vh-4rem)] flex-col items-center justify-center gap-4">
        <p className="text-muted-foreground">Agent not found</p>
        <Button variant="outline" nativeButton={false} render={<Link href="/agents" />}>
          <ArrowLeft className="mr-2 h-4 w-4" />
          Back to Agents
        </Button>
      </div>
    );
  }

  return (
    <TooltipProvider>
      <ReactFlowProvider>
        <div className="flex h-[calc(100vh-4rem)] flex-col -m-6">
          <div className="flex items-center justify-between border-b px-3 py-1.5">
            <Button
              variant="ghost"
              size="icon-xs"
              nativeButton={false}
              render={<Link href="/agents" />}
            >
              <ArrowLeft className="h-3.5 w-3.5" />
            </Button>
            <div className="flex items-center gap-1">
              <Button
                variant={versionPanelOpen ? "secondary" : "ghost"}
                size="sm"
                onClick={() => setVersionPanelOpen(!versionPanelOpen)}
              >
                <Clock className="mr-1.5 h-3.5 w-3.5" />
                Versions
              </Button>
              <Button
                variant={tracePanelOpen ? "secondary" : "ghost"}
                size="sm"
                onClick={() => setTracePanelOpen(!tracePanelOpen)}
              >
                <Activity className="mr-1.5 h-3.5 w-3.5" />
                Trace
              </Button>
              <Button
                variant="ghost"
                size="sm"
                nativeButton={false}
                render={<Link href={`/agents/${agentId}/sessions`} />}
              >
                <History className="mr-1.5 h-3.5 w-3.5" />
                Sessions
              </Button>
              <Button
                variant="ghost"
                size="sm"
                nativeButton={false}
                render={<Link href={`/agents/${agentId}/analytics`} />}
              >
                <BarChart3 className="mr-1.5 h-3.5 w-3.5" />
                Analytics
              </Button>
              <Button
                variant={testPanelOpen ? "secondary" : "ghost"}
                size="sm"
                onClick={() => setTestPanelOpen(!testPanelOpen)}
              >
                <FlaskConical className="mr-1.5 h-3.5 w-3.5" />
                Test
              </Button>
            </div>
          </div>
          {!isMobile && (
            <CanvasToolbar
              agentName={agent.name}
              onSave={handleSave}
              onDeploy={handleDeploy}
              onRunCampaign={() => setCampaignPanelOpen(!campaignPanelOpen)}
              isSaving={saveVersion.isPending}
              isDeploying={deployAgent.isPending}
              campaignPanelOpen={campaignPanelOpen}
            />
          )}
          <div className="flex flex-1 overflow-hidden">
            {!isMobile && <NodePalette />}
            <CanvasWorkspace readOnly={isMobile} />
            {!isMobile && <NodeConfigPanel />}
            {versionPanelOpen && !isMobile && (
              <VersionHistoryPanel
                agentId={agentId}
                onClose={() => setVersionPanelOpen(false)}
              />
            )}
            {tracePanelOpen && !isMobile && (
              <TraceLogPanel
                onClose={() => setTracePanelOpen(false)}
              />
            )}
            {testPanelOpen && !isMobile && (
              <TestPanel
                agentId={agentId}
                latestVersion={versions?.[0]?.version}
                onClose={() => setTestPanelOpen(false)}
              />
            )}
            {campaignPanelOpen && !isMobile && (
              <RunCampaignPanel
                agentId={agentId}
                isDeployed={agent.deployed_version != null}
                onClose={() => setCampaignPanelOpen(false)}
              />
            )}
          </div>
          {isMobile && (
            <div className="border-t bg-muted/50 px-3 py-2 text-center text-xs text-muted-foreground">
              Read-only view — use a desktop browser to edit
            </div>
          )}
        </div>
      </ReactFlowProvider>
    </TooltipProvider>
  );
}
