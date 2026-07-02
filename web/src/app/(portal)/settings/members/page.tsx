"use client";

import { useState } from "react";
import {
  useMembers,
  useInviteMember,
  useUpdateMemberRole,
  useRemoveMember,
  useAgentsByUsers,
  useSyncMemberAgent,
} from "@/hooks/use-members";
import { useAuthStore } from "@/stores/auth-store";
import {
  Card,
  CardContent,
  CardDescription,
  CardHeader,
  CardTitle,
} from "@/components/ui/card";
import { Button } from "@/components/ui/button";
import { Input } from "@/components/ui/input";
import { Label } from "@/components/ui/label";
import { Badge } from "@/components/ui/badge";
import { Skeleton } from "@/components/ui/skeleton";
import {
  Table,
  TableBody,
  TableCell,
  TableHead,
  TableHeader,
  TableRow,
} from "@/components/ui/table";
import {
  Select,
  SelectContent,
  SelectItem,
  SelectTrigger,
  SelectValue,
} from "@/components/ui/select";
import {
  Dialog,
  DialogContent,
  DialogDescription,
  DialogHeader,
  DialogTitle,
} from "@/components/ui/dialog";
import { Switch } from "@/components/ui/switch";
import { Trash2, Loader2, UserPlus } from "lucide-react";
import { cn } from "@/lib/utils";

const ROLES = ["admin", "member", "viewer"] as const;

