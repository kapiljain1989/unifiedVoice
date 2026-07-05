"use client";

import { useState } from "react";
import { Plus, Trash2, Pencil, Phone, Route, Zap, Loader2, PhoneCall, Signal } from "lucide-react";
import { Button } from "@/components/ui/button";
import { Input } from "@/components/ui/input";
import { Label } from "@/components/ui/label";
import { Switch } from "@/components/ui/switch";
import { Badge } from "@/components/ui/badge";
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
  DialogFooter,
  DialogHeader,
  DialogTitle,
} from "@/components/ui/dialog";
import { useTrunks, useDIDRoutes, useTrunkMutations, useDIDRouteMutations, useQueues, useAgentDirectory, useTrunkRegistrations } from "@/hooks/use-console";
import { useAgents } from "@/hooks/use-agents";
import { testTrunk } from "@/lib/api/console";
import type { SIPTrunk, DIDRoute } from "@/lib/api/console-types";

const emptyTrunkForm = {
  name: "", address: "", port: "5060", transport: "udp", trunk_type: "direct",
  security_policy: "strict", register: false, username: "", caller_id: "",
  codecs: "PCMU,PCMA,G722", auth_realm: "", auth_user: "",
  password: "", tls_enabled: false, srtp_enabled: false,
};

const emptyRouteForm = {
  did_number: "", trunk_id: "", destination_type: "ai_agent" as DIDRoute["destination_type"],
  destination_value: "", match_type: "exact", priority: "10", enabled: true,
};

