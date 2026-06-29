"use client";

import { Card, CardContent, CardHeader, CardTitle } from "@/components/ui/card";
import { Badge } from "@/components/ui/badge";
import { Skeleton } from "@/components/ui/skeleton";
import { useEnrichment } from "@/hooks/use-enrichments";
import {
  Brain,
  Users,
  ListChecks,
  Smile,
  Frown,
  Meh,
  HelpCircle,
} from "lucide-react";
import type { EnrichmentEntity } from "@/lib/api/types";

const sentimentConfig: Record<
  string,
  { icon: typeof Smile; color: string; label: string }
> = {
  positive: { icon: Smile, color: "text-green-600", label: "Positive" },
  negative: { icon: Frown, color: "text-red-600", label: "Negative" },
  neutral: { icon: Meh, color: "text-yellow-600", label: "Neutral" },
  mixed: { icon: HelpCircle, color: "text-purple-600", label: "Mixed" },
};

const entityTypeColors: Record<string, string> = {
  person: "bg-blue-100 text-blue-800 dark:bg-blue-900 dark:text-blue-200",
  organization:
    "bg-green-100 text-green-800 dark:bg-green-900 dark:text-green-200",
  location:
    "bg-orange-100 text-orange-800 dark:bg-orange-900 dark:text-orange-200",
  date: "bg-purple-100 text-purple-800 dark:bg-purple-900 dark:text-purple-200",
  technology: "bg-cyan-100 text-cyan-800 dark:bg-cyan-900 dark:text-cyan-200",
};

function groupEntitiesByType(
  entities: EnrichmentEntity[]
): Record<string, EnrichmentEntity[]> {
  const grouped: Record<string, EnrichmentEntity[]> = {};
  for (const entity of entities) {
    const type = entity.type.toLowerCase();
    if (!grouped[type]) grouped[type] = [];
    grouped[type].push(entity);
  }
  return grouped;
}

export function EnrichmentPanel({ jobId }: { jobId: string }) {
  const { data: enrichment, isLoading } = useEnrichment(jobId);

  if (isLoading) {
    return (
      <div className="grid gap-4 md:grid-cols-2">
        <Skeleton className="h-32" />
        <Skeleton className="h-32" />
        <Skeleton className="h-32" />
        <Skeleton className="h-32" />
      </div>
    );
  }

  if (!enrichment) {
    return (
      <div className="flex flex-col items-center justify-center py-12 text-muted-foreground">
        <Brain className="h-12 w-12 mb-3 opacity-40" />
        <p className="text-sm">No enrichment data available for this transcript.</p>
        <p className="text-xs mt-1">Enrichment runs automatically during pipeline processing.</p>
      </div>
    );
  }

  const sentiment = sentimentConfig[enrichment.sentiment] || sentimentConfig.neutral;
  const SentimentIcon = sentiment.icon;
  const groupedEntities = groupEntitiesByType(enrichment.entities || []);

  return (
    <div className="grid gap-4 md:grid-cols-2">
      <Card className="md:col-span-2">
        <CardHeader className="pb-2">
          <CardTitle className="flex items-center gap-2 text-base">
            <Brain className="h-4 w-4" />
            Summary
          </CardTitle>
        </CardHeader>
        <CardContent>
          <p className="text-sm leading-relaxed">
            {enrichment.summary || "No summary available."}
          </p>
          <div className="flex items-center gap-3 mt-3 text-xs text-muted-foreground">
            <span>Provider: {enrichment.provider}</span>
            <span>Model: {enrichment.model}</span>
            <span>Processing: {enrichment.processing_ms}ms</span>
          </div>
        </CardContent>
      </Card>

      <Card>
        <CardHeader className="pb-2">
          <CardTitle className="flex items-center gap-2 text-base">
            <Users className="h-4 w-4" />
            Key Entities
          </CardTitle>
        </CardHeader>
        <CardContent>
          {Object.keys(groupedEntities).length === 0 ? (
            <p className="text-sm text-muted-foreground">No entities detected.</p>
          ) : (
            <div className="space-y-3">
              {Object.entries(groupedEntities).map(([type, entities]) => (
                <div key={type}>
                  <p className="text-xs font-medium text-muted-foreground uppercase mb-1">
                    {type}
                  </p>
                  <div className="flex flex-wrap gap-1.5">
                    {entities.map((entity) => (
                      <Badge
                        key={entity.text}
                        variant="outline"
                        className={
                          entityTypeColors[type] ||
                          "bg-gray-100 text-gray-800 dark:bg-gray-800 dark:text-gray-200"
                        }
                      >
                        {entity.text}
                        {entity.count > 1 && (
                          <span className="ml-1 opacity-60">({entity.count})</span>
                        )}
                      </Badge>
                    ))}
                  </div>
                </div>
              ))}
            </div>
          )}
        </CardContent>
      </Card>

      <Card>
        <CardHeader className="pb-2">
          <CardTitle className="flex items-center gap-2 text-base">
            <ListChecks className="h-4 w-4" />
            Action Items
          </CardTitle>
        </CardHeader>
        <CardContent>
          {!enrichment.action_items || enrichment.action_items.length === 0 ? (
            <p className="text-sm text-muted-foreground">No action items identified.</p>
          ) : (
            <ul className="space-y-2">
              {enrichment.action_items.map((item, i) => (
                <li key={i} className="flex items-start gap-2 text-sm">
                  <span className="mt-0.5 h-4 w-4 rounded border border-muted-foreground/30 shrink-0" />
                  {item}
                </li>
              ))}
            </ul>
          )}
        </CardContent>
      </Card>

      <Card className="md:col-span-2">
        <CardHeader className="pb-2">
          <CardTitle className="flex items-center gap-2 text-base">
            <SentimentIcon className={`h-4 w-4 ${sentiment.color}`} />
            Sentiment
          </CardTitle>
        </CardHeader>
        <CardContent>
          <div className="flex items-center gap-2">
            <SentimentIcon className={`h-6 w-6 ${sentiment.color}`} />
            <span className={`text-lg font-medium ${sentiment.color}`}>
              {sentiment.label}
            </span>
          </div>
        </CardContent>
      </Card>
    </div>
  );
}
