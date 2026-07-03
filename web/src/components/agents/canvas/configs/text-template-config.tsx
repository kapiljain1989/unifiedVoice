"use client";

import { Label } from "@/components/ui/label";
import { Input } from "@/components/ui/input";
import { Textarea } from "@/components/ui/textarea";

interface Props {
  config: Record<string, unknown>;
  onChange: (config: Record<string, unknown>) => void;
}

export function TextTemplateConfig({ config, onChange }: Props) {
  const template = (config.template as string) ?? "";
  const outputVariable = (config.output_variable as string) ?? "";

  return (
    <div className="space-y-3">
      <div className="space-y-1">
        <Label className="text-xs">Template</Label>
        <Textarea
          value={template}
          onChange={(e) => onChange({ template: e.target.value })}
          placeholder={"Hello {{prospect_name}},\nWe are calling about {{interest}}..."}
          className="text-xs min-h-[100px] font-mono"
          rows={5}
        />
        <p className="text-[10px] text-muted-foreground">
          Use {"{{variable_name}}"} to insert session variables from upstream nodes.
        </p>
      </div>
      <div className="space-y-1">
        <Label className="text-xs">Output Variable</Label>
        <Input
          value={outputVariable}
          onChange={(e) => onChange({ output_variable: e.target.value })}
          placeholder="rendered_message"
          className="h-7 text-xs font-mono"
        />
        <p className="text-[10px] text-muted-foreground">
          Stores the rendered text as a session variable for downstream nodes.
        </p>
      </div>
    </div>
  );
}
