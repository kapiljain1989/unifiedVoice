"use client";

import { useState } from "react";
import { Card, CardContent, CardHeader, CardTitle } from "@/components/ui/card";
import { Input } from "@/components/ui/input";
import { Label } from "@/components/ui/label";
import { Button } from "@/components/ui/button";
import { Skeleton } from "@/components/ui/skeleton";
import { toast } from "sonner";
import { useUser } from "@/hooks/use-auth";
import { updateProfileApi } from "@/lib/api/auth";
import { useAuthStore } from "@/stores/auth-store";

export default function ProfilePage() {
  const { data: user, isLoading } = useUser();
  const authUser = useAuthStore((s) => s.user);

  if (isLoading) {
    return (
      <Card>
        <CardContent className="p-6 space-y-4">
          <Skeleton className="h-10 w-full" />
          <Skeleton className="h-10 w-full" />
        </CardContent>
      </Card>
    );
  }

  return (
    <ProfileForm
      key={user?.full_name || authUser?.full_name || ""}
      initialName={user?.full_name || authUser?.full_name || ""}
      email={user?.email || authUser?.email || ""}
    />
  );
}

function ProfileForm({ initialName, email }: { initialName: string; email: string }) {
  const [fullName, setFullName] = useState(initialName);
  const [saving, setSaving] = useState(false);

  const handleSave = async () => {
    setSaving(true);
    try {
      await updateProfileApi({ full_name: fullName });
      toast.success("Profile updated");
    } catch {
      toast.error("Failed to update profile");
    } finally {
      setSaving(false);
    }
  };

  return (
    <Card>
      <CardHeader>
        <CardTitle>Profile</CardTitle>
      </CardHeader>
      <CardContent className="space-y-4 max-w-md">
        <div className="space-y-2">
          <Label>Full Name</Label>
          <Input
            value={fullName}
            onChange={(e) => setFullName(e.target.value)}
          />
        </div>
        <div className="space-y-2">
          <Label>Email</Label>
          <Input value={email} disabled />
          <p className="text-xs text-muted-foreground">
            Email cannot be changed.
          </p>
        </div>
        <Button onClick={handleSave} disabled={saving}>
          {saving ? "Saving..." : "Save Changes"}
        </Button>
      </CardContent>
    </Card>
  );
}
