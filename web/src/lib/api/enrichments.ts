import apiClient from "./client";
import type { ApiResponse, EnrichmentResult } from "./types";

export async function fetchEnrichment(
  jobId: string
): Promise<EnrichmentResult | null> {
  try {
    const res = await apiClient.get<ApiResponse<EnrichmentResult>>(
      `/enrichments/job/${jobId}`
    );
    return res.data.data;
  } catch (err: unknown) {
    if (
      err &&
      typeof err === "object" &&
      "status" in err &&
      (err as { status: number }).status === 404
    ) {
      return null;
    }
    throw err;
  }
}