export default function TelephonySettingsPage() {
  const { data: trunks = [], isLoading: trunksLoading } = useTrunks();
  const { data: routes = [], isLoading: routesLoading } = useDIDRoutes();
  const { data: registrations = [] } = useTrunkRegistrations();
  const trunkMut = useTrunkMutations();
  const routeMut = useDIDRouteMutations();
  const { data: agentsData } = useAgents({ status: "deployed" });
  const { data: queues = [] } = useQueues();
  const { data: agentDirectory = [] } = useAgentDirectory();

  const aiAgents = agentsData?.agents ?? [];

  const [showAddTrunk, setShowAddTrunk] = useState(false);
  const [showAddRoute, setShowAddRoute] = useState(false);
  const [trunkForm, setTrunkForm] = useState(emptyTrunkForm);
  const [routeForm, setRouteForm] = useState(emptyRouteForm);

  const [editTrunk, setEditTrunk] = useState<SIPTrunk | null>(null);
  const [editRoute, setEditRoute] = useState<DIDRoute | null>(null);
  const [editTrunkForm, setEditTrunkForm] = useState(emptyTrunkForm);
  const [editRouteForm, setEditRouteForm] = useState(emptyRouteForm);

  const [testingId, setTestingId] = useState<string | null>(null);
  const [testResult, setTestResult] = useState<Record<string, { reachable: boolean; latency_ms: number; error?: string }>>({});

  const [deleteTrunkId, setDeleteTrunkId] = useState<string | null>(null);
  const [deleteRouteId, setDeleteRouteId] = useState<string | null>(null);

  function getRegistration(trunkId: string) {
    return registrations.find((r) => r.trunk_id === trunkId);
  }

  async function handleCreateTrunk() {
    await trunkMut.create.mutateAsync({
      name: trunkForm.name,
      address: trunkForm.address,
      port: parseInt(trunkForm.port),
      transport: trunkForm.transport,
      trunk_type: trunkForm.trunk_type,
      security_policy: trunkForm.security_policy,
      register: trunkForm.register,
      username: trunkForm.username,
      caller_id: trunkForm.caller_id,
      codecs: trunkForm.codecs,
      auth_realm: trunkForm.auth_realm,
      auth_user: trunkForm.auth_user,
      password: trunkForm.password,
      tls_enabled: trunkForm.tls_enabled,
      srtp_enabled: trunkForm.srtp_enabled,
    });
    setTrunkForm(emptyTrunkForm);
    setShowAddTrunk(false);
  }

  async function handleUpdateTrunk() {
    if (!editTrunk) return;
    await trunkMut.update.mutateAsync({
      id: editTrunk.id,
      data: {
        name: editTrunkForm.name,
        address: editTrunkForm.address,
        port: parseInt(editTrunkForm.port),
        transport: editTrunkForm.transport,
        trunk_type: editTrunkForm.trunk_type,
        security_policy: editTrunkForm.security_policy,
        register: editTrunkForm.register,
        username: editTrunkForm.username,
        caller_id: editTrunkForm.caller_id,
        codecs: editTrunkForm.codecs,
        auth_realm: editTrunkForm.auth_realm,
        auth_user: editTrunkForm.auth_user,
        password: editTrunkForm.password,
        tls_enabled: editTrunkForm.tls_enabled,
        srtp_enabled: editTrunkForm.srtp_enabled,
      },
    });
    setEditTrunk(null);
  }

  function openEditTrunk(t: SIPTrunk) {
    setEditTrunkForm({
      name: t.name, address: t.address, port: String(t.port),
      transport: t.transport || "udp", trunk_type: t.trunk_type || "direct",
      security_policy: t.security_policy || "strict",
      register: t.register || false, username: t.username || "",
      caller_id: t.caller_id || "", codecs: t.codecs || "PCMU,PCMA,G722",
      auth_realm: t.auth_realm || "", auth_user: t.auth_user || "",
      password: "",
      tls_enabled: t.tls_enabled || false, srtp_enabled: t.srtp_enabled || false,
    });
    setEditTrunk(t);
  }

  async function handleTestTrunk(t: SIPTrunk) {
    setTestingId(t.id);
    try {
      const result = await testTrunk(t.address, t.port, t.transport);
      setTestResult((prev) => ({ ...prev, [t.id]: result }));
    } catch {
      setTestResult((prev) => ({ ...prev, [t.id]: { reachable: false, latency_ms: 0, error: "Test failed" } }));
    }
    setTestingId(null);
  }

  async function handleCreateRoute() {
    await routeMut.create.mutateAsync({
      did_number: routeForm.did_number,
      did_pattern: routeForm.did_number,
      match_type: routeForm.match_type,
      trunk_id: routeForm.trunk_id,
      destination_type: routeForm.destination_type,
      destination_value: routeForm.destination_value,
      priority: parseInt(routeForm.priority) || 10,
      enabled: routeForm.enabled,
    } as Partial<DIDRoute>);
    setRouteForm(emptyRouteForm);
    setShowAddRoute(false);
  }

  async function handleUpdateRoute() {
    if (!editRoute) return;
    await routeMut.update.mutateAsync({
      id: editRoute.id,
      data: {
        did_number: editRouteForm.did_number,
        did_pattern: editRouteForm.did_number,
        match_type: editRouteForm.match_type,
        trunk_id: editRouteForm.trunk_id,
        destination_type: editRouteForm.destination_type,
        destination_value: editRouteForm.destination_value,
        priority: parseInt(editRouteForm.priority) || 10,
        enabled: editRouteForm.enabled,
      } as Partial<DIDRoute>,
    });
    setEditRoute(null);
  }

  function openEditRoute(r: DIDRoute) {
    setEditRouteForm({
      did_number: r.did_number || r.did_pattern, trunk_id: r.trunk_id || "",
      destination_type: r.destination_type, destination_value: r.destination_value,
      match_type: r.match_type || "exact", priority: String(r.priority || 10),
      enabled: r.enabled !== false,
    });
    setEditRoute(r);
  }

  const registeredTrunks = trunks.filter((t) => t.register);

  return (
    <div className="space-y-8">
      <div>
        <h1 className="text-2xl font-semibold tracking-tight">Telephony Settings</h1>
        <p className="text-sm text-muted-foreground">Manage SIP trunks, registrations, and DID routing</p>
      </div>

      {/* Registered Lines Summary */}
      {registrations.length > 0 && (
        <div className="rounded-lg border bg-card p-4">
          <div className="flex items-center gap-2 mb-3">
            <Signal className="h-4 w-4 text-muted-foreground" />
            <h3 className="text-sm font-semibold">Registered Lines</h3>
          </div>
          <div className="flex flex-wrap gap-2">
            {registrations.map((r) => (
              <div
                key={r.trunk_id}
                className="flex items-center gap-2 rounded-md border px-3 py-1.5 text-xs"
              >
                <span className={`h-2 w-2 rounded-full ${r.status === "registered" ? "bg-emerald-500" : "bg-muted-foreground"}`} />
                <PhoneCall className="h-3 w-3 text-muted-foreground" />
                <span className="font-medium">{r.username}</span>
                <span className="text-muted-foreground">@</span>
                <span className="font-mono">{r.address}:{r.port}</span>
                <Badge variant={r.status === "registered" ? "default" : "secondary"} className="text-[10px] px-1.5 py-0">
                  {r.status}
                </Badge>
              </div>
            ))}
          </div>
        </div>
      )}

      {/* SIP Trunks */}
      <div className="space-y-4">
        <div className="flex items-center justify-between">
          <div className="flex items-center gap-2">
            <Phone className="h-5 w-5 text-muted-foreground" />
            <h2 className="text-lg font-semibold">SIP Trunks</h2>
          </div>
          <Button size="sm" onClick={() => setShowAddTrunk(!showAddTrunk)}>
            <Plus className="h-4 w-4 mr-1" /> Add Trunk
          </Button>
        </div>

        {showAddTrunk && (
          <TrunkFormCard
            form={trunkForm}
            setForm={setTrunkForm}
            onSubmit={handleCreateTrunk}
            onCancel={() => setShowAddTrunk(false)}
            submitLabel="Create"
            disabled={!trunkForm.name || !trunkForm.address}
          />
        )}

        <div className="rounded-lg border bg-card">
          <table className="w-full text-sm">
            <thead>
              <tr className="border-b text-muted-foreground">
                <th className="px-4 py-3 text-left font-medium">Name</th>
                <th className="px-4 py-3 text-left font-medium">Address</th>
                <th className="px-4 py-3 text-left font-medium">Type</th>
                <th className="px-4 py-3 text-left font-medium">Registration</th>
                <th className="px-4 py-3 text-left font-medium">Status</th>
                <th className="px-4 py-3 text-right font-medium">Actions</th>
              </tr>
            </thead>
            <tbody>
              {trunksLoading ? (
                <tr><td colSpan={6} className="px-4 py-8 text-center text-muted-foreground">Loading...</td></tr>
              ) : trunks.length === 0 ? (
                <tr><td colSpan={6} className="px-4 py-8 text-center text-muted-foreground">No SIP trunks configured</td></tr>
              ) : (
                trunks.map((t) => {
                  const reg = getRegistration(t.id);
                  return (
                    <tr key={t.id} className="border-b last:border-0">
                      <td className="px-4 py-3">
                        <div className="font-medium">{t.name}</div>
                        <div className="text-[10px] text-muted-foreground">{t.transport?.toUpperCase()} / {t.security_policy}</div>
                      </td>
                      <td className="px-4 py-3 font-mono text-xs">{t.address}:{t.port}</td>
                      <td className="px-4 py-3">
                        <Badge variant={t.trunk_type === "siprec" ? "secondary" : "outline"}>
                          {t.trunk_type || "direct"}
                        </Badge>
                      </td>
                      <td className="px-4 py-3">
                        {t.register ? (
                          <div className="flex items-center gap-1.5">
                            <span className={`h-2 w-2 rounded-full ${reg?.status === "registered" ? "bg-emerald-500 animate-pulse" : "bg-amber-500"}`} />
                            <span className="text-xs font-medium">{t.username || "—"}</span>
                            <span className="text-[10px] text-muted-foreground">
                              {reg?.status === "registered" ? "registered" : "pending"}
                            </span>
                          </div>
                        ) : (
                          <span className="text-xs text-muted-foreground">—</span>
                        )}
                      </td>
                      <td className="px-4 py-3">
                        <span className={`text-xs font-medium ${t.status === "active" ? "text-emerald-500" : "text-muted-foreground"}`}>
                          {t.status}
                        </span>
                        {testResult[t.id] && (
                          <span className={`ml-2 text-xs ${testResult[t.id].reachable ? "text-emerald-500" : "text-destructive"}`}>
                            {testResult[t.id].reachable ? `${testResult[t.id].latency_ms}ms` : "unreachable"}
                          </span>
                        )}
                      </td>
                      <td className="px-4 py-3 text-right space-x-1">
                        <Button variant="ghost" size="sm" onClick={() => handleTestTrunk(t)} disabled={testingId === t.id}>
                          {testingId === t.id ? <Loader2 className="h-4 w-4 animate-spin" /> : <Zap className="h-4 w-4" />}
                        </Button>
                        <Button variant="ghost" size="sm" onClick={() => openEditTrunk(t)}>
                          <Pencil className="h-4 w-4" />
                        </Button>
                        <Button variant="ghost" size="sm" onClick={() => setDeleteTrunkId(t.id)} className="text-destructive hover:text-destructive">
                          <Trash2 className="h-4 w-4" />
                        </Button>
                      </td>
                    </tr>
                  );
                })
              )}
            </tbody>
          </table>
        </div>
      </div>

      {/* DID Routes */}
      <div className="space-y-4">
        <div className="flex items-center justify-between">
          <div className="flex items-center gap-2">
            <Route className="h-5 w-5 text-muted-foreground" />
            <h2 className="text-lg font-semibold">DID Routing</h2>
          </div>
          <Button size="sm" onClick={() => setShowAddRoute(!showAddRoute)}>
            <Plus className="h-4 w-4 mr-1" /> Add Route
          </Button>
        </div>

        {/* Registered lines hint */}
        {registeredTrunks.length > 0 && !showAddRoute && routes.length === 0 && (
          <div className="rounded-md border border-dashed p-3 text-xs text-muted-foreground">
            You have {registeredTrunks.length} registered trunk{registeredTrunks.length > 1 ? "s" : ""} ({registeredTrunks.map((t) => t.username).join(", ")}). Add DID routes to map incoming calls to AI agents or queues.
          </div>
        )}

        {showAddRoute && (
          <RouteFormCard
            form={routeForm}
            setForm={setRouteForm}
            onSubmit={handleCreateRoute}
            onCancel={() => setShowAddRoute(false)}
            trunks={trunks}
            registeredTrunks={registeredTrunks}
            aiAgents={aiAgents}
            queues={queues}
            agentDirectory={agentDirectory}
          />
        )}

        <div className="rounded-lg border bg-card">
          <table className="w-full text-sm">
            <thead>
              <tr className="border-b text-muted-foreground">
                <th className="px-4 py-3 text-left font-medium">DID Pattern</th>
                <th className="px-4 py-3 text-left font-medium">Match</th>
                <th className="px-4 py-3 text-left font-medium">Trunk</th>
                <th className="px-4 py-3 text-left font-medium">Destination</th>
                <th className="px-4 py-3 text-left font-medium">Value</th>
                <th className="px-4 py-3 text-left font-medium">Priority</th>
                <th className="px-4 py-3 text-left font-medium">Enabled</th>
                <th className="px-4 py-3 text-right font-medium">Actions</th>
              </tr>
            </thead>
            <tbody>
              {routesLoading ? (
                <tr><td colSpan={8} className="px-4 py-8 text-center text-muted-foreground">Loading...</td></tr>
              ) : routes.length === 0 ? (
                <tr><td colSpan={8} className="px-4 py-8 text-center text-muted-foreground">No DID routes configured</td></tr>
              ) : (
                routes.map((r) => (
                  <tr key={r.id} className="border-b last:border-0">
                    <td className="px-4 py-3 font-mono text-xs font-medium">{r.did_pattern || r.did_number}</td>
                    <td className="px-4 py-3">
                      <Badge variant="outline" className="text-[10px]">{r.match_type || "exact"}</Badge>
                    </td>
                    <td className="px-4 py-3 text-xs">{trunks.find((t) => t.id === r.trunk_id)?.name || "any"}</td>
                    <td className="px-4 py-3">
                      <Badge variant={
                        r.destination_type === "ai_agent" ? "default" :
                        r.destination_type === "agent" ? "secondary" : "outline"
                      }>
                        {r.destination_type === "ai_agent" ? "AI Agent" : r.destination_type}
                      </Badge>
                    </td>
                    <td className="px-4 py-3 text-xs">
                      <ResolvedDestination
                        destinationType={r.destination_type}
                        value={r.destination_value}
                        aiAgents={aiAgents}
                        queues={queues}
                        agentDirectory={agentDirectory}
                      />
                    </td>
                    <td className="px-4 py-3 text-xs text-muted-foreground">{r.priority || 10}</td>
                    <td className="px-4 py-3">
                      <span className={`h-2 w-2 inline-block rounded-full ${r.enabled !== false ? "bg-emerald-500" : "bg-muted-foreground"}`} />
                    </td>
                    <td className="px-4 py-3 text-right space-x-1">
                      <Button variant="ghost" size="sm" onClick={() => openEditRoute(r)}>
                        <Pencil className="h-4 w-4" />
                      </Button>
                      <Button variant="ghost" size="sm" onClick={() => setDeleteRouteId(r.id)} className="text-destructive hover:text-destructive">
                        <Trash2 className="h-4 w-4" />
                      </Button>
                    </td>
                  </tr>
                ))
              )}
            </tbody>
          </table>
        </div>
      </div>

      {/* Edit Trunk Dialog */}
      <Dialog open={!!editTrunk} onOpenChange={(open) => !open && setEditTrunk(null)}>
        <DialogContent className="max-w-lg">
          <DialogHeader>
            <DialogTitle>Edit SIP Trunk</DialogTitle>
            <DialogDescription>Update trunk configuration</DialogDescription>
          </DialogHeader>
          <TrunkFormFields form={editTrunkForm} setForm={setEditTrunkForm} />
          <DialogFooter>
            <Button variant="ghost" onClick={() => setEditTrunk(null)}>Cancel</Button>
            <Button onClick={handleUpdateTrunk} disabled={!editTrunkForm.name || !editTrunkForm.address}>Save</Button>
          </DialogFooter>
        </DialogContent>
      </Dialog>

      {/* Edit Route Dialog */}
      <Dialog open={!!editRoute} onOpenChange={(open) => !open && setEditRoute(null)}>
        <DialogContent className="max-w-lg">
          <DialogHeader>
            <DialogTitle>Edit DID Route</DialogTitle>
            <DialogDescription>Update routing configuration</DialogDescription>
          </DialogHeader>
          <div className="grid grid-cols-2 gap-3">
            <div className="space-y-1">
              <Label className="text-xs">DID Pattern</Label>
              <Input value={editRouteForm.did_number} onChange={(e) => setEditRouteForm({ ...editRouteForm, did_number: e.target.value })} />
            </div>
            <div className="space-y-1">
              <Label className="text-xs">Match Type</Label>
              <Select value={editRouteForm.match_type} onValueChange={(v) => v && setEditRouteForm({ ...editRouteForm, match_type: v })}>
                <SelectTrigger><SelectValue /></SelectTrigger>
                <SelectContent>
                  <SelectItem value="exact">Exact</SelectItem>
                  <SelectItem value="prefix">Prefix</SelectItem>
                  <SelectItem value="regex">Regex</SelectItem>
                </SelectContent>
              </Select>
            </div>
            <div className="space-y-1">
              <Label className="text-xs">Trunk</Label>
              <Select value={editRouteForm.trunk_id} onValueChange={(v) => v && setEditRouteForm({ ...editRouteForm, trunk_id: v })}>
                <SelectTrigger><SelectValue placeholder="Any trunk" /></SelectTrigger>
                <SelectContent>
                  {trunks.map((t) => (
                    <SelectItem key={t.id} value={t.id}>
                      {t.name}{t.register ? ` (${t.username})` : ""}
                    </SelectItem>
                  ))}
                </SelectContent>
              </Select>
            </div>
            <div className="space-y-1">
              <Label className="text-xs">Priority</Label>
              <Input type="number" value={editRouteForm.priority} onChange={(e) => setEditRouteForm({ ...editRouteForm, priority: e.target.value })} />
            </div>
            <div className="space-y-1">
              <Label className="text-xs">Destination Type</Label>
              <Select value={editRouteForm.destination_type} onValueChange={(v) => setEditRouteForm({ ...editRouteForm, destination_type: v as DIDRoute["destination_type"], destination_value: "" })}>
                <SelectTrigger><SelectValue /></SelectTrigger>
                <SelectContent>
                  <SelectItem value="ai_agent">AI Agent</SelectItem>
                  <SelectItem value="queue">Queue</SelectItem>
                  <SelectItem value="agent">Agent</SelectItem>
                </SelectContent>
              </Select>
            </div>
            <div className="space-y-1">
              <Label className="text-xs">Destination Value</Label>
              <DestinationValueSelect
                destinationType={editRouteForm.destination_type}
                value={editRouteForm.destination_value}
                onChange={(v) => setEditRouteForm({ ...editRouteForm, destination_value: v })}
                aiAgents={aiAgents}
                queues={queues}
                agentDirectory={agentDirectory}
              />
            </div>
            <div className="col-span-2 flex items-center gap-2 pt-1">
              <Switch checked={editRouteForm.enabled} onCheckedChange={(v) => setEditRouteForm({ ...editRouteForm, enabled: v })} />
              <Label className="text-xs">Enabled</Label>
            </div>
          </div>
          <DialogFooter>
            <Button variant="ghost" onClick={() => setEditRoute(null)}>Cancel</Button>
            <Button onClick={handleUpdateRoute} disabled={!editRouteForm.did_number || !editRouteForm.destination_value}>Save</Button>
          </DialogFooter>
        </DialogContent>
      </Dialog>

      {/* Delete Trunk Confirmation */}
      <Dialog open={!!deleteTrunkId} onOpenChange={(open) => !open && setDeleteTrunkId(null)}>
        <DialogContent>
          <DialogHeader>
            <DialogTitle>Delete SIP Trunk</DialogTitle>
            <DialogDescription>
              Are you sure? This will also affect any DID routes associated with this trunk.
            </DialogDescription>
          </DialogHeader>
          <DialogFooter>
            <Button variant="ghost" onClick={() => setDeleteTrunkId(null)}>Cancel</Button>
            <Button variant="destructive" onClick={() => { if (deleteTrunkId) { trunkMut.remove.mutate(deleteTrunkId); setDeleteTrunkId(null); } }}>
              Delete
            </Button>
          </DialogFooter>
        </DialogContent>
      </Dialog>

      {/* Delete Route Confirmation */}
      <Dialog open={!!deleteRouteId} onOpenChange={(open) => !open && setDeleteRouteId(null)}>
        <DialogContent>
          <DialogHeader>
            <DialogTitle>Delete DID Route</DialogTitle>
            <DialogDescription>Are you sure you want to delete this route?</DialogDescription>
          </DialogHeader>
          <DialogFooter>
            <Button variant="ghost" onClick={() => setDeleteRouteId(null)}>Cancel</Button>
            <Button variant="destructive" onClick={() => { if (deleteRouteId) { routeMut.remove.mutate(deleteRouteId); setDeleteRouteId(null); } }}>
              Delete
            </Button>
          </DialogFooter>
        </DialogContent>
      </Dialog>
    </div>
  );
}

