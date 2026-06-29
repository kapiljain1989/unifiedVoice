"use client";

import { useEffect, useRef } from "react";
import { useRouter } from "next/navigation";
import { useAuthStore } from "@/stores/auth-store";
import { useRestoreSession } from "@/hooks/use-auth";

export function AuthGuard({ children }: { children: React.ReactNode }) {
  const router = useRouter();
  const isAuthenticated = useAuthStore((s) => s.isAuthenticated);
  const restore = useRestoreSession();
  const attemptedRef = useRef(false);

  useEffect(() => {
    if (isAuthenticated || attemptedRef.current) return;
    attemptedRef.current = true;

    const rt = localStorage.getItem("refresh_token");
    if (!rt) {
      router.push("/login");
      return;
    }

    restore.mutate(undefined, {
      onError: () => router.push("/login"),
    });
    // eslint-disable-next-line react-hooks/exhaustive-deps
  }, []);

  if (!isAuthenticated) {
    return (
      <div className="flex min-h-screen items-center justify-center">
        <div className="h-8 w-8 animate-spin rounded-full border-4 border-primary border-t-transparent" />
      </div>
    );
  }

  return <>{children}</>;
}
