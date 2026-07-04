-- Seed flow templates: Simple Q&A, RAG Support, Text Chatbot, Broadcast Campaign

-- 1. Simple Q&A (voice chatbot)
INSERT INTO agent_templates (template_id, name, description, category, graph_data, is_active, sort_order)
VALUES (
    '01TMPL0SIMPLEQA00000',
    'Simple Q&A',
    'Voice chatbot with speech recognition and AI responses. Connect a microphone, talk, and get spoken answers.',
    'voice',
    '{
        "nodes": [
            {
                "id": "voiceTrigger_1",
                "type": "voiceTrigger",
                "position": {"x": 50, "y": 250},
                "data": {
                    "label": "Voice Trigger",
                    "config": {"protocol": "websocket", "auth": "jwt"}
                }
            },
            {
                "id": "stt_1",
                "type": "stt",
                "position": {"x": 300, "y": 250},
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
                "id": "conversationMemory_1",
                "type": "conversationMemory",
                "position": {"x": 550, "y": 80},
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
                "position": {"x": 550, "y": 250},
                "data": {
                    "label": "AI Brain",
                    "config": {
                        "provider": "",
                        "model": "",
                        "system_prompt": "You are a helpful voice assistant. Answer questions clearly and concisely. Keep responses short since they will be spoken aloud.",
                        "temperature": 0.7,
                        "max_tokens": 300,
                        "tools_enabled": false,
                        "credential_id": ""
                    }
                }
            },
            {
                "id": "tts_1",
                "type": "tts",
                "position": {"x": 800, "y": 250},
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
            }
        ],
        "edges": [
            {"id": "e1", "source": "voiceTrigger_1", "target": "stt_1", "type": "audio"},
            {"id": "e2", "source": "stt_1", "target": "llmBrain_1", "type": "text"},
            {"id": "e3", "source": "conversationMemory_1", "target": "llmBrain_1", "type": "text"},
            {"id": "e4", "source": "llmBrain_1", "target": "tts_1", "type": "text"}
        ],
        "viewport": {"x": 0, "y": 0, "zoom": 0.85}
    }'::jsonb,
    true,
    1
)
ON CONFLICT (template_id) DO UPDATE SET
    graph_data = EXCLUDED.graph_data,
    description = EXCLUDED.description,
    name = EXCLUDED.name;

-- 2. RAG Support Agent (knowledge-based)
INSERT INTO agent_templates (template_id, name, description, category, graph_data, is_active, sort_order)
VALUES (
    '01TMPL0RAGSUPPORT000',
    'RAG Support',
    'Voice agent that retrieves answers from your knowledge base before responding. Connect a dataset for context-aware conversations.',
    'support',
    '{
        "nodes": [
            {
                "id": "voiceTrigger_1",
                "type": "voiceTrigger",
                "position": {"x": 50, "y": 250},
                "data": {
                    "label": "Voice Trigger",
                    "config": {"protocol": "websocket", "auth": "jwt"}
                }
            },
            {
                "id": "stt_1",
                "type": "stt",
                "position": {"x": 300, "y": 250},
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
                "id": "ragflow_1",
                "type": "ragflow",
                "position": {"x": 550, "y": 150},
                "data": {
                    "label": "Knowledge Base",
                    "config": {
                        "dataset_id": "",
                        "chat_id": "",
                        "fetch_mode": "chat",
                        "credential_id": ""
                    }
                }
            },
            {
                "id": "textTemplate_1",
                "type": "textTemplate",
                "position": {"x": 800, "y": 150},
                "data": {
                    "label": "Context Template",
                    "config": {
                        "template": "User question: {{user_input}}\n\nRelevant information:\n{{rag_context}}",
                        "output_variable": "prompt_context"
                    }
                }
            },
            {
                "id": "conversationMemory_1",
                "type": "conversationMemory",
                "position": {"x": 1050, "y": 80},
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
                "position": {"x": 1050, "y": 250},
                "data": {
                    "label": "Support Agent AI",
                    "config": {
                        "provider": "",
                        "model": "",
                        "system_prompt": "You are a helpful support agent. Use the provided context to answer the user''s question accurately. If the context doesn''t contain the answer, say so honestly. Keep responses concise and spoken-friendly.",
                        "temperature": 0.5,
                        "max_tokens": 400,
                        "tools_enabled": false,
                        "credential_id": ""
                    }
                }
            },
            {
                "id": "tts_1",
                "type": "tts",
                "position": {"x": 1300, "y": 250},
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
            }
        ],
        "edges": [
            {"id": "e1", "source": "voiceTrigger_1", "target": "stt_1", "type": "audio"},
            {"id": "e2", "source": "stt_1", "target": "ragflow_1", "type": "text"},
            {"id": "e3", "source": "ragflow_1", "target": "textTemplate_1", "type": "text"},
            {"id": "e4", "source": "textTemplate_1", "target": "llmBrain_1", "type": "text"},
            {"id": "e5", "source": "conversationMemory_1", "target": "llmBrain_1", "type": "text"},
            {"id": "e6", "source": "llmBrain_1", "target": "tts_1", "type": "text"}
        ],
        "viewport": {"x": 0, "y": 0, "zoom": 0.7}
    }'::jsonb,
    true,
    2
)
ON CONFLICT (template_id) DO UPDATE SET
    graph_data = EXCLUDED.graph_data,
    description = EXCLUDED.description,
    name = EXCLUDED.name;