/* ── Route Form Card ── */

function RouteFormCard({ form, setForm, onSubmit, onCancel, trunks, registeredTrunks, aiAgents, queues, agentDirectory }: {
  form: typeof emptyRouteForm;
  setForm: (f: typeof emptyRouteForm) => void;
  onSubmit: () => void;
  onCancel: () => void;
  trunks: SIPTrunk[];
  registeredTrunks: SIPTrunk[];
  aiAgents: { agent_id: string; name: string }[];
  queues: { name: string }[];
  agentDirectory: { id: string; name: string }[];
}) {
  return (
    <div className="rounded-lg border bg-card p-4 space-y-3">
      {/* Quick-add from registered lines */}
      {registeredTrunks.length > 0 && !form.did_number && (
        <div className="flex items-center gap-2 flex-wrap">
          <span className="text-xs text-muted-foreground">Registered lines:</span>
          {registeredTrunks.map((t) => (
            <Button
              key={t.id}
              variant="outline"
              size="sm"
              className="h-6 text-xs px-2"
              onClick={() => setForm({ ...form, did_number: t.username, trunk_id: t.id })}
            >
              {t.username}
            </Button>
          ))}
        </div>
      )}
      <div className="grid grid-cols-2 gap-3">
        <div className="space-y-1">
          <Label className="text-xs">DID Pattern</Label>
          <Input placeholder="1001, +15551234567, or *" value={form.did_number} onChange={(e) => setForm({ ...form, did_number: e.target.value })} />
        </div>
        <div className="space-y-1">
          <Label className="text-xs">Match Type</Label>
          <Select value={form.match_type} onValueChange={(v) => v && setForm({ ...form, match_type: v })}>
            <SelectTrigger><SelectValue /></SelectTrigger>
            <SelectContent>
              <SelectItem value="exact">Exact</SelectItem>
              <SelectItem value="prefix">Prefix</SelectItem>
              <SelectItem value="regex">Regex</SelectItem>
            </SelectContent>
          </Select>
        </div>
        <div className="space-y-1">
          <Label className="text-xs">Trunk</Label>
          <Select value={form.trunk_id || ""} onValueChange={(v) => v && setForm({ ...form, trunk_id: v })}>
            <SelectTrigger><SelectValue placeholder="Any trunk" /></SelectTrigger>
            <SelectContent>
              {trunks.map((t) => (
                <SelectItem key={t.id} value={t.id}>
                  {t.name}{t.register ? ` (${t.username})` : ""}
                </SelectItem>
              ))}
            </SelectContent>
          </Select>
        </div>
        <div className="space-y-1">
          <Label className="text-xs">Priority</Label>
          <Input type="number" placeholder="10" value={form.priority} onChange={(e) => setForm({ ...form, priority: e.target.value })} />
        </div>
        <div className="space-y-1">
          <Label className="text-xs">Destination Type</Label>
          <Select value={form.destination_type} onValueChange={(v) => setForm({ ...form, destination_type: v as DIDRoute["destination_type"], destination_value: "" })}>
            <SelectTrigger><SelectValue /></SelectTrigger>
            <SelectContent>
              <SelectItem value="ai_agent">AI Agent</SelectItem>
              <SelectItem value="queue">Queue</SelectItem>
              <SelectItem value="agent">Agent</SelectItem>
            </SelectContent>
          </Select>
        </div>
        <div className="space-y-1">
          <Label className="text-xs">Destination Value</Label>
          <DestinationValueSelect
            destinationType={form.destination_type}
            value={form.destination_value}
            onChange={(v) => setForm({ ...form, destination_value: v })}
            aiAgents={aiAgents}
            queues={queues}
            agentDirectory={agentDirectory}
          />
        </div>
        <div className="col-span-2 flex items-center gap-2">
          <Switch checked={form.enabled} onCheckedChange={(v) => setForm({ ...form, enabled: v })} />
          <Label className="text-xs">Enabled</Label>
        </div>
      </div>
      <div className="flex gap-2">
        <Button size="sm" onClick={onSubmit} disabled={!form.did_number || !form.destination_value}>Create</Button>
        <Button size="sm" variant="ghost" onClick={onCancel}>Cancel</Button>
      </div>
    </div>
  );
}

