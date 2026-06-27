"use client";

import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";
import { useRouter } from "next/navigation";
import { toast } from "sonner";
import {
  loginApi,
  registerApi,
  logoutApi,
  getProfileApi,
  refreshApi,
} from "@/lib/api/auth";
import { setAccessToken } from "@/lib/api/client";
import { useAuthStore } from "@/stores/auth-store";

export function useLogin() {
  const router = useRouter();
  const setAuth = useAuthStore((s) => s.setAuth);

  return useMutation({
    mutationFn: ({ email, password }: { email: string; password: string }) =>
      loginApi(email, password),
    onSuccess: (data) => {
      setAuth(data.user, data.access_token, data.refresh_token);
      router.push("/dashboard");
    },
    onError: (err: Error) => {
      toast.error(err.message || "Login failed");
    },
  });
}

export function useRegister() {
  const router = useRouter();

  return useMutation({
    mutationFn: (data: {
      email: string;
      password: string;
      fullName: string;
      orgName: string;
    }) => registerApi(data.email, data.password, data.fullName, data.orgName),
    onSuccess: () => {
      toast.success("Account created. Please log in.");
      router.push("/login");
    },
    onError: (err: Error) => {
      toast.error(err.message || "Registration failed");
    },
  });
}

export function useLogout() {
  const clearAuth = useAuthStore((s) => s.clearAuth);
  const router = useRouter();
  const queryClient = useQueryClient();

  return useMutation({
    mutationFn: logoutApi,
    onSettled: () => {
      clearAuth();
      queryClient.clear();
      router.push("/login");
    },
  });
}

export function useUser() {
  const isAuthenticated = useAuthStore((s) => s.isAuthenticated);

  return useQuery({
    queryKey: ["user", "me"],
    queryFn: getProfileApi,
    enabled: isAuthenticated,
    staleTime: 5 * 60 * 1000,
  });
}

export function useRestoreSession() {
  const restoreFromRefresh = useAuthStore((s) => s.restoreFromRefresh);

  return useMutation({
    mutationFn: async () => {
      const rt = localStorage.getItem("refresh_token");
      if (!rt) throw new Error("No refresh token");
      const refreshData = await refreshApi(rt);
      setAccessToken(refreshData.access_token);
      localStorage.setItem("refresh_token", refreshData.refresh_token);
      const profile = await getProfileApi();
      return { accessToken: refreshData.access_token, user: profile };
    },
    onSuccess: ({ user, accessToken }) => {
      restoreFromRefresh(user, accessToken);
    },
  });
}
