"use client";

import { useState } from "react";
import { Plus, Trash2, Pencil, Phone, Route, Zap, Loader2 } from "lucide-react";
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
import { useTrunks, useDIDRoutes, useTrunkMutations, useDIDRouteMutations } from "@/hooks/use-console";
import { testTrunk } from "@/lib/api/console";
import type { SIPTrunk, DIDRoute } from "@/lib/api/console-types";

const emptyTrunkForm = {
  name: "", address: "", port: "5060", transport: "udp", trunk_type: "direct",
  security_policy: "strict", register: false, username: "", caller_id: "",
  codecs: "PCMU,PCMA,G722", auth_realm: "", auth_user: "",
  password: "", tls_enabled: false, srtp_enabled: false,
};

const emptyRouteForm = {
  did_number: "", trunk_id: "", destination_type: "queue" as DIDRoute["destination_type"],
  destination_value: "", match_type: "exact",
};

export default function TelephonySettingsPage() {
  const { data: trunks = [], isLoading: trunksLoading } = useTrunks();
  const { data: routes = [], isLoading: routesLoading } = useDIDRoutes();
  const trunkMut = useTrunkMutations();
  const routeMut = useDIDRouteMutations();

  const [showAddTrunk, setShowAddTrunk] = useState(false);
  const [showAddRoute, setShowAddRoute] = useState(false);
  const [trunkForm, setTrunkForm] = useState(emptyTrunkForm);
  const [routeForm, setRouteForm] = useState(emptyRouteForm);

  // Edit state
  const [editTrunk, setEditTrunk] = useState<SIPTrunk | null>(null);
  const [editRoute, setEditRoute] = useState<DIDRoute | null>(null);
  const [editTrunkForm, setEditTrunkForm] = useState(emptyTrunkForm);
  const [editRouteForm, setEditRouteForm] = useState(emptyRouteForm);

  // Test state
  const [testingId, setTestingId] = useState<string | null>(null);
  const [testResult, setTestResult] = useState<Record<string, { reachable: boolean; latency_ms: number; error?: string }>>({});

  // Delete confirmation
  const [deleteTrunkId, setDeleteTrunkId] = useState<string | null>(null);
  const [deleteRouteId, setDeleteRouteId] = useState<string | null>(null);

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
      } as Partial<DIDRoute>,
    });
    setEditRoute(null);
  }

  function openEditRoute(r: DIDRoute) {
    setEditRouteForm({
      did_number: r.did_number, trunk_id: r.trunk_id || "",
      destination_type: r.destination_type, destination_value: r.destination_value,
      match_type: "exact",
    });
    setEditRoute(r);
  }

  return (
    <div className="space-y-8">
      <div>
        <h1 className="text-2xl font-semibold tracking-tight">Telephony Settings</h1>
        <p className="text-sm text-muted-foreground">Manage SIP trunks, SIPREC observers, and DID routing</p>
      </div>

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
                <th className="px-4 py-3 text-left font-medium">Port</th>
                <th className="px-4 py-3 text-left font-medium">Type</th>
                <th className="px-4 py-3 text-left font-medium">Transport</th>
                <th className="px-4 py-3 text-left font-medium">Security</th>
                <th className="px-4 py-3 text-left font-medium">Status</th>
                <th className="px-4 py-3 text-right font-medium">Actions</th>
              </tr>
            </thead>
            <tbody>
              {trunksLoading ? (
                <tr><td colSpan={8} className="px-4 py-8 text-center text-muted-foreground">Loading...</td></tr>
              ) : trunks.length === 0 ? (
                <tr><td colSpan={8} className="px-4 py-8 text-center text-muted-foreground">No SIP trunks configured</td></tr>
              ) : (
                trunks.map((t) => (
                  <tr key={t.id} className="border-b last:border-0">
                    <td className="px-4 py-3 font-medium">{t.name}</td>
                    <td className="px-4 py-3 font-mono text-xs">{t.address}</td>
                    <td className="px-4 py-3">{t.port}</td>
                    <td className="px-4 py-3">
                      <Badge variant={t.trunk_type === "siprec" ? "secondary" : "outline"}>
                        {t.trunk_type || "direct"}
                      </Badge>
                    </td>
                    <td className="px-4 py-3 text-xs">{t.transport || "udp"}</td>
                    <td className="px-4 py-3 text-xs">{t.security_policy}</td>
                    <td className="px-4 py-3">
                      <span className={`text-xs font-medium ${t.status === "active" ? "text-emerald-500" : "text-muted-foreground"}`}>
                        {t.status}
                      </span>
                      {testResult[t.id] && (
                        <span className={`ml-2 text-xs ${testResult[t.id].reachable ? "text-emerald-500" : "text-destructive"}`}>
                          {testResult[t.id].reachable ? `reachable (${testResult[t.id].latency_ms}ms)` : "unreachable"}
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
                ))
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

        {showAddRoute && (
          <div className="rounded-lg border bg-card p-4 space-y-3">
            <div className="grid grid-cols-2 gap-3">
              <div className="space-y-1">
                <Label className="text-xs">DID Pattern</Label>
                <Input placeholder="+15551234567 or *" value={routeForm.did_number} onChange={(e) => setRouteForm({ ...routeForm, did_number: e.target.value })} />
              </div>
              <div className="space-y-1">
                <Label className="text-xs">Match Type</Label>
                <Select value={routeForm.match_type} onValueChange={(v) => v && setRouteForm({ ...routeForm, match_type: v })}>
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
                <Select value={routeForm.trunk_id || ""} onValueChange={(v) => v && setRouteForm({ ...routeForm, trunk_id: v })}>
                  <SelectTrigger><SelectValue placeholder="Select trunk" /></SelectTrigger>
                  <SelectContent>
                    {trunks.map((t) => (
                      <SelectItem key={t.id} value={t.id}>{t.name}</SelectItem>
                    ))}
                  </SelectContent>
                </Select>
              </div>
              <div className="space-y-1">
                <Label className="text-xs">Destination Type</Label>
                <Select value={routeForm.destination_type} onValueChange={(v) => setRouteForm({ ...routeForm, destination_type: v as DIDRoute["destination_type"] })}>
                  <SelectTrigger><SelectValue /></SelectTrigger>
                  <SelectContent>
                    <SelectItem value="queue">Queue</SelectItem>
                    <SelectItem value="agent">Agent</SelectItem>
                    <SelectItem value="ai_agent">AI Agent</SelectItem>
                  </SelectContent>
                </Select>
              </div>
              <div className="col-span-2 space-y-1">
                <Label className="text-xs">Destination Value</Label>
                <Input placeholder="Queue name, agent ID, or AI agent ID" value={routeForm.destination_value} onChange={(e) => setRouteForm({ ...routeForm, destination_value: e.target.value })} />
              </div>
            </div>
            <div className="flex gap-2">
              <Button size="sm" onClick={handleCreateRoute} disabled={!routeForm.did_number || !routeForm.destination_value}>Create</Button>
              <Button size="sm" variant="ghost" onClick={() => setShowAddRoute(false)}>Cancel</Button>
            </div>
          </div>
        )}

        <div className="rounded-lg border bg-card">
          <table className="w-full text-sm">
            <thead>
              <tr className="border-b text-muted-foreground">
                <th className="px-4 py-3 text-left font-medium">DID Pattern</th>
                <th className="px-4 py-3 text-left font-medium">Trunk</th>
                <th className="px-4 py-3 text-left font-medium">Destination</th>
                <th className="px-4 py-3 text-left font-medium">Value</th>
                <th className="px-4 py-3 text-left font-medium">Status</th>
                <th className="px-4 py-3 text-right font-medium">Actions</th>
              </tr>
            </thead>
            <tbody>
              {routesLoading ? (
                <tr><td colSpan={6} className="px-4 py-8 text-center text-muted-foreground">Loading...</td></tr>
              ) : routes.length === 0 ? (
                <tr><td colSpan={6} className="px-4 py-8 text-center text-muted-foreground">No DID routes configured</td></tr>
              ) : (
                routes.map((r) => (
                  <tr key={r.id} className="border-b last:border-0">
                    <td className="px-4 py-3 font-mono text-xs">{r.did_pattern || r.did_number}</td>
                    <td className="px-4 py-3 text-xs">{trunks.find((t) => t.id === r.trunk_id)?.name || r.trunk_id || "any"}</td>
                    <td className="px-4 py-3">
                      <Badge variant={
                        r.destination_type === "ai_agent" ? "default" :
                        r.destination_type === "agent" ? "secondary" : "outline"
                      }>
                        {r.destination_type}
                      </Badge>
                    </td>
                    <td className="px-4 py-3 text-xs font-mono">{r.destination_value}</td>
                    <td className="px-4 py-3">
                      <span className={`text-xs ${r.status === "active" ? "text-emerald-500" : "text-muted-foreground"}`}>
                        {r.status || "active"}
                      </span>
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
              <Label className="text-xs">Trunk</Label>
              <Select value={editRouteForm.trunk_id} onValueChange={(v) => v && setEditRouteForm({ ...editRouteForm, trunk_id: v })}>
                <SelectTrigger><SelectValue placeholder="Select trunk" /></SelectTrigger>
                <SelectContent>
                  {trunks.map((t) => (
                    <SelectItem key={t.id} value={t.id}>{t.name}</SelectItem>
                  ))}
                </SelectContent>
              </Select>
            </div>
            <div className="space-y-1">
              <Label className="text-xs">Destination Type</Label>
              <Select value={editRouteForm.destination_type} onValueChange={(v) => setEditRouteForm({ ...editRouteForm, destination_type: v as DIDRoute["destination_type"] })}>
                <SelectTrigger><SelectValue /></SelectTrigger>
                <SelectContent>
                  <SelectItem value="queue">Queue</SelectItem>
                  <SelectItem value="agent">Agent</SelectItem>
                  <SelectItem value="ai_agent">AI Agent</SelectItem>
                </SelectContent>
              </Select>
            </div>
            <div className="space-y-1">
              <Label className="text-xs">Destination Value</Label>
              <Input value={editRouteForm.destination_value} onChange={(e) => setEditRouteForm({ ...editRouteForm, destination_value: e.target.value })} />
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
              Are you sure you want to delete this trunk? This will also affect any DID routes associated with it.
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
      <div className="space-y-1">
        <Label className="text-xs">Username</Label>
        <Input placeholder="SIP username" value={form.username} onChange={(e) => setForm({ ...form, username: e.target.value })} />
      </div>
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
      <div className="space-y-1">
        <Label className="text-xs">Password</Label>
        <Input type="password" placeholder="SIP registration password" value={form.password} onChange={(e) => setForm({ ...form, password: e.target.value })} />
      </div>
      <div className="flex items-center gap-6 col-span-2 pt-2">
        <div className="flex items-center gap-2">
          <Switch checked={form.register} onCheckedChange={(v) => setForm({ ...form, register: v })} />
          <Label className="text-xs">Register</Label>
        </div>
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
