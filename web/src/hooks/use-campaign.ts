import { useQuery } from "@tanstack/react-query";
import { getCampaignStats } from "@/lib/api/console";

export function useCampaignStats(agentId: string, enabled = true) {
  return useQuery({
    queryKey: ["campaign-stats", agentId],
    queryFn: () => getCampaignStats(agentId),
    refetchInterval: 3000,
    enabled: enabled && !!agentId,
  });
}
