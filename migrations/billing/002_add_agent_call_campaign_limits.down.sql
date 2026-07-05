UPDATE plans SET limits = limits - 'agent_minutes' - 'call_minutes' - 'campaign_minutes'
WHERE plan_id IN ('free', 'pro', 'enterprise');
