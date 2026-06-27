"use client";

import { create } from "zustand";
import { setAccessToken } from "@/lib/api/client";
import type { User } from "@/lib/api/types";

interface AuthState {
  user: User | null;
  isAuthenticated: boolean;
  setAuth: (user: User, accessToken: string, refreshToken: string) => void;
  clearAuth: () => void;
  restoreFromRefresh: (user: User, accessToken: string) => void;
}

export const useAuthStore = create<AuthState>((set) => ({
  user: null,
  isAuthenticated: false,
  setAuth: (user, accessToken, refreshToken) => {
    setAccessToken(accessToken);
    localStorage.setItem("refresh_token", refreshToken);
    set({ user, isAuthenticated: true });
  },
  clearAuth: () => {
    setAccessToken(null);
    localStorage.removeItem("refresh_token");
    set({ user: null, isAuthenticated: false });
  },
  restoreFromRefresh: (user, accessToken) => {
    setAccessToken(accessToken);
    set({ user, isAuthenticated: true });
  },
}));
