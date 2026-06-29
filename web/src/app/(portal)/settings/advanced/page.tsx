"use client";

import { useState, useEffect, useCallback } from "react";
import { Card, CardContent, CardHeader, CardTitle, CardDescription } from "@/components/ui/card";
import { Label } from "@/components/ui/label";
import { Switch } from "@/components/ui/switch";
import { Button } from "@/components/ui/button";
import { Textarea } from "@/components/ui/textarea";
import { Skeleton } from "@/components/ui/skeleton";
import { Select, SelectContent, SelectItem, SelectTrigger, SelectValue } from "@/components/ui/select";
import { useConfigs, useUpdateConfig } from "@/hooks/use-admin";

type ConfigMap = Record<string, string>;

function configsToMap(configs: { key: string; value: string }[] | undefined): ConfigMap {
  const map: ConfigMap = {};
  if (configs) {
    for (const c of configs) {
      map[c.key] = c.value;
    }
  }
  return map;
}

export default function AdvancedSettingsPage() {
  const { data: configs, isLoading } = useConfigs();
  const updateConfig = useUpdateConfig();

  const [sttProvider, setSttProvider] = useState("whisper");
  const [sttModel, setSttModel] = useState("base");
  const [sttLanguage, setSttLanguage] = useState("auto");
  const [enableDiarization, setEnableDiarization] = useState(true);
  const [enableTranslation, setEnableTranslation] = useState(false);
  const [enableEnrichment, setEnableEnrichment] = useState(true);
  const [enableTts, setEnableTts] = useState(false);
  const [customVocabulary, setCustomVocabulary] = useState("");
  const [dirty, setDirty] = useState(false);

  useEffect(() => {
    if (!configs) return;
    const map = configsToMap(configs);
    if (map["stt.provider"]) setSttProvider(map["stt.provider"]);
    if (map["stt.model"]) setSttModel(map["stt.model"]);
    if (map["stt.language"]) setSttLanguage(map["stt.language"]);
    if (map["pipeline.enable_diarization"] !== undefined) setEnableDiarization(map["pipeline.enable_diarization"] === "true");
    if (map["pipeline.enable_translation"] !== undefined) setEnableTranslation(map["pipeline.enable_translation"] === "true");
    if (map["pipeline.enable_enrichment"] !== undefined) setEnableEnrichment(map["pipeline.enable_enrichment"] === "true");
    if (map["pipeline.enable_tts"] !== undefined) setEnableTts(map["pipeline.enable_tts"] === "true");
    if (map["stt.custom_vocabulary"]) setCustomVocabulary(map["stt.custom_vocabulary"]);
  }, [configs]);

  const saveConfig = useCallback(
    (key: string, value: string) => {
      updateConfig.mutate({ key, req: { value } });
    },
    [updateConfig]
  );

  const handleSave = () => {
    saveConfig("stt.provider", sttProvider);
    saveConfig("stt.model", sttModel);
    saveConfig("stt.language", sttLanguage);
    saveConfig("pipeline.enable_diarization", String(enableDiarization));
    saveConfig("pipeline.enable_translation", String(enableTranslation));
    saveConfig("pipeline.enable_enrichment", String(enableEnrichment));
    saveConfig("pipeline.enable_tts", String(enableTts));
    saveConfig("stt.custom_vocabulary", customVocabulary);
    setDirty(false);
  };

  const markDirty = () => setDirty(true);

  if (isLoading) {
    return (
      <div className="space-y-4">
        <Skeleton className="h-48 w-full" />
        <Skeleton className="h-48 w-full" />
        <Skeleton className="h-32 w-full" />
      </div>
    );
  }

  return (
    <div className="space-y-6 max-w-2xl">
      <Card>
        <CardHeader>
          <CardTitle>STT Configuration</CardTitle>
          <CardDescription>Configure the speech-to-text engine used for transcription.</CardDescription>
        </CardHeader>
        <CardContent className="space-y-4">
          <div className="space-y-2">
            <Label>Provider</Label>
            <Select
              value={sttProvider}
              onValueChange={(v) => { if (v) { setSttProvider(v); markDirty(); } }}
            >
              <SelectTrigger className="w-full">
                <SelectValue />
              </SelectTrigger>
              <SelectContent>
                <SelectItem value="whisper">Whisper (Local)</SelectItem>
                <SelectItem value="google">Google Cloud STT</SelectItem>
                <SelectItem value="azure">Azure Speech</SelectItem>
              </SelectContent>
            </Select>
          </div>

          <div className="space-y-2">
            <Label>Model</Label>
            <Select
              value={sttModel}
              onValueChange={(v) => { if (v) { setSttModel(v); markDirty(); } }}
            >
              <SelectTrigger className="w-full">
                <SelectValue />
              </SelectTrigger>
              <SelectContent>
                <SelectItem value="tiny">Tiny</SelectItem>
                <SelectItem value="base">Base</SelectItem>
                <SelectItem value="small">Small</SelectItem>
                <SelectItem value="medium">Medium</SelectItem>
                <SelectItem value="large-v3">Large v3</SelectItem>
              </SelectContent>
            </Select>
          </div>

          <div className="space-y-2">
            <Label>Language</Label>
            <Select
              value={sttLanguage}
              onValueChange={(v) => { if (v) { setSttLanguage(v); markDirty(); } }}
            >
              <SelectTrigger className="w-full">
                <SelectValue />
              </SelectTrigger>
              <SelectContent>
                <SelectItem value="auto">Auto-detect</SelectItem>
                <SelectItem value="en">English</SelectItem>
                <SelectItem value="es">Spanish</SelectItem>
                <SelectItem value="fr">French</SelectItem>
                <SelectItem value="de">German</SelectItem>
                <SelectItem value="zh">Chinese</SelectItem>
                <SelectItem value="ja">Japanese</SelectItem>
                <SelectItem value="hi">Hindi</SelectItem>
              </SelectContent>
            </Select>
          </div>
        </CardContent>
      </Card>

      <Card>
        <CardHeader>
          <CardTitle>Pipeline Configuration</CardTitle>
          <CardDescription>Enable or disable optional processing steps in the audio pipeline.</CardDescription>
        </CardHeader>
        <CardContent className="space-y-4">
          <div className="flex items-center justify-between">
            <div>
              <Label>Speaker Diarization</Label>
              <p className="text-xs text-muted-foreground">Identify and label different speakers</p>
            </div>
            <Switch
              checked={enableDiarization}
              onCheckedChange={(v) => { setEnableDiarization(v); markDirty(); }}
            />
          </div>

          <div className="flex items-center justify-between">
            <div>
              <Label>Translation</Label>
              <p className="text-xs text-muted-foreground">Translate transcript to other languages</p>
            </div>
            <Switch
              checked={enableTranslation}
              onCheckedChange={(v) => { setEnableTranslation(v); markDirty(); }}
            />
          </div>

          <div className="flex items-center justify-between">
            <div>
              <Label>LLM Enrichment</Label>
              <p className="text-xs text-muted-foreground">AI-powered summary, entities, and sentiment analysis</p>
            </div>
            <Switch
              checked={enableEnrichment}
              onCheckedChange={(v) => { setEnableEnrichment(v); markDirty(); }}
            />
          </div>

          <div className="flex items-center justify-between">
            <div>
              <Label>Text-to-Speech</Label>
              <p className="text-xs text-muted-foreground">Generate audio from transcript text</p>
            </div>
            <Switch
              checked={enableTts}
              onCheckedChange={(v) => { setEnableTts(v); markDirty(); }}
            />
          </div>
        </CardContent>
      </Card>

      <Card>
        <CardHeader>
          <CardTitle>Custom Vocabularies</CardTitle>
          <CardDescription>Add domain-specific terms to improve transcription accuracy.</CardDescription>
        </CardHeader>
        <CardContent className="space-y-4">
          <div className="space-y-2">
            <Label>Terms (comma-separated)</Label>
            <Textarea
              value={customVocabulary}
              onChange={(e) => { setCustomVocabulary(e.target.value); markDirty(); }}
              placeholder="e.g., Kubernetes, gRPC, FastAPI, UnifiedVoice"
              rows={4}
            />
            <p className="text-xs text-muted-foreground">
              These terms help the STT engine recognize domain-specific words and acronyms.
            </p>
          </div>
        </CardContent>
      </Card>

      <Button onClick={handleSave} disabled={!dirty || updateConfig.isPending}>
        {updateConfig.isPending ? "Saving..." : "Save Settings"}
      </Button>
    </div>
  );
}
