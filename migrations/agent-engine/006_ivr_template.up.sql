-- IVR System template: voice menu with DTMF input, AI routing, and call transfer
INSERT INTO agent_templates (template_id, name, description, category, graph_data, is_active, sort_order)
VALUES (
    '01TMPL0IVRSYSTEM0000',
    'IVR System',
    'Interactive Voice Response system with AI-powered menu. Callers hear a greeting, press digits to navigate, and get routed to the right department or AI agent.',
    'voice',
    '{
        "nodes": [
            {
                "id": "voiceTrigger_1",
                "type": "voiceTrigger",
                "position": {"x": 50, "y": 300},
                "data": {
                    "label": "Incoming Call",
                    "config": {"protocol": "websocket", "auth": "jwt"}
                }
            },
            {
                "id": "stt_1",
                "type": "stt",
                "position": {"x": 300, "y": 300},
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
                "id": "tts_1",
                "type": "tts",
                "position": {"x": 300, "y": 100},
                "data": {
                    "label": "Text to Speech",
                    "config": {
                        "provider": "piper",
                        "voice": "en_US-lessac-medium",
                        "speed": 1.0,
                        "format": "pcm_s16le",
                        "credential_id": ""
                    }
                }
            },
            {
                "id": "textTemplate_greeting",
                "type": "textTemplate",
                "position": {"x": 550, "y": 100},
                "data": {
                    "label": "Welcome Greeting",
                    "config": {
                        "template": "Thank you for calling. For sales, press 1. For support, press 2. For billing, press 3. To speak with an agent, press 0. Or simply tell me how I can help you.",
                        "output_variable": "greeting_text"
                    }
                }
            },
            {
                "id": "outputVoice_greeting",
                "type": "outputVoice",
                "position": {"x": 800, "y": 100},
                "data": {
                    "label": "Play Greeting",
                    "config": {
                        "source_variable": "greeting_text"
                    }
                }
            },
            {
                "id": "dtmf_1",
                "type": "dtmf",
                "position": {"x": 550, "y": 300},
                "data": {
                    "label": "Collect DTMF",
                    "config": {
                        "max_digits": 1,
                        "timeout_s": 10,
                        "finish_on_key": "#",
                        "prompt": "Please press a number to continue.",
                        "variable_name": "menu_choice"
                    }
                }
            },
            {
                "id": "conversationMemory_1",
                "type": "conversationMemory",
                "position": {"x": 550, "y": 500},
                "data": {
                    "label": "Conversation Memory",
                    "config": {
                        "strategy": "sliding_window",
                        "max_tokens": 4096
                    }
                }
            },
            {
                "id": "llmBrain_1",
                "type": "llmBrain",
                "position": {"x": 800, "y": 300},
                "data": {
                    "label": "IVR Agent",
                    "config": {
                        "provider": "",
                        "model": "",
                        "system_prompt": "You are an IVR (Interactive Voice Response) assistant. The caller''s DTMF input is stored in the variable ''menu_choice''.\n\nRouting rules:\n- If menu_choice is ''1'': Say \"Connecting you to Sales\" and use the transfer_call tool to transfer to the sales department.\n- If menu_choice is ''2'': Say \"Connecting you to Support\" and use the transfer_call tool to transfer to support.\n- If menu_choice is ''3'': Say \"Connecting you to Billing\" and use the transfer_call tool to transfer to billing.\n- If menu_choice is ''0'': Say \"Please hold while I connect you to a live agent\" and use the transfer_call tool.\n- If the caller spoke instead of pressing digits, understand their intent and route accordingly.\n- If the input is unclear, politely ask them to try again.\n\nKeep all responses short and spoken-friendly. You are on a phone call.",
                        "temperature": 0.3,
                        "max_tokens": 200,
                        "tools_enabled": true,
                        "credential_id": ""
                    }
                }
            },
            {
                "id": "callTransfer_1",
                "type": "callTransfer",
                "position": {"x": 1050, "y": 200},
                "data": {
                    "label": "Transfer Call",
                    "config": {
                        "mode": "attended",
                        "credential_id": ""
                    }
                }
            },
            {
                "id": "outputVoice_response",
                "type": "outputVoice",
                "position": {"x": 1050, "y": 400},
                "data": {
                    "label": "Voice Response",
                    "config": {
                        "source_variable": "llm_response"
                    }
                }
            },
            {
                "id": "outputEnd_1",
                "type": "outputEnd",
                "position": {"x": 1300, "y": 300},
                "data": {
                    "label": "End Call",
                    "config": {
                        "message": ""
                    }
                }
            }
        ],
        "edges": [
            {"id": "e1", "source": "voiceTrigger_1", "target": "stt_1", "type": "audio"},
            {"id": "e2", "source": "stt_1", "target": "dtmf_1", "type": "text"},
            {"id": "e3", "source": "textTemplate_greeting", "target": "outputVoice_greeting", "type": "text"},
            {"id": "e4", "source": "tts_1", "target": "outputVoice_greeting", "type": "audio"},
            {"id": "e5", "source": "dtmf_1", "target": "llmBrain_1", "type": "text"},
            {"id": "e6", "source": "conversationMemory_1", "target": "llmBrain_1", "type": "text"},
            {"id": "e7", "source": "llmBrain_1", "target": "callTransfer_1", "type": "text"},
            {"id": "e8", "source": "llmBrain_1", "target": "outputVoice_response", "type": "text"},
            {"id": "e9", "source": "tts_1", "target": "outputVoice_response", "type": "audio"},
            {"id": "e10", "source": "outputVoice_response", "target": "outputEnd_1", "type": "text"}
        ],
        "viewport": {"x": 0, "y": 0, "zoom": 0.7}
    }'::jsonb,
    true,
    4
)
ON CONFLICT (template_id) DO UPDATE SET
    graph_data = EXCLUDED.graph_data,
    description = EXCLUDED.description,
    name = EXCLUDED.name;