export default function MembersPage() {
  const { data: members, isLoading } = useMembers();
  const { data: agentsByUsers } = useAgentsByUsers();
  const inviteMember = useInviteMember();
  const updateRole = useUpdateMemberRole();
  const removeMember = useRemoveMember();
  const syncAgent = useSyncMemberAgent();
  const currentUser = useAuthStore((s) => s.user);

  const [email, setEmail] = useState("");
  const [role, setRole] = useState<string>("member");
  const [removeTarget, setRemoveTarget] = useState<{
    userId: string;
    name: string;
  } | null>(null);

  function handleInvite(e: React.FormEvent) {
    e.preventDefault();
    if (!email.trim()) return;
    inviteMember.mutate(
      { email: email.trim(), role },
      {
        onSuccess: () => {
          setEmail("");
          setRole("member");
        },
      }
    );
  }

  function handleRemove() {
    if (!removeTarget) return;
    removeMember.mutate(removeTarget.userId, {
      onSettled: () => setRemoveTarget(null),
    });
  }

  const ownerCount =
    members?.filter((m) => m.role === "owner").length ?? 0;

  return (
    <div className="space-y-6">
      <Card>
        <CardHeader>
          <CardTitle>Invite Member</CardTitle>
          <CardDescription>
            Add an existing user to your organization by email address.
          </CardDescription>
        </CardHeader>
        <CardContent>
          <form onSubmit={handleInvite} className="flex items-end gap-3">
            <div className="flex-1 space-y-2">
              <Label htmlFor="invite-email">Email</Label>
              <Input
                id="invite-email"
                type="email"
                placeholder="colleague@company.com"
                value={email}
                onChange={(e) => setEmail(e.target.value)}
                required
              />
            </div>
            <div className="w-36 space-y-2">
              <Label>Role</Label>
              <Select value={role} onValueChange={(v) => v && setRole(v)}>
                <SelectTrigger className="w-full">
                  <SelectValue />
                </SelectTrigger>
                <SelectContent>
                  {ROLES.map((r) => (
                    <SelectItem key={r} value={r}>
                      {r.charAt(0).toUpperCase() + r.slice(1)}
                    </SelectItem>
                  ))}
                </SelectContent>
              </Select>
            </div>
            <Button
              type="submit"
              disabled={inviteMember.isPending || !email.trim()}
            >
              {inviteMember.isPending ? (
                <Loader2 className="mr-2 h-4 w-4 animate-spin" />
              ) : (
                <UserPlus className="mr-2 h-4 w-4" />
              )}
              Invite
            </Button>
          </form>
        </CardContent>
      </Card>

      <Card>
        <CardHeader>
          <CardTitle>Organization Members</CardTitle>
          <CardDescription>
            {members?.length ?? 0} member
            {(members?.length ?? 0) !== 1 ? "s" : ""}
          </CardDescription>
        </CardHeader>
        <CardContent>
          {isLoading ? (
            <div className="space-y-3">
              {Array.from({ length: 3 }).map((_, i) => (
                <Skeleton key={i} className="h-12 w-full" />
              ))}
            </div>
          ) : !members || members.length === 0 ? (
            <p className="text-sm text-muted-foreground py-8 text-center">
              No members found.
            </p>
          ) : (
            <Table>
              <TableHeader>
                <TableRow>
                  <TableHead>Name</TableHead>
                  <TableHead>Email</TableHead>
                  <TableHead>Role</TableHead>
                  <TableHead>Calling Agent</TableHead>
                  <TableHead>Joined</TableHead>
                  <TableHead className="text-right">Actions</TableHead>
                </TableRow>
              </TableHeader>
              <TableBody>
                {members.map((member) => {
                  const isSelf = member.user_id === currentUser?.user_id;
                  const isOwner = member.role === "owner";
                  const isLastOwner = isOwner && ownerCount <= 1;

                  return (
                    <TableRow
                      key={member.user_id}
                      className={cn(isSelf && "bg-muted/50")}
                    >
                      <TableCell className="font-medium">
                        {member.full_name}
                        {isSelf && (
                          <Badge variant="outline" className="ml-2 text-xs">
                            You
                          </Badge>
                        )}
                      </TableCell>
                      <TableCell className="text-sm text-muted-foreground">
                        {member.email}
                      </TableCell>
                      <TableCell>
                        {isSelf || isLastOwner ? (
                          <Badge className="capitalize">{member.role}</Badge>
                        ) : (
                          <Select
                            value={member.role}
                            onValueChange={(newRole) => {
                              if (newRole) {
                                updateRole.mutate({
                                  userId: member.user_id,
                                  role: newRole,
                                });
                              }
                            }}
                          >
                            <SelectTrigger size="sm" className="w-28">
                              <SelectValue />
                            </SelectTrigger>
                            <SelectContent>
                              <SelectItem value="owner">Owner</SelectItem>
                              <SelectItem value="admin">Admin</SelectItem>
                              <SelectItem value="member">Member</SelectItem>
                              <SelectItem value="viewer">Viewer</SelectItem>
                            </SelectContent>
                          </Select>
                        )}
                      </TableCell>
                      <TableCell>
                        {member.role === "viewer" ? (
                          <span className="text-xs text-muted-foreground">—</span>
                        ) : (() => {
                          const agent = agentsByUsers?.find(
                            (a) => a.user_id === member.user_id
                          );
                          const enabled = !!agent && agent.status !== "Disabled";
                          return (
                            <div className="flex items-center gap-2">
                              <Switch
                                checked={enabled}
                                onCheckedChange={(checked) =>
                                  syncAgent.mutate({
                                    userId: member.user_id,
                                    email: member.email,
                                    fullName: member.full_name,
                                    enabled: checked,
                                  })
                                }
                                disabled={syncAgent.isPending}
                              />
                              {agent && agent.status !== "Disabled" && (
                                <Badge
                                  variant={
                                    agent.status === "Available"
                                      ? "default"
                                      : "secondary"
                                  }
                                  className="text-xs"
                                >
                                  {agent.status}
                                </Badge>
                              )}
                            </div>
                          );
                        })()}
                      </TableCell>
                      <TableCell className="text-xs text-muted-foreground">
                        {new Date(member.joined_at).toLocaleDateString()}
                      </TableCell>
                      <TableCell className="text-right">
                        {!isSelf && !isLastOwner && (
                          <Button
                            variant="ghost"
                            size="sm"
                            onClick={() =>
                              setRemoveTarget({
                                userId: member.user_id,
                                name: member.full_name,
                              })
                            }
                          >
                            <Trash2 className="h-4 w-4 text-destructive" />
                          </Button>
                        )}
                      </TableCell>
                    </TableRow>
                  );
                })}
              </TableBody>
            </Table>
          )}
        </CardContent>
      </Card>

      <Dialog
        open={!!removeTarget}
        onOpenChange={() => setRemoveTarget(null)}
      >
        <DialogContent>
          <DialogHeader>
            <DialogTitle>Remove Member</DialogTitle>
            <DialogDescription>
              Are you sure you want to remove{" "}
              <strong>{removeTarget?.name}</strong> from this organization?
              This action cannot be undone.
            </DialogDescription>
          </DialogHeader>
          <div className="flex justify-end gap-2 pt-2">
            <Button
              variant="outline"
              onClick={() => setRemoveTarget(null)}
            >
              Cancel
            </Button>
            <Button
              variant="destructive"
              onClick={handleRemove}
              disabled={removeMember.isPending}
            >
              {removeMember.isPending ? (
                <Loader2 className="mr-2 h-4 w-4 animate-spin" />
              ) : null}
              Remove
            </Button>
          </div>
        </DialogContent>
      </Dialog>
    </div>
  );
}
