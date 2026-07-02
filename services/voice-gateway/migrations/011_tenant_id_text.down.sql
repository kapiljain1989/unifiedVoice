-- Revert tenant_id columns back to UUID with FK constraints

DROP INDEX IF EXISTS idx_sip_trunk_acl_tenant;
DROP INDEX IF EXISTS idx_sip_security_log_tenant;
DROP INDEX IF EXISTS idx_sip_trunks_tenant;
DROP INDEX IF EXISTS idx_did_routes_tenant;

ALTER TABLE sip_trunk_acl DROP COLUMN IF EXISTS tenant_id;
ALTER TABLE sip_security_log DROP COLUMN IF EXISTS tenant_id;

ALTER TABLE users ALTER COLUMN tenant_id TYPE UUID USING tenant_id::uuid;
ALTER TABLE agents ALTER COLUMN tenant_id TYPE UUID USING tenant_id::uuid;
ALTER TABLE sip_trunks ALTER COLUMN tenant_id TYPE UUID USING tenant_id::uuid;
ALTER TABLE did_routes ALTER COLUMN tenant_id TYPE UUID USING tenant_id::uuid;
ALTER TABLE calls ALTER COLUMN tenant_id TYPE UUID USING tenant_id::uuid;
ALTER TABLE call_recordings ALTER COLUMN tenant_id TYPE UUID USING tenant_id::uuid;
ALTER TABLE webhooks ALTER COLUMN tenant_id TYPE UUID USING tenant_id::uuid;
ALTER TABLE ivr_flows ALTER COLUMN tenant_id TYPE UUID USING tenant_id::uuid;

ALTER TABLE users ADD CONSTRAINT users_tenant_id_fkey FOREIGN KEY (tenant_id) REFERENCES tenants(id);
ALTER TABLE agents ADD CONSTRAINT agents_tenant_id_fkey FOREIGN KEY (tenant_id) REFERENCES tenants(id);
ALTER TABLE sip_trunks ADD CONSTRAINT sip_trunks_tenant_id_fkey FOREIGN KEY (tenant_id) REFERENCES tenants(id);
ALTER TABLE did_routes ADD CONSTRAINT did_routes_tenant_id_fkey FOREIGN KEY (tenant_id) REFERENCES tenants(id);
ALTER TABLE calls ADD CONSTRAINT calls_tenant_id_fkey FOREIGN KEY (tenant_id) REFERENCES tenants(id);
ALTER TABLE call_recordings ADD CONSTRAINT call_recordings_tenant_id_fkey FOREIGN KEY (tenant_id) REFERENCES tenants(id);
ALTER TABLE webhooks ADD CONSTRAINT webhooks_tenant_id_fkey FOREIGN KEY (tenant_id) REFERENCES tenants(id);
ALTER TABLE ivr_flows ADD CONSTRAINT ivr_flows_tenant_id_fkey FOREIGN KEY (tenant_id) REFERENCES tenants(id);
