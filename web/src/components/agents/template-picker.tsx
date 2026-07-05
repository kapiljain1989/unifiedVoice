"use client";

import { cn } from "@/lib/utils";
import {
  Mic,
  BrainCircuit,
  BookOpen,
  ClipboardList,
  FileText,
  MessageSquareText,
  Megaphone,
  Phone,
} from "lucide-react";
import { useTemplates } from "@/hooks/use-agents";
import type { AgentTemplate } from "@/lib/api/types";

interface TemplatePickerProps {
  selectedId: string;
  onSelect: (templateId: string) => void;
}

const templateIcons: Record<string, React.ReactNode> = {
  blank: <FileText className="h-5 w-5" />,
  "simple-qa": <BrainCircuit className="h-5 w-5" />,
  "rag-support": <BookOpen className="h-5 w-5" />,
  "text-chatbot": <MessageSquareText className="h-5 w-5" />,
  "broadcast-campaign": <Megaphone className="h-5 w-5" />,
  "outbound-campaign": <ClipboardList className="h-5 w-5" />,
  "outbound-survey": <ClipboardList className="h-5 w-5" />,
  "ivr-system": <Phone className="h-5 w-5" />,
};

const fallbackIcon = <Mic className="h-5 w-5" />;

function getIcon(template: AgentTemplate): React.ReactNode {
  const slug = template.name
    .toLowerCase()
    .replace(/\s+/g, "-")
    .replace(/[^a-z0-9-]/g, "");
  return templateIcons[slug] ?? fallbackIcon;
}

export function TemplatePicker({ selectedId, onSelect }: TemplatePickerProps) {
  const { data: templates, isLoading } = useTemplates();

  if (isLoading || !templates || templates.length === 0) return null;

  return (
    <div className="grid grid-cols-2 gap-2">
      <button
        type="button"
        className={cn(
          "flex flex-col items-center gap-1.5 rounded-lg border-2 p-3 text-center transition-colors hover:bg-muted/50",
          !selectedId
            ? "border-primary bg-primary/5"
            : "border-muted"
        )}
        onClick={() => onSelect("")}
      >
        <FileText className="h-5 w-5 text-muted-foreground" />
        <span className="text-xs font-medium">Blank Canvas</span>
        <span className="text-[10px] text-muted-foreground">
          Start from scratch
        </span>
      </button>
      {templates.map((t) => (
        <button
          key={t.template_id}
          type="button"
          className={cn(
            "flex flex-col items-center gap-1.5 rounded-lg border-2 p-3 text-center transition-colors hover:bg-muted/50",
            selectedId === t.template_id
              ? "border-primary bg-primary/5"
              : "border-muted"
          )}
          onClick={() => onSelect(t.template_id)}
        >
          {getIcon(t)}
          <span className="text-xs font-medium">{t.name}</span>
          <span className="text-[10px] text-muted-foreground line-clamp-2">
            {t.description}
          </span>
        </button>
      ))}
    </div>
  );
}
