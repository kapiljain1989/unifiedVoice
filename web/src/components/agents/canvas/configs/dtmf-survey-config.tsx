"use client";

import { Plus, Trash2 } from "lucide-react";
import { Button } from "@/components/ui/button";
import { Input } from "@/components/ui/input";
import { Label } from "@/components/ui/label";
import { ConfigInput } from "./shared";

interface SurveyQuestion {
  prompt: string;
  key_map: string;
}

interface Props {
  config: Record<string, unknown>;
  onChange: (config: Record<string, unknown>) => void;
}

export function DTMFSurveyConfig({ config, onChange }: Props) {
  const questions = (config.questions as SurveyQuestion[] | undefined) ?? [
    { prompt: "", key_map: "1=Satisfied,2=Neutral,3=Dissatisfied" },
  ];

  const updateQuestion = (idx: number, partial: Partial<SurveyQuestion>) => {
    const updated = questions.map((q, i) => (i === idx ? { ...q, ...partial } : q));
    onChange({ questions: updated });
  };

  const addQuestion = () => {
    onChange({ questions: [...questions, { prompt: "", key_map: "" }] });
  };

  const removeQuestion = (idx: number) => {
    onChange({ questions: questions.filter((_, i) => i !== idx) });
  };

  return (
    <div className="space-y-3">
      <ConfigInput
        label="Intro Message"
        value={(config.intro_message as string) ?? ""}
        onChange={(v) => onChange({ intro_message: v })}
        placeholder="Thank you for taking our survey..."
      />

      <div className="space-y-1.5">
        <div className="flex items-center justify-between">
          <Label className="text-xs">Questions</Label>
          <Button variant="ghost" size="icon-xs" onClick={addQuestion}>
            <Plus className="h-3 w-3" />
          </Button>
        </div>
        <div className="space-y-2">
          {questions.map((q, i) => (
            <div key={i} className="rounded border p-2 space-y-1.5">
              <div className="flex items-center justify-between">
                <span className="text-[10px] font-medium text-muted-foreground">
                  Q{i + 1}
                </span>
                {questions.length > 1 && (
                  <Button
                    variant="ghost"
                    size="icon-xs"
                    onClick={() => removeQuestion(i)}
                  >
                    <Trash2 className="h-3 w-3 text-destructive" />
                  </Button>
                )}
              </div>
              <Input
                value={q.prompt}
                onChange={(e) => updateQuestion(i, { prompt: e.target.value })}
                placeholder="How would you rate your experience?"
                className="h-7 text-xs"
              />
              <Input
                value={q.key_map}
                onChange={(e) => updateQuestion(i, { key_map: e.target.value })}
                placeholder="1=Satisfied,2=Neutral,3=Dissatisfied"
                className="h-7 text-xs"
              />
              <p className="text-[10px] text-muted-foreground">
                Digit=Label pairs, comma-separated
              </p>
            </div>
          ))}
        </div>
      </div>

      <ConfigInput
        label="Timeout (s)"
        type="number"
        value={(config.timeout_s as number) ?? 10}
        onChange={(v) => onChange({ timeout_s: parseInt(v) || 10 })}
      />
      <ConfigInput
        label="Max Retries"
        type="number"
        value={(config.max_retries as number) ?? 1}
        onChange={(v) => onChange({ max_retries: parseInt(v) || 1 })}
      />
      <ConfigInput
        label="Output Variable"
        value={(config.output_variable as string) ?? "survey_results"}
        onChange={(v) => onChange({ output_variable: v })}
        placeholder="survey_results"
      />
    </div>
  );
}
