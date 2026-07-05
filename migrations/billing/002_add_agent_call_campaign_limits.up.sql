UPDATE plans SET limits = limits || '{"agent_minutes": 60, "call_minutes": 120, "campaign_minutes": 30}'::jsonb
WHERE plan_id = 'free';

UPDATE plans SET limits = limits || '{"agent_minutes": 6000, "call_minutes": 12000, "campaign_minutes": 3000}'::jsonb
WHERE plan_id = 'pro';

UPDATE plans SET limits = limits || '{"agent_minutes": 100000, "call_minutes": 200000, "campaign_minutes": 50000}'::jsonb
WHERE plan_id = 'enterprise';
