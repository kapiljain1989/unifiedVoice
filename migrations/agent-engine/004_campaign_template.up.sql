-- Seed: Outbound Campaign agent template
INSERT INTO agent_templates (template_id, name, description, category, graph_data, is_active, sort_order)
VALUES (
    '01J5CAMPAIGN0TEMPLATE',
    'Outbound Campaign',
    'Automated outbound dialer that fetches prospects from a database, calls each one, runs a conversation, and updates their status. Use with the Campaign Runner.',
    'outbound',
    '{
        "nodes": [
            {
                "id": "trigger-1",
                "type": "voiceTrigger",
                "position": {"x": 50, "y": 250},
                "data": {
                    "label": "Campaign Trigger",
                    "config": {"protocol": "websocket", "auth": "jwt"}
                }
            },
            {
                "id": "db-fetch-1",
                "type": "database",
                "position": {"x": 300, "y": 150},
                "data": {
                    "label": "Fetch Next Prospect",
                    "config": {
                        "credential_id": "",
                        "mode": "saved_query",
                        "saved_query_id": "",
                        "params": {"status": "new", "limit": "1"}
                    }
                }
            },
            {
                "id": "dial-1",
                "type": "outboundDial",
                "position": {"x": 550, "y": 250},
                "data": {
                    "label": "Dial Prospect",
                    "config": {
                        "credential_id": "",
                        "caller_id": "",
                        "dial_timeout_s": 30,
                        "retries": 0,
                        "machine_detection": true
                    }
                }
            },
            {
                "id": "stt-1",
                "type": "stt",
                "position": {"x": 800, "y": 150},
                "data": {
                    "label": "Speech to Text",
                    "config": {
                        "provider": "whisper",
                        "model": "large-v3",
                        "language": "en",
                        "vad_sensitivity": 0.5,
                        "credential_id": ""
                    }
                }
            },
            {
                "id": "memory-1",
                "type": "conversationMemory",
                "position": {"x": 800, "y": 50},
                "data": {
                    "label": "Conversation Memory",
                    "config": {
                        "strategy": "sliding_window",
                        "max_tokens": 4096
                    }
                }
            },
            {
                "id": "llm-1",
                "type": "llmBrain",
                "position": {"x": 1050, "y": 250},
                "data": {
                    "label": "Sales Agent AI",
                    "config": {
                        "provider": "anthropic",
                        "model": "claude-sonnet-4-20250514",
                        "system_prompt": "You are an outbound sales representative. You are calling a prospect to introduce our services. Be professional, friendly, and concise. If the prospect is interested, qualify them by asking about their needs, timeline, and budget. If they are not interested, thank them politely and end the call. Track the call outcome: interested, not_interested, callback_requested, no_answer, or voicemail.",
                        "temperature": 0.7,
                        "max_tokens": 300,
                        "tools_enabled": true,
                        "credential_id": ""
                    }
                }
            },
            {
                "id": "tts-1",
                "type": "tts",
                "position": {"x": 1300, "y": 250},
                "data": {
                    "label": "Text to Speech",
                    "config": {
                        "provider": "kokoro",
                        "voice": "af_heart",
                        "speed": 1.0,
                        "format": "pcm_s16le",
                        "credential_id": ""
                    }
                }
            },
            {
                "id": "db-update-1",
                "type": "database",
                "position": {"x": 1300, "y": 450},
                "data": {
                    "label": "Update Prospect Status",
                    "config": {
                        "credential_id": "",
                        "mode": "saved_query",
                        "saved_query_id": "",
                        "params": {}
                    }
                }
            }
        ],
        "edges": [
            {"id": "e-trigger-db", "source": "trigger-1", "target": "db-fetch-1", "type": "text"},
            {"id": "e-db-dial", "source": "db-fetch-1", "target": "dial-1", "type": "text"},
            {"id": "e-dial-stt", "source": "dial-1", "target": "stt-1", "type": "audio"},
            {"id": "e-stt-llm", "source": "stt-1", "target": "llm-1", "type": "text"},
            {"id": "e-memory-llm", "source": "memory-1", "target": "llm-1", "type": "text"},
            {"id": "e-llm-tts", "source": "llm-1", "target": "tts-1", "type": "text"},
            {"id": "e-llm-update", "source": "llm-1", "target": "db-update-1", "type": "tool"},
            {"id": "e-tts-dial", "source": "tts-1", "target": "dial-1", "type": "audio"}
        ],
        "viewport": {"x": 0, "y": 0, "zoom": 0.8}
    }'::jsonb,
    true,
    10
)
ON CONFLICT (template_id) DO UPDATE SET
    graph_data = EXCLUDED.graph_data,
    description = EXCLUDED.description;
