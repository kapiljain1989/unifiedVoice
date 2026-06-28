# TTS (Text-to-Speech) Service API

Service port: **8095**

## Authentication

All endpoints require a valid JWT token in the `Authorization: Bearer <token>` header.

## Endpoints

### POST /v1/tts/synthesize

Submit text for speech synthesis.

**Request Body:**
```json
{
  "text": "Hello, this is a test.",
  "voice_id": "alloy",
  "language": "en",
  "format": "mp3",
  "provider": "stub"
}
```

| Field | Type | Required | Default | Description |
|-------|------|----------|---------|-------------|
| text | string | yes | - | Text to synthesize |
| voice_id | string | no | alloy | Voice identifier |
| language | string | no | en | Language code |
| format | string | no | mp3 | Output format: mp3, wav, opus, aac, flac |
| provider | string | no | auto | Provider: openai, piper, stub |

**Response (200):**
```json
{
  "data": {
    "id": "01J...",
    "tenant_id": "...",
    "user_id": "...",
    "text": "Hello, this is a test.",
    "voice_id": "alloy",
    "language": "en",
    "format": "mp3",
    "provider": "stub",
    "model": "stub",
    "status": "completed",
    "duration_ms": 1100,
    "characters": 22,
    "file_path": "tenant/tts/id/audio.mp3",
    "audio_url": "https://...",
    "created_at": "2024-01-01T00:00:00Z",
    "updated_at": "2024-01-01T00:00:00Z"
  },
  "meta": { "request_id": "req_...", "timestamp": "..." }
}
```

### GET /v1/tts/voices

List available voices with optional filters.

**Query Parameters:**
| Param | Description |
|-------|-------------|
| provider | Filter by provider (openai, piper, stub) |
| language | Filter by language code |
| gender | Filter by gender (male, female, neutral) |

**Response (200):**
```json
{
  "data": [
    {
      "id": "01VOICE_ALLOY00000",
      "name": "Alloy",
      "language": "en",
      "gender": "neutral",
      "provider": "openai",
      "model": "tts-1",
      "is_default": true
    }
  ]
}
```

### GET /v1/tts/requests

List the authenticated user's TTS requests (paginated).

**Query Parameters:**
| Param | Default | Description |
|-------|---------|-------------|
| limit | 20 | Results per page (max 100) |
| offset | 0 | Offset for pagination |

**Response (200):** Array of TTS request objects with pagination metadata.

### GET /v1/tts/requests/:id

Get a specific TTS request by ID.

**Response (200):** Single TTS request object.

**Response (404):** Request not found.

## Providers

### OpenAI TTS
- Models: `tts-1` (fast), `tts-1-hd` (quality)
- Voices: alloy, echo, fable, onyx, nova, shimmer
- Formats: mp3, opus, aac, flac, wav

### Piper (Local)
- Local Piper HTTP API for offline synthesis
- Default voice: en_US-lessac-medium
- Output format: wav

### Stub
- Generates silent WAV for testing
- Duration based on text length

## Kafka Integration

| Topic | Direction | Description |
|-------|-----------|-------------|
| dispatch.tts | Consume | Receives dispatch events from orchestrator |
| tts.completed | Produce | Published on successful synthesis |
| tts.failed | Produce | Published on synthesis failure |

## Health Check

`GET /healthz` returns 200 when the service is ready.
