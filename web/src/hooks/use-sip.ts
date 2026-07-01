"use client";

import { useQuery, useMutation, useQueryClient } from "@tanstack/react-query";
import {
  fetchSIPRoutes,
  fetchSIPRoute,
  createSIPRoute,
  updateSIPRoute,
  deleteSIPRoute,
  type CreateSIPRouteRequest,
  type UpdateSIPRouteRequest,
} from "@/lib/api/sip";

export function useSIPRoutes() {
  return useQuery({
    queryKey: ["sip", "routes"],
    queryFn: fetchSIPRoutes,
  });
}

export function useSIPRoute(id: string) {
  return useQuery({
    queryKey: ["sip", "routes", id],
    queryFn: () => fetchSIPRoute(id),
    enabled: !!id,
  });
}

export function useCreateSIPRoute() {
  const qc = useQueryClient();
  return useMutation({
    mutationFn: (req: CreateSIPRouteRequest) => createSIPRoute(req),
    onSuccess: () => {
      qc.invalidateQueries({ queryKey: ["sip", "routes"] });
    },
  });
}

export function useUpdateSIPRoute() {
  const qc = useQueryClient();
  return useMutation({
    mutationFn: ({ id, req }: { id: string; req: UpdateSIPRouteRequest }) =>
      updateSIPRoute(id, req),
    onSuccess: () => {
      qc.invalidateQueries({ queryKey: ["sip", "routes"] });
    },
  });
}

export function useDeleteSIPRoute() {
  const qc = useQueryClient();
  return useMutation({
    mutationFn: (id: string) => deleteSIPRoute(id),
    onSuccess: () => {
      qc.invalidateQueries({ queryKey: ["sip", "routes"] });
    },
  });
}
