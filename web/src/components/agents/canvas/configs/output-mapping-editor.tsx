"use client";

import { useState, useEffect } from "react";
import { Plus, X } from "lucide-react";
import { Input } from "@/components/ui/input";
import { Label } from "@/components/ui/label";
import { Button } from "@/components/ui/button";
import {
  Select,
  SelectContent,
  SelectItem,
  SelectTrigger,
  SelectValue,
} from "@/components/ui/select";

interface MappingRow {
  field: string;
  variable: string;
}

interface Props {
  mapping: Record<string, string>;
  onChange: (mapping: Record<string, string>) => void;
  availableFields?: string[];
  fieldsLoading?: boolean;
}

function toRows(mapping: Record<string, string>): MappingRow[] {
  return Object.entries(mapping).map(([field, variable]) => ({ field, variable }));
}

function toRecord(rows: MappingRow[]): Record<string, string> {
  const rec: Record<string, string> = {};
  for (const r of rows) {
    if (r.field) rec[r.field] = r.variable;
  }
  return rec;
}

export function OutputMappingEditor({ mapping, onChange, availableFields, fieldsLoading }: Props) {
  const [rows, setRows] = useState<MappingRow[]>(() => toRows(mapping));

  useEffect(() => {
    setRows(toRows(mapping));
  }, [mapping]);

  const sync = (next: MappingRow[]) => {
    setRows(next);
    onChange(toRecord(next));
  };

  const handleAdd = () => {
    setRows([...rows, { field: "", variable: "" }]);
  };

  const handleRemove = (idx: number) => {
    const next = rows.filter((_, i) => i !== idx);
    sync(next);
  };

  const handleFieldChange = (idx: number, value: string) => {
    const next = rows.map((r, i) => (i === idx ? { ...r, field: value } : r));
    sync(next);
  };

  const handleVariableChange = (idx: number, value: string) => {
    const next = rows.map((r, i) => (i === idx ? { ...r, variable: value } : r));
    sync(next);
  };

  const usedFields = new Set(rows.map((r) => r.field).filter(Boolean));

  return (
    <div className="space-y-2 rounded-md border p-2 bg-muted/30">
      <div className="flex items-center justify-between">
        <Label className="text-[10px] font-semibold text-muted-foreground uppercase tracking-wider">
          Output Variables
        </Label>
        <Button
          variant="ghost"
          size="icon-xs"
          onClick={handleAdd}
          className="h-5 w-5"
        >
          <Plus className="h-3 w-3" />
        </Button>
      </div>
      {rows.length === 0 && (
        <p className="text-[10px] text-muted-foreground">
          {fieldsLoading
            ? "Loading fields..."
            : availableFields && availableFields.length > 0
              ? "Map output fields to session variables."
              : "Map output fields to session variables for downstream nodes."}
        </p>
      )}
      {rows.map((row, idx) => (
        <div key={idx} className="flex items-center gap-1">
          {availableFields && availableFields.length > 0 ? (
            <Select
              value={row.field || undefined}
              onValueChange={(v) => handleFieldChange(idx, v ?? "")}
            >
              <SelectTrigger className="h-6 text-[10px] flex-1">
                <SelectValue placeholder="field" />
              </SelectTrigger>
              <SelectContent>
                {availableFields
                  .filter((f) => !usedFields.has(f) || f === row.field)
                  .map((f) => (
                    <SelectItem key={f} value={f}>
                      {f}
                    </SelectItem>
                  ))}
              </SelectContent>
            </Select>
          ) : (
            <Input
              value={row.field}
              onChange={(e) => handleFieldChange(idx, e.target.value)}
              placeholder="field"
              className="h-6 text-[10px] flex-1"
            />
          )}
          <span className="text-[10px] text-muted-foreground shrink-0">&rarr;</span>
          <Input
            value={row.variable}
            onChange={(e) => handleVariableChange(idx, e.target.value)}
            placeholder="variable"
            className="h-6 text-[10px] flex-1"
          />
          <Button
            variant="ghost"
            size="icon-xs"
            onClick={() => handleRemove(idx)}
            className="h-5 w-5 shrink-0"
          >
            <X className="h-3 w-3" />
          </Button>
        </div>
      ))}
    </div>
  );
}
