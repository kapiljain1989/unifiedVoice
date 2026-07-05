# FreeSWITCH + UnifiedVoice Integration

## Overview

4 SIP lines (1001-1004) on FreeSWITCH. The voice gateway registers TO FreeSWITCH via trunk registration and receives incoming calls.

## Lines

| Number | Password       |
|--------|----------------|
| 1001   | `Uv@Line1001!` |
| 1002   | `Uv@Line1002!` |
| 1003   | `Uv@Line1003!` |
| 1004   | `Uv@Line1004!` |

## Setup

### 1. Copy configs to FreeSWITCH

```bash
cp conf/directory/default/100*.xml /etc/freeswitch/directory/default/
cp conf/dialplan/default/01_unifiedvoice_lines.xml /etc/freeswitch/dialplan/default/
cp conf/dialplan/public/00_unifiedvoice_inbound.xml /etc/freeswitch/dialplan/public/
```

### 2. Reload FreeSWITCH

```bash
fs_cli -x "reloadxml"
```

### 3. Create SIP trunk in UnifiedVoice UI

Go to **Settings > Telephony > Add Trunk**:

| Field     | Value                    |
|-----------|--------------------------|
| Name      | FreeSWITCH               |
| Address   | `<FREESWITCH_IP>`        |
| Port      | 5060                     |
| Transport | UDP                      |
| Type      | Direct (B2BUA)           |
| Register  | ON                       |
| Username  | 1001                     |
| Password  | Uv@Line1001!             |

Create one trunk per line (1001-1004), or use a single trunk for all lines.

### 4. Configure DID routes

Go to **Settings > Telephony > Add Route**:

| DID Pattern | Destination Type | Destination Value       |
|-------------|------------------|-------------------------|
| 1001        | AI Agent         | (select from dropdown)  |
| 1002        | AI Agent         | (select from dropdown)  |
| 1003        | Queue            | Support                 |
| 1004        | Queue            | Sales                   |

## Call Flow

```
PSTN / Softphone
    │ dials 1001
    ▼
FreeSWITCH (registrar)
    │ routes to registered contact (voice gateway)
    ▼
Voice Gateway (SIP REGISTER → FreeSWITCH)
    │ DID match: 1001 → ai_agent
    ▼
Agent Engine → STT → LLM → TTS
    │
    ▼
Voice Gateway → RTP audio back → caller hears AI
```

## Verify

```bash
# On FreeSWITCH: check registered users
fs_cli -x "sofia status profile internal reg"

# Should show voice gateway registered as 1001 (or whichever lines)
```