-- 3. Text Chatbot (text-only agent)
INSERT INTO agent_templates (template_id, name, description, category, graph_data, is_active, sort_order)
VALUES (
    '01TMPL0TEXTCHATBOT00',
    'Text Chatbot',
    'Text-only conversational agent with memory. No voice — just send and receive text messages via API or WebSocket.',
    'text',
    '{
        "nodes": [
            {
                "id": "text_1",
                "type": "text",
                "position": {"x": 50, "y": 250},
                "data": {
                    "label": "Text Trigger",
                    "config": {}
                }
            },
            {
                "id": "conversationMemory_1",
                "type": "conversationMemory",
                "position": {"x": 350, "y": 80},
                "data": {
                    "label": "Conversation Memory",
                    "config": {
                        "strategy": "sliding_window",
                        "max_tokens": 8192
                    }
                }
            },
            {
                "id": "llmBrain_1",
                "type": "llmBrain",
                "position": {"x": 350, "y": 250},
                "data": {
                    "label": "AI Brain",
                    "config": {
                        "provider": "",
                        "model": "",
                        "system_prompt": "You are a helpful chat assistant. Respond clearly and helpfully to user messages.",
                        "temperature": 0.7,
                        "max_tokens": 1024,
                        "tools_enabled": false,
                        "credential_id": ""
                    }
                }
            },
            {
                "id": "outputText_1",
                "type": "outputText",
                "position": {"x": 650, "y": 250},
                "data": {
                    "label": "Text Output",
                    "config": {
                        "source_variable": "llm_response",
                        "message": ""
                    }
                }
            },
            {
                "id": "outputEnd_1",
                "type": "outputEnd",
                "position": {"x": 900, "y": 250},
                "data": {
                    "label": "End",
                    "config": {}
                }
            }
        ],
        "edges": [
            {"id": "e1", "source": "text_1", "target": "llmBrain_1", "type": "text"},
            {"id": "e2", "source": "conversationMemory_1", "target": "llmBrain_1", "type": "text"},
            {"id": "e3", "source": "llmBrain_1", "target": "outputText_1", "type": "text"},
            {"id": "e4", "source": "outputText_1", "target": "outputEnd_1", "type": "text"}
        ],
        "viewport": {"x": 0, "y": 0, "zoom": 0.9}
    }'::jsonb,
    true,
    3
)
ON CONFLICT (template_id) DO UPDATE SET
    graph_data = EXCLUDED.graph_data,
    description = EXCLUDED.description,
    name = EXCLUDED.name;

-- 4. Broadcast Campaign (SIP batch calling)
INSERT INTO agent_templates (template_id, name, description, category, graph_data, is_active, sort_order)
VALUES (
    '01TMPL0BROADCAST0000',
    'Broadcast Campaign',
    'Batch outbound dialer that fetches contacts from a knowledge base, renders a personalized message, and calls each one via SIP. Use with the Campaign Runner.',
    'outbound',
    '{
        "nodes": [
            {
                "id": "startTrigger_1",
                "type": "startTrigger",
                "position": {"x": 50, "y": 250},
                "data": {
                    "label": "Start",
                    "config": {}
                }
            },
            {
                "id": "ragflow_1",
                "type": "ragflow",
                "position": {"x": 300, "y": 150},
                "data": {
                    "label": "Contact List",
                    "config": {
                        "dataset_id": "",
                        "chat_id": "",
                        "fetch_mode": "fetch_all",
                        "credential_id": ""
                    },
                    "output_mapping": {}
                }
            },
            {
                "id": "textTemplate_1",
                "type": "textTemplate",
                "position": {"x": 550, "y": 250},
                "data": {
                    "label": "Message Template",
                    "config": {
                        "template": "Hello {{name}}, this is a courtesy call regarding your account. Please call us back at your earliest convenience. Thank you.",
                        "output_variable": "txt"
                    }
                }
            },
            {
                "id": "tts_1",
                "type": "tts",
                "position": {"x": 800, "y": 100},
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
                "id": "outputVoice_1",
                "type": "outputVoice",
                "position": {"x": 800, "y": 250},
                "data": {
                    "label": "Voice Output",
                    "config": {
                        "source_variable": "txt",
                        "message": ""
                    }
                }
            },
            {
                "id": "outboundDial_1",
                "type": "outboundDial",
                "position": {"x": 1050, "y": 250},
                "data": {
                    "label": "Outbound Dial",
                    "config": {
                        "phone_number": "",
                        "phone_number_variable": "phone",
                        "caller_id": "",
                        "trunk_id": "",
                        "dial_timeout_s": 30
                    }
                }
            },
            {
                "id": "outputEnd_1",
                "type": "outputEnd",
                "position": {"x": 1300, "y": 250},
                "data": {
                    "label": "End",
                    "config": {}
                }
            }
        ],
        "edges": [
            {"id": "e1", "source": "startTrigger_1", "target": "ragflow_1", "type": "text"},
            {"id": "e2", "source": "ragflow_1", "target": "textTemplate_1", "type": "text"},
            {"id": "e3", "source": "textTemplate_1", "target": "outputVoice_1", "type": "text"},
            {"id": "e4", "source": "tts_1", "target": "outputVoice_1", "type": "audio"},
            {"id": "e5", "source": "outputVoice_1", "target": "outboundDial_1", "type": "audio"},
            {"id": "e6", "source": "outboundDial_1", "target": "outputEnd_1", "type": "text"}
        ],
        "viewport": {"x": 0, "y": 0, "zoom": 0.75}
    }'::jsonb,
    true,
    5
)
ON CONFLICT (template_id) DO UPDATE SET
    graph_data = EXCLUDED.graph_data,
    description = EXCLUDED.description,
    name = EXCLUDED.name;
