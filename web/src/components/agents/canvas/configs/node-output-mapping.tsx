"use client";

import { useRAGFlowDatasetFields } from "@/hooks/use-ragflow";
import { OutputMappingEditor } from "./output-mapping-editor";

interface Props {
  nodeType: string;
  config: Record<string, unknown>;
  mapping: Record<string, string>;
  onChange: (mapping: Record<string, string>) => void;
}

export function NodeOutputMapping({ nodeType, config, mapping, onChange }: Props) {
  const credentialId = (config.credential_id as string) ?? "";
  const datasetId = (config.dataset_id as string) ?? "";

  const isRagflow = nodeType === "ragflow";
  const { data: fields, isLoading } = useRAGFlowDatasetFields(
    isRagflow ? credentialId : "",
    isRagflow ? datasetId : "",
  );

  return (
    <OutputMappingEditor
      mapping={mapping}
      onChange={onChange}
      availableFields={fields}
      fieldsLoading={isLoading && isRagflow && !!credentialId && !!datasetId}
    />
  );
}
