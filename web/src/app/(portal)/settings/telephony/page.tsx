"use client";

import { useState } from "react";
import { Plus, Trash2, Pencil, Phone, Route } from "lucide-react";
import { Button } from "@/components/ui/button";
import { Input } from "@/components/ui/input";
import {
  Select,
  SelectContent,
  SelectItem,
  SelectTrigger,
  SelectValue,
} from "@/components/ui/select";
import { useTrunks, useDIDRoutes, useTrunkMutations, useDIDRouteMutations } from "@/hooks/use-console";
import type { SIPTrunk, DIDRoute } from "@/lib/api/console-types";

export default function TelephonySettingsPage() {
  const { data: trunks = [], isLoading: trunksLoading } = useTrunks();
  const { data: routes = [], isLoading: routesLoading } = useDIDRoutes();
  const trunkMut = useTrunkMutations();
  const routeMut = useDIDRouteMutations();

  const [showAddTrunk, setShowAddTrunk] = useState(false);
  const [showAddRoute, setShowAddRoute] = useState(false);
  const [trunkForm, setTrunkForm] = useState({ name: "", address: "", port: "5060", trunk_type: "direct", security_policy: "strict" });
  const [routeForm, setRouteForm] = useState({ did_number: "", trunk_id: "", destination_type: "queue" as DIDRoute["destination_type"], destination_value: "" });

  async function handleCreateTrunk() {
    await trunkMut.create.mutateAsync({
      name: trunkForm.name,
      address: trunkForm.address,
      port: parseInt(trunkForm.port),
      trunk_type: trunkForm.trunk_type,
      security_policy: trunkForm.security_policy,
    });
    setTrunkForm({ name: "", address: "", port: "5060", trunk_type: "direct", security_policy: "strict" });
    setShowAddTrunk(false);
  }

  async function handleCreateRoute() {
    await routeMut.create.mutateAsync({
      did_number: routeForm.did_number,
      trunk_id: routeForm.trunk_id,
      destination_type: routeForm.destination_type,
      destination_value: routeForm.destination_value,
    });
    setRouteForm({ did_number: "", trunk_id: "", destination_type: "queue", destination_value: "" });
    setShowAddRoute(false);
  }

  return (
    <div className="space-y-8">
      <div>
        <h1 className="text-2xl font-semibold tracking-tight">Telephony Settings</h1>
        <p className="text-sm text-muted-foreground">Manage SIP trunks and DID routing</p>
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
          <div className="rounded-lg border bg-card p-4 space-y-3">
            <div className="grid grid-cols-2 gap-3">
              <Input placeholder="Trunk name" value={trunkForm.name} onChange={(e) => setTrunkForm({ ...trunkForm, name: e.target.value })} />
              <Input placeholder="SIP address (IP or hostname)" value={trunkForm.address} onChange={(e) => setTrunkForm({ ...trunkForm, address: e.target.value })} />
              <Input placeholder="Port" value={trunkForm.port} onChange={(e) => setTrunkForm({ ...trunkForm, port: e.target.value })} />
              <Select value={trunkForm.trunk_type} onValueChange={(v) => v && setTrunkForm({ ...trunkForm, trunk_type: v })}>
                <SelectTrigger><SelectValue /></SelectTrigger>
                <SelectContent>
                  <SelectItem value="direct">Direct</SelectItem>
                  <SelectItem value="siprec">SIPREC</SelectItem>
                </SelectContent>
              </Select>
              <Select value={trunkForm.security_policy} onValueChange={(v) => v && setTrunkForm({ ...trunkForm, security_policy: v })}>
                <SelectTrigger><SelectValue /></SelectTrigger>
                <SelectContent>
                  <SelectItem value="strict">Strict</SelectItem>
                  <SelectItem value="permissive">Permissive</SelectItem>
                  <SelectItem value="disabled">Disabled</SelectItem>
                </SelectContent>
              </Select>
            </div>
            <div className="flex gap-2">
              <Button size="sm" onClick={handleCreateTrunk} disabled={!trunkForm.name || !trunkForm.address}>Create</Button>
              <Button size="sm" variant="ghost" onClick={() => setShowAddTrunk(false)}>Cancel</Button>
            </div>
          </div>
        )}

        <div className="rounded-lg border bg-card">
          <table className="w-full text-sm">
            <thead>
              <tr className="border-b text-muted-foreground">
                <th className="px-4 py-3 text-left font-medium">Name</th>
                <th className="px-4 py-3 text-left font-medium">Address</th>
                <th className="px-4 py-3 text-left font-medium">Port</th>
                <th className="px-4 py-3 text-left font-medium">Type</th>
                <th className="px-4 py-3 text-left font-medium">Security</th>
                <th className="px-4 py-3 text-left font-medium">Status</th>
                <th className="px-4 py-3 text-right font-medium">Actions</th>
              </tr>
            </thead>
            <tbody>
              {trunksLoading ? (
                <tr><td colSpan={7} className="px-4 py-8 text-center text-muted-foreground">Loading...</td></tr>
              ) : trunks.length === 0 ? (
                <tr><td colSpan={7} className="px-4 py-8 text-center text-muted-foreground">No SIP trunks configured</td></tr>
              ) : (
                trunks.map((t) => (
                  <tr key={t.id} className="border-b last:border-0">
                    <td className="px-4 py-3 font-medium">{t.name}</td>
                    <td className="px-4 py-3 font-mono text-xs">{t.address}</td>
                    <td className="px-4 py-3">{t.port}</td>
                    <td className="px-4 py-3">{t.trunk_type}</td>
                    <td className="px-4 py-3">{t.security_policy}</td>
                    <td className="px-4 py-3">
                      <span className={`text-xs font-medium ${t.status === "active" ? "text-emerald-500" : "text-muted-foreground"}`}>
                        {t.status}
                      </span>
                    </td>
                    <td className="px-4 py-3 text-right">
                      <Button
                        variant="ghost"
                        size="sm"
                        onClick={() => trunkMut.remove.mutate(t.id)}
                        className="text-destructive hover:text-destructive"
                      >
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
              <Input placeholder="DID number (e.g., +15551234567)" value={routeForm.did_number} onChange={(e) => setRouteForm({ ...routeForm, did_number: e.target.value })} />
              <Select value={routeForm.trunk_id || ""} onValueChange={(v) => v && setRouteForm({ ...routeForm, trunk_id: v })}>
                <SelectTrigger><SelectValue placeholder="Select trunk" /></SelectTrigger>
                <SelectContent>
                  {trunks.map((t) => (
                    <SelectItem key={t.id} value={t.id}>{t.name}</SelectItem>
                  ))}
                </SelectContent>
              </Select>
              <Select value={routeForm.destination_type} onValueChange={(v) => setRouteForm({ ...routeForm, destination_type: v as DIDRoute["destination_type"] })}>
                <SelectTrigger><SelectValue /></SelectTrigger>
                <SelectContent>
                  <SelectItem value="queue">Queue</SelectItem>
                  <SelectItem value="agent">Agent</SelectItem>
                  <SelectItem value="ai_agent">AI Agent</SelectItem>
                </SelectContent>
              </Select>
              <Input placeholder="Destination (queue name, agent ID, or AI agent ID)" value={routeForm.destination_value} onChange={(e) => setRouteForm({ ...routeForm, destination_value: e.target.value })} />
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
                <th className="px-4 py-3 text-left font-medium">DID Number</th>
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
                    <td className="px-4 py-3 font-mono text-xs">{r.did_number}</td>
                    <td className="px-4 py-3 text-xs">{trunks.find((t) => t.id === r.trunk_id)?.name || r.trunk_id}</td>
                    <td className="px-4 py-3">
                      <span className={`text-xs font-medium px-2 py-0.5 rounded ${
                        r.destination_type === "ai_agent" ? "bg-violet-100 text-violet-700 dark:bg-violet-500/10 dark:text-violet-400" :
                        r.destination_type === "agent" ? "bg-cyan-100 text-cyan-700 dark:bg-cyan-500/10 dark:text-cyan-400" :
                        "bg-emerald-100 text-emerald-700 dark:bg-emerald-500/10 dark:text-emerald-400"
                      }`}>
                        {r.destination_type}
                      </span>
                    </td>
                    <td className="px-4 py-3 text-xs font-mono">{r.destination_value}</td>
                    <td className="px-4 py-3">
                      <span className={`text-xs ${r.status === "active" ? "text-emerald-500" : "text-muted-foreground"}`}>
                        {r.status}
                      </span>
                    </td>
                    <td className="px-4 py-3 text-right">
                      <Button
                        variant="ghost"
                        size="sm"
                        onClick={() => routeMut.remove.mutate(r.id)}
                        className="text-destructive hover:text-destructive"
                      >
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
    </div>
  );
}