/* ── Trunk Form ── */

function TrunkFormFields({ form, setForm }: {
  form: typeof emptyTrunkForm;
  setForm: (f: typeof emptyTrunkForm) => void;
}) {
  return (
    <div className="grid grid-cols-2 gap-3">
      <div className="space-y-1">
        <Label className="text-xs">Name</Label>
        <Input placeholder="Trunk name" value={form.name} onChange={(e) => setForm({ ...form, name: e.target.value })} />
      </div>
      <div className="space-y-1">
        <Label className="text-xs">Address</Label>
        <Input placeholder="SIP address (IP or hostname)" value={form.address} onChange={(e) => setForm({ ...form, address: e.target.value })} />
      </div>
      <div className="space-y-1">
        <Label className="text-xs">Port</Label>
        <Input placeholder="5060" value={form.port} onChange={(e) => setForm({ ...form, port: e.target.value })} />
      </div>
      <div className="space-y-1">
        <Label className="text-xs">Transport</Label>
        <Select value={form.transport} onValueChange={(v) => v && setForm({ ...form, transport: v })}>
          <SelectTrigger><SelectValue /></SelectTrigger>
          <SelectContent>
            <SelectItem value="udp">UDP</SelectItem>
            <SelectItem value="tcp">TCP</SelectItem>
            <SelectItem value="tls">TLS</SelectItem>
          </SelectContent>
        </Select>
      </div>
      <div className="space-y-1">
        <Label className="text-xs">Trunk Type</Label>
        <Select value={form.trunk_type} onValueChange={(v) => v && setForm({ ...form, trunk_type: v })}>
          <SelectTrigger><SelectValue /></SelectTrigger>
          <SelectContent>
            <SelectItem value="direct">Direct (B2BUA)</SelectItem>
            <SelectItem value="siprec">SIPREC (Observer)</SelectItem>
          </SelectContent>
        </Select>
      </div>
      <div className="space-y-1">
        <Label className="text-xs">Security Policy</Label>
        <Select value={form.security_policy} onValueChange={(v) => v && setForm({ ...form, security_policy: v })}>
          <SelectTrigger><SelectValue /></SelectTrigger>
          <SelectContent>
            <SelectItem value="strict">Strict</SelectItem>
            <SelectItem value="permissive">Permissive</SelectItem>
            <SelectItem value="disabled">Disabled</SelectItem>
          </SelectContent>
        </Select>
      </div>
      <div className="col-span-2 rounded-md border p-3 space-y-3">
        <div className="flex items-center gap-2">
          <Switch checked={form.register} onCheckedChange={(v) => setForm({ ...form, register: v })} />
          <Label className="text-xs font-medium">Register with this trunk</Label>
        </div>
        {form.register && (
          <div className="grid grid-cols-2 gap-3">
            <div className="space-y-1">
              <Label className="text-xs">Register As (Line Number)</Label>
              <Input placeholder="1001" value={form.username} onChange={(e) => setForm({ ...form, username: e.target.value })} />
            </div>
            <div className="space-y-1">
              <Label className="text-xs">Password</Label>
              <Input type="password" placeholder="Leave empty for blind registration" value={form.password} onChange={(e) => setForm({ ...form, password: e.target.value })} />
            </div>
          </div>
        )}
      </div>
      {!form.register && (
        <>
          <div className="space-y-1">
            <Label className="text-xs">Username</Label>
            <Input placeholder="SIP username" value={form.username} onChange={(e) => setForm({ ...form, username: e.target.value })} />
          </div>
          <div className="space-y-1">
            <Label className="text-xs">Password</Label>
            <Input type="password" placeholder="SIP password" value={form.password} onChange={(e) => setForm({ ...form, password: e.target.value })} />
          </div>
        </>
      )}
      <div className="space-y-1">
        <Label className="text-xs">Caller ID</Label>
        <Input placeholder="Outbound caller ID" value={form.caller_id} onChange={(e) => setForm({ ...form, caller_id: e.target.value })} />
      </div>
      <div className="space-y-1">
        <Label className="text-xs">Codecs</Label>
        <Input placeholder="PCMU,PCMA,G722" value={form.codecs} onChange={(e) => setForm({ ...form, codecs: e.target.value })} />
      </div>
      <div className="space-y-1">
        <Label className="text-xs">Auth Realm</Label>
        <Input placeholder="Authentication realm" value={form.auth_realm} onChange={(e) => setForm({ ...form, auth_realm: e.target.value })} />
      </div>
      <div className="space-y-1">
        <Label className="text-xs">Auth User</Label>
        <Input placeholder="Authentication username" value={form.auth_user} onChange={(e) => setForm({ ...form, auth_user: e.target.value })} />
      </div>
      <div className="flex items-center gap-6 col-span-2 pt-2">
        <div className="flex items-center gap-2">
          <Switch checked={form.tls_enabled} onCheckedChange={(v) => setForm({ ...form, tls_enabled: v })} />
          <Label className="text-xs">TLS</Label>
        </div>
        <div className="flex items-center gap-2">
          <Switch checked={form.srtp_enabled} onCheckedChange={(v) => setForm({ ...form, srtp_enabled: v })} />
          <Label className="text-xs">SRTP</Label>
        </div>
      </div>
    </div>
  );
}

