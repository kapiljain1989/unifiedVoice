"use client";

import {
  Save,
  Rocket,
  Undo2,
  Redo2,
  ZoomIn,
  ZoomOut,
  Maximize2,
  Loader2,
  CheckCircle,
  AlertTriangle,
  Phone,
} from "lucide-react";
import { useReactFlow } from "@xyflow/react";
import { Button } from "@/components/ui/button";
import { Badge } from "@/components/ui/badge";
import {
  Tooltip,
  TooltipContent,
  TooltipTrigger,
} from "@/components/ui/tooltip";
import { useAgentCanvasStore } from "@/stores/agent-canvas-store";

interface CanvasToolbarProps {
  agentName: string;
  onSave: () => void;
  onDeploy: () => void;
  onRunCampaign?: () => void;
  isSaving?: boolean;
  isDeploying?: boolean;
  campaignPanelOpen?: boolean;
}

export function CanvasToolbar({
  agentName,
  onSave,
  onDeploy,
  onRunCampaign,
  isSaving,
  isDeploying,
  campaignPanelOpen,
}: CanvasToolbarProps) {
  const { zoomIn, zoomOut, fitView } = useReactFlow();
  const isDirty = useAgentCanvasStore((s) => s.isDirty);
  const validationErrors = useAgentCanvasStore((s) => s.validationErrors);
  const undoStack = useAgentCanvasStore((s) => s.undoStack);
  const redoStack = useAgentCanvasStore((s) => s.redoStack);
  const undo = useAgentCanvasStore((s) => s.undo);
  const redo = useAgentCanvasStore((s) => s.redo);

  return (
    <div className="flex items-center justify-between border-b bg-background px-3 py-1.5">
      <div className="flex items-center gap-2">
        <span className="text-sm font-medium">{agentName}</span>
        {isDirty && (
          <Badge variant="outline" className="text-[10px]">
            Unsaved
          </Badge>
        )}
        {validationErrors.length > 0 && (
          <Tooltip>
            <TooltipTrigger>
              <Badge variant="destructive" className="text-[10px] gap-1">
                <AlertTriangle className="h-3 w-3" />
                {validationErrors.length}
              </Badge>
            </TooltipTrigger>
            <TooltipContent>
              <ul className="text-xs space-y-1">
                {validationErrors.map((e, i) => (
                  <li key={i}>{e.message}</li>
                ))}
              </ul>
            </TooltipContent>
          </Tooltip>
        )}
        {!isDirty && validationErrors.length === 0 && (
          <CheckCircle className="h-3.5 w-3.5 text-green-600" />
        )}
      </div>

      <div className="flex items-center gap-1">
        <Tooltip>
          <TooltipTrigger
            render={
              <Button
                variant="ghost"
                size="icon-xs"
                onClick={undo}
                disabled={undoStack.length === 0}
              />
            }
          >
            <Undo2 className="h-3.5 w-3.5" />
          </TooltipTrigger>
          <TooltipContent>Undo</TooltipContent>
        </Tooltip>

        <Tooltip>
          <TooltipTrigger
            render={
              <Button
                variant="ghost"
                size="icon-xs"
                onClick={redo}
                disabled={redoStack.length === 0}
              />
            }
          >
            <Redo2 className="h-3.5 w-3.5" />
          </TooltipTrigger>
          <TooltipContent>Redo</TooltipContent>
        </Tooltip>

        <div className="mx-1 h-4 w-px bg-border" />

        <Tooltip>
          <TooltipTrigger
            render={
              <Button
                variant="ghost"
                size="icon-xs"
                onClick={() => zoomIn()}
              />
            }
          >
            <ZoomIn className="h-3.5 w-3.5" />
          </TooltipTrigger>
          <TooltipContent>Zoom In</TooltipContent>
        </Tooltip>

        <Tooltip>
          <TooltipTrigger
            render={
              <Button
                variant="ghost"
                size="icon-xs"
                onClick={() => zoomOut()}
              />
            }
          >
            <ZoomOut className="h-3.5 w-3.5" />
          </TooltipTrigger>
          <TooltipContent>Zoom Out</TooltipContent>
        </Tooltip>

        <Tooltip>
          <TooltipTrigger
            render={
              <Button
                variant="ghost"
                size="icon-xs"
                onClick={() => fitView({ padding: 0.2 })}
              />
            }
          >
            <Maximize2 className="h-3.5 w-3.5" />
          </TooltipTrigger>
          <TooltipContent>Fit View</TooltipContent>
        </Tooltip>

        <div className="mx-1 h-4 w-px bg-border" />

        <Button
          variant="outline"
          size="sm"
          onClick={onSave}
          disabled={isSaving || !isDirty}
        >
          {isSaving ? (
            <Loader2 className="mr-1.5 h-3.5 w-3.5 animate-spin" />
          ) : (
            <Save className="mr-1.5 h-3.5 w-3.5" />
          )}
          Save
        </Button>

        <Button size="sm" onClick={onDeploy} disabled={isDeploying || isDirty}>
          {isDeploying ? (
            <Loader2 className="mr-1.5 h-3.5 w-3.5 animate-spin" />
          ) : (
            <Rocket className="mr-1.5 h-3.5 w-3.5" />
          )}
          Deploy
        </Button>

        {onRunCampaign && (
          <>
            <div className="mx-1 h-4 w-px bg-border" />
            <Button
              size="sm"
              variant={campaignPanelOpen ? "secondary" : "outline"}
              onClick={onRunCampaign}
            >
              <Phone className="mr-1.5 h-3.5 w-3.5" />
              Campaign
            </Button>
          </>
        )}
      </div>
    </div>
  );
}
