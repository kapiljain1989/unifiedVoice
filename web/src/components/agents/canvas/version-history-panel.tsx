"use client";

import { useState } from "react";
import {
  Clock,
  RotateCcw,
  ChevronDown,
  ChevronRight,
  Check,
  X,
  Loader2,
} from "lucide-react";
import { Button } from "@/components/ui/button";
import { Badge } from "@/components/ui/badge";
import { ScrollArea } from "@/components/ui/scroll-area";
import { useAgentVersions, useRollbackVersion } from "@/hooks/use-agent-canvas";
import { useAgentCanvasStore } from "@/stores/agent-canvas-store";
import type { AgentVersion } from "@/lib/api/types";

interface VersionHistoryPanelProps {
  agentId: string;
  onClose: () => void;
}

export function VersionHistoryPanel({
  agentId,
  onClose,
}: VersionHistoryPanelProps) {
  const { data: versions, isLoading } = useAgentVersions(agentId);
  const rollback = useRollbackVersion(agentId);
  const loadFromVersion = useAgentCanvasStore((s) => s.loadFromVersion);
  const setValidationErrors = useAgentCanvasStore(
    (s) => s.setValidationErrors
  );
  const [expandedVersion, setExpandedVersion] = useState<number | null>(null);
  const [confirmRollback, setConfirmRollback] = useState<number | null>(null);

  const handleLoadVersion = (version: AgentVersion) => {
    loadFromVersion(version.graph_data);
    if (!version.is_valid) {
      setValidationErrors(version.validation_errors);
    } else {
      setValidationErrors([]);
    }
  };

  const handleRollback = (version: number) => {
    rollback.mutate(version, {
      onSuccess: () => setConfirmRollback(null),
    });
  };

  const formatDate = (dateStr: string) => {
    const d = new Date(dateStr);
    return d.toLocaleString(undefined, {
      month: "short",
      day: "numeric",
      hour: "2-digit",
      minute: "2-digit",
    });
  };

  return (
    <div className="w-72 border-l bg-background flex flex-col">
      <div className="flex items-center justify-between border-b px-3 py-2">
        <div className="flex items-center gap-1.5">
          <Clock className="h-3.5 w-3.5 text-muted-foreground" />
          <span className="text-xs font-medium">Version History</span>
        </div>
        <Button variant="ghost" size="icon-xs" onClick={onClose}>
          <X className="h-3.5 w-3.5" />
        </Button>
      </div>
      <ScrollArea className="flex-1">
        {isLoading ? (
          <div className="flex items-center justify-center py-8">
            <Loader2 className="h-4 w-4 animate-spin text-muted-foreground" />
          </div>
        ) : !versions || versions.length === 0 ? (
          <div className="px-3 py-8 text-center text-xs text-muted-foreground">
            No versions saved yet
          </div>
        ) : (
          <div className="p-2 space-y-1">
            {versions.map((v, idx) => (
              <div
                key={v.version_id}
                className="rounded-md border bg-card text-card-foreground"
              >
                <button
                  className="flex w-full items-center gap-2 px-2.5 py-2 text-left hover:bg-muted/50"
                  onClick={() =>
                    setExpandedVersion(
                      expandedVersion === v.version ? null : v.version
                    )
                  }
                >
                  {expandedVersion === v.version ? (
                    <ChevronDown className="h-3 w-3 shrink-0 text-muted-foreground" />
                  ) : (
                    <ChevronRight className="h-3 w-3 shrink-0 text-muted-foreground" />
                  )}
                  <div className="flex-1 min-w-0">
                    <div className="flex items-center gap-1.5">
                      <span className="text-xs font-medium">v{v.version}</span>
                      {idx === 0 && (
                        <Badge
                          variant="outline"
                          className="text-[9px] px-1 py-0"
                        >
                          Latest
                        </Badge>
                      )}
                      {v.is_valid ? (
                        <Check className="h-3 w-3 text-green-600" />
                      ) : (
                        <X className="h-3 w-3 text-destructive" />
                      )}
                    </div>
                    <div className="text-[10px] text-muted-foreground">
                      {formatDate(v.created_at)}
                    </div>
                  </div>
                </button>

                {expandedVersion === v.version && (
                  <div className="border-t px-2.5 py-2 space-y-2">
                    <div className="text-[10px] text-muted-foreground space-y-0.5">
                      <div>
                        {v.node_count} nodes, {v.edge_count} edges
                      </div>
                      {v.change_summary && <div>{v.change_summary}</div>}
                      {!v.is_valid && v.validation_errors.length > 0 && (
                        <div className="text-destructive">
                          {v.validation_errors.length} validation error
                          {v.validation_errors.length > 1 ? "s" : ""}
                        </div>
                      )}
                    </div>
                    <div className="flex gap-1">
                      <Button
                        variant="outline"
                        size="sm"
                        className="h-6 text-[10px] flex-1"
                        onClick={() => handleLoadVersion(v)}
                      >
                        Load
                      </Button>
                      {idx > 0 && (
                        <>
                          {confirmRollback === v.version ? (
                            <Button
                              variant="destructive"
                              size="sm"
                              className="h-6 text-[10px] flex-1"
                              onClick={() => handleRollback(v.version)}
                              disabled={rollback.isPending}
                            >
                              {rollback.isPending ? (
                                <Loader2 className="h-3 w-3 animate-spin" />
                              ) : (
                                "Confirm"
                              )}
                            </Button>
                          ) : (
                            <Button
                              variant="ghost"
                              size="sm"
                              className="h-6 text-[10px] flex-1"
                              onClick={() =>
                                setConfirmRollback(v.version)
                              }
                            >
                              <RotateCcw className="mr-1 h-3 w-3" />
                              Rollback
                            </Button>
                          )}
                        </>
                      )}
                    </div>
                  </div>
                )}
              </div>
            ))}
          </div>
        )}
      </ScrollArea>
    </div>
  );
}