function TrunkFormCard({ form, setForm, onSubmit, onCancel, submitLabel, disabled }: {
  form: typeof emptyTrunkForm;
  setForm: (f: typeof emptyTrunkForm) => void;
  onSubmit: () => void;
  onCancel: () => void;
  submitLabel: string;
  disabled: boolean;
}) {
  return (
    <div className="rounded-lg border bg-card p-4 space-y-3">
      <TrunkFormFields form={form} setForm={setForm} />
      <div className="flex gap-2">
        <Button size="sm" onClick={onSubmit} disabled={disabled}>{submitLabel}</Button>
        <Button size="sm" variant="ghost" onClick={onCancel}>Cancel</Button>
      </div>
    </div>
  );
}

/* ── Destination Select ── */

interface DestinationSelectProps {
  destinationType: string;
  value: string;
  onChange: (v: string) => void;
  aiAgents: { agent_id: string; name: string }[];
  queues: { name: string }[];
  agentDirectory: { id: string; name: string }[];
}

function DestinationValueSelect({ destinationType, value, onChange, aiAgents, queues, agentDirectory }: DestinationSelectProps) {
  if (destinationType === "ai_agent") {
    return (
      <Select value={value} onValueChange={(v) => v && onChange(v)}>
        <SelectTrigger><SelectValue placeholder="Select AI agent" /></SelectTrigger>
        <SelectContent>
          {aiAgents.length === 0 ? (
            <SelectItem value="_none" disabled>No deployed agents</SelectItem>
          ) : (
            aiAgents.map((a) => (
              <SelectItem key={a.agent_id} value={a.agent_id}>{a.name}</SelectItem>
            ))
          )}
        </SelectContent>
      </Select>
    );
  }

  if (destinationType === "queue") {
    return (
      <Select value={value} onValueChange={(v) => v && onChange(v)}>
        <SelectTrigger><SelectValue placeholder="Select queue" /></SelectTrigger>
        <SelectContent>
          {queues.length === 0 ? (
            <SelectItem value="_none" disabled>No queues available</SelectItem>
          ) : (
            queues.map((q) => (
              <SelectItem key={q.name} value={q.name}>{q.name}</SelectItem>
            ))
          )}
        </SelectContent>
      </Select>
    );
  }

  if (destinationType === "agent") {
    return (
      <Select value={value} onValueChange={(v) => v && onChange(v)}>
        <SelectTrigger><SelectValue placeholder="Select agent" /></SelectTrigger>
        <SelectContent>
          {agentDirectory.length === 0 ? (
            <SelectItem value="_none" disabled>No agents available</SelectItem>
          ) : (
            agentDirectory.map((a) => (
              <SelectItem key={a.id} value={a.id}>{a.name}</SelectItem>
            ))
          )}
        </SelectContent>
      </Select>
    );
  }

  return <Input placeholder="Destination value" value={value} onChange={(e) => onChange(e.target.value)} />;
}

function ResolvedDestination({ destinationType, value, aiAgents, agentDirectory }: Omit<DestinationSelectProps, "onChange">) {
  if (destinationType === "ai_agent") {
    const agent = aiAgents.find((a) => a.agent_id === value);
    return <span className="font-medium">{agent ? agent.name : value}</span>;
  }
  if (destinationType === "agent") {
    const agent = agentDirectory.find((a) => a.id === value);
    return <span className="font-medium">{agent ? agent.name : value}</span>;
  }
  return <span className="font-medium">{value}</span>;
}
