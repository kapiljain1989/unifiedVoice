# Vinisar — On-Premise Business Model

## Why Customers Want On-Premise

| Reason | Sector | Example |
|--------|--------|---------|
| **Data sovereignty** | Banking, Government | RBI mandates customer data stays in India |
| **Compliance** | Insurance, Healthcare | IRDAI, HIPAA — audio cannot leave network |
| **Latency** | Real-time trading, emergency | Sub-100ms needed, cloud round-trip too slow |
| **Air-gapped networks** | Defense, critical infra | No internet connectivity allowed |
| **Cost at scale** | Large BPO (5000+ seats) | Cloud per-minute costs exceed self-hosted |
| **Control** | Enterprise IT policy | Security team won't approve third-party cloud |

---

## Deployment Tiers

```
┌──────────────────────────────────────────────────────────────────┐
│                    VINISAR DEPLOYMENT OPTIONS                     │
├─────────────┬──────────────────┬──────────────────┬──────────────┤
│   CLOUD     │  HYBRID          │  ON-PREMISE       │  AIR-GAPPED  │
│   (SaaS)    │                  │                   │              │
├─────────────┼──────────────────┼──────────────────┼──────────────┤
│ Vinisar     │ STT on-prem      │ Full platform     │ Everything   │
│ hosts       │ Insights via     │ in customer's     │ offline,     │
│ everything  │ cloud LLM        │ cloud/DC          │ no external  │
│             │                  │                   │ calls        │
├─────────────┼──────────────────┼──────────────────┼──────────────┤
│ ₹15K-1L/mo  │ ₹2-5L/mo        │ ₹5-15L/mo        │ Custom       │
│ per-minute  │ blended          │ flat license      │ annual       │
└─────────────┴──────────────────┴──────────────────┴──────────────┘
```

---

## On-Premise Revenue Model

### Stream 1: Platform License Fee (Recurring)

Annual subscription to run Vinisar on customer infrastructure.

| Tier | Agents | Annual License | Includes |
|------|--------|---------------|----------|
| **Standard** | Up to 200 | ₹30-50L/year | Core STT, dashboard, basic insights |
| **Professional** | Up to 1000 | ₹80L-1.2Cr/year | Full STT + AI insights + copilot |
| **Enterprise** | Unlimited | ₹1.5-3Cr/year | Everything + voice agent builder + custom models |

**Why annual subscription, not perpetual license:**
- Customer always gets latest language models, security patches, new features
- Predictable revenue for Vinisar
- Aligns incentives — we only get paid if product keeps delivering value
- Industry standard (Salesforce, Freshworks, Zoho all moved here)

### Stream 2: Infrastructure Sizing Fee (One-Time)

Customer needs to provision hardware/cloud resources. Vinisar charges for architecture design and capacity planning.

| Deployment Size | Hardware Requirement | Sizing Fee |
|----------------|---------------------|------------|
| Small (≤200 agents) | 3-node K8s cluster, 1 GPU (optional) | ₹3-5L |
| Medium (200-1000 agents) | 5-node K8s, 2 GPU, HA Postgres | ₹5-10L |
| Large (1000+ agents) | 10+ node K8s, 4 GPU, multi-AZ | ₹10-20L |

**Minimum hardware spec (small):**
```
3x Application Nodes: 8 vCPU, 32GB RAM each
1x GPU Node: NVIDIA T4/L4 (for Whisper STT)
1x Database: 4 vCPU, 16GB RAM, 500GB SSD
Total: ~₹15-20L capex or ₹2-3L/month cloud
```

### Stream 3: Implementation & Integration (One-Time)

| Service | Scope | Fee |
|---------|-------|-----|
| **Base Installation** | Deploy Vinisar on customer K8s, configure networking, security | ₹5-8L |
| **Telephony Integration** | Connect SIPREC/SIP trunk to customer PBX (Avaya, Cisco, Genesys, FreeSWITCH) | ₹3-5L |
| **CRM Integration** | Salesforce, Zoho, Freshdesk, custom CRM webhook/API setup | ₹2-4L |
| **SSO/LDAP** | Active Directory, Okta, Azure AD integration | ₹1-2L |
| **Custom Language Model** | Fine-tune STT on customer's domain vocabulary (medical, legal, banking) | ₹5-10L |
| **Data Migration** | Import historical call recordings for analysis | ₹2-5L |

**Typical implementation: ₹15-25L one-time**

### Stream 4: Annual Maintenance & Support (Recurring)

| Plan | Coverage | Response SLA | Fee |
|------|----------|-------------|-----|
| **Standard** | Business hours (9-6 IST), email/ticket | 8 hours | 15% of license |
| **Premium** | 16x5, phone + email, dedicated CSM | 4 hours | 20% of license |
| **Mission Critical** | 24x7, phone + Slack, on-site if needed | 1 hour | 25% of license |

**Includes:**
- Software updates and security patches (quarterly)
- New language model releases
- Bug fixes
- Knowledge base access
- Quarterly business reviews

**Does NOT include:**
- New feature development (custom roadmap items)
- Hardware/infra management (customer's responsibility)
- Additional integrations beyond original scope

### Stream 5: Usage-Based Add-Ons (Recurring)

For features that consume external resources even in on-premise deployments.

| Add-On | Pricing | Notes |
|--------|---------|-------|
| **Cloud LLM Insights** | ₹0.50-1.00/minute analyzed | If customer uses Claude/GPT via Vinisar's API key |
| **Google Cloud STT** | ₹0.30-0.60/minute | Premium accuracy for Hindi, passed through at cost+20% |
| **Additional Languages** | ₹5L/year per language pack | Beyond base Hindi+English |
| **Custom Model Training** | ₹3-5L per training cycle | Quarterly retraining on customer's data |
| **Advanced Analytics** | ₹10-20L/year | Predictive churn, CSAT prediction, trend analysis |

---

## Pricing Examples

### Example A: Mid-Size Bank (500 agents, 3 call centers)

```
Year 1:
├── Platform License (Professional)     ₹1.00 Cr
├── Implementation & Integration        ₹0.20 Cr
├── Infrastructure Sizing               ₹0.08 Cr
├── Custom Banking Vocabulary Model     ₹0.07 Cr
├── Premium Support (20%)               ₹0.20 Cr
└── Total Year 1                        ₹1.55 Cr

Year 2+:
├── Platform License (renewal)          ₹1.00 Cr
├── Premium Support                     ₹0.20 Cr
├── Model Retraining (2x)              ₹0.08 Cr
└── Total Year 2                        ₹1.28 Cr

3-Year TCV: ₹4.11 Cr
```

### Example B: Large BPO (2000 agents, serving multiple clients)

```
Year 1:
├── Platform License (Enterprise)       ₹2.50 Cr
├── Implementation (multi-site)         ₹0.35 Cr
├── Infrastructure Sizing               ₹0.15 Cr
├── 3 Custom Domain Models              ₹0.20 Cr
├── CRM + 2 Telephony Integrations      ₹0.12 Cr
├── Mission Critical Support (25%)      ₹0.62 Cr
└── Total Year 1                        ₹3.94 Cr

Year 2+:
├── Platform License (renewal)          ₹2.50 Cr
├── Mission Critical Support            ₹0.62 Cr
├── Model Retraining (4x)              ₹0.15 Cr
├── 2 Additional Language Packs         ₹0.10 Cr
└── Total Year 2                        ₹3.37 Cr

3-Year TCV: ₹10.68 Cr
```

### Example C: Government Department (200 agents, air-gapped)

```
Year 1:
├── Platform License (Standard)         ₹0.40 Cr
├── Air-Gap Implementation              ₹0.15 Cr
├── On-Prem LLM Setup (Llama/Mistral)  ₹0.10 Cr
├── Infrastructure Sizing               ₹0.05 Cr
├── 5 Regional Language Packs           ₹0.25 Cr
├── Standard Support                    ₹0.06 Cr
└── Total Year 1                        ₹1.01 Cr

Year 2+:
├── Platform License (renewal)          ₹0.40 Cr
├── Standard Support                    ₹0.06 Cr
├── Annual Model Update                 ₹0.05 Cr
└── Total Year 2                        ₹0.51 Cr

3-Year TCV: ₹2.03 Cr
```

---

## Revenue Breakdown (Steady State)

```
On-Premise Revenue Mix (Year 3+)

Platform License ████████████████████████████░░░░  65%
Support & AMC    ████████████░░░░░░░░░░░░░░░░░░░░  20%
Services         ███████░░░░░░░░░░░░░░░░░░░░░░░░░  10%
Usage Add-Ons    ██░░░░░░░░░░░░░░░░░░░░░░░░░░░░░░   5%
```

**Key metric: 85% recurring revenue** (license + support + usage)

---

## On-Premise vs Cloud Economics (Customer View)

### For 500-agent deployment, 3-year comparison:

| Cost Component | Cloud (SaaS) | On-Premise |
|---------------|-------------|------------|
| Platform fee | ₹90L/year (₹1.5L/month) | ₹1Cr/year license |
| Infrastructure | ₹0 (included) | ₹30L capex or ₹8L/year cloud |
| Implementation | ₹2L | ₹20L |
| Support | Included | ₹20L/year |
| IT staff (0.5 FTE) | ₹0 | ₹6L/year |
| **3-Year Total** | **₹2.72 Cr** | **₹4.52 Cr** |
| **Data stays on-premise** | No | Yes |
| **Customization** | Limited | Full |
| **Compliance control** | Shared | Full |

**Customer pays 60% premium for on-premise** — this is standard and expected. The premium buys data sovereignty, compliance, customization, and control.

**Breakeven for customer:** At ~1500+ agents, on-premise becomes cheaper than cloud due to per-minute savings.

---

## Delivery & Operations Model

### Implementation Timeline

```
Week 1-2: Discovery & Architecture
├── Infrastructure assessment
├── Network and security review
├── Integration requirements
└── Deployment architecture sign-off

Week 3-4: Base Deployment
├── Kubernetes cluster setup
├── Vinisar platform installation
├── Database and storage provisioning
└── Whisper STT model deployment

Week 5-6: Integration & Configuration
├── Telephony (SIPREC/SIP) integration
├── CRM/ticketing integration
├── SSO/authentication setup
└── Custom branding and tenant configuration

Week 7-8: Testing & Go-Live
├── UAT with real call recordings
├── Load testing (target concurrency)
├── Agent and supervisor training
├── Go-live + hypercare (2 weeks)

Total: 8-10 weeks to production
```

### Ongoing Operations (Customer Responsibility)

| Task | Frequency | Vinisar Support |
|------|-----------|----------------|
| Infrastructure monitoring | Daily | Runbook provided |
| OS and K8s patching | Monthly | Compatibility matrix |
| Vinisar software updates | Quarterly | Update package + guide + support call |
| Database backup | Daily | Backup scripts provided |
| SSL certificate renewal | Annual | Documentation |
| Capacity planning | Quarterly | QBR with Vinisar team |

### Ongoing Operations (Vinisar Responsibility)

| Task | Frequency | Delivery |
|------|-----------|----------|
| Software updates | Quarterly | Versioned release + changelog |
| Language model updates | Bi-annual | New model package |
| Security patches | As needed | Hotfix within SLA |
| Health check | Monthly (Premium+) | Remote diagnostic report |
| QBR | Quarterly | Business review + roadmap preview |

---

## Licensing & Legal

### License Terms

- **Subscription**: Annual, auto-renewing
- **Scope**: Named deployment (specific cluster/environment)
- **Scaling**: License tier based on concurrent agents, not total headcount
- **Multi-site**: Each data center requires separate license (discount for 2+)
- **Dev/staging**: Free non-production license included
- **Audit**: Annual true-up if agent count exceeds tier

### IP & Data Ownership

| Asset | Ownership |
|-------|-----------|
| Vinisar software | Vinisar (licensed to customer) |
| Customer call recordings | Customer |
| Transcripts generated | Customer |
| AI insights generated | Customer |
| Custom models trained on customer data | Joint (customer can use, Vinisar retains methodology) |
| Aggregate anonymized learnings | Vinisar (with customer consent) |

### Exit Terms

- Customer can export all data (transcripts, analytics) in standard formats
- 90-day wind-down period after contract end
- No lock-in beyond current annual term
- Migration assistance to cloud version available

---

## Competitive Pricing Comparison

| Vendor | Model | 500-Agent Annual Cost | On-Premise? |
|--------|-------|----------------------|-------------|
| Google CCAI | Per-minute + platform | ₹1.5-2Cr | No (GCP only) |
| AWS Contact Lens | Per-minute | ₹1.2-1.5Cr | No (AWS only) |
| Observe.AI | Per-seat SaaS | ₹1-1.5Cr | No |
| Gnani.ai | Per-minute | ₹60-80L | Limited |
| **Vinisar** | **License + support** | **₹1-1.2Cr** | **Full** |

**Vinisar advantage:** Comparable or lower cost, with full on-premise and data sovereignty — something Google/AWS/Observe.AI simply cannot offer.

---

## Summary

### On-Premise Business Model at a Glance

| Component | Model | % of Revenue |
|-----------|-------|-------------|
| Platform License | Annual subscription, tier-based | 65% |
| Support & AMC | % of license, SLA-based | 20% |
| Implementation | One-time project fee | 10% |
| Usage Add-Ons | Per-minute or annual | 5% |

**Why this model works for Vinisar:**
- High upfront revenue (implementation) funds delivery
- Predictable recurring revenue (license + support) at 85%
- Expansion revenue through add-ons, language packs, new sites
- Premium margins (no cloud infra cost on our side)
- Deep customer lock-in through integration and custom models

**Why this model works for customers:**
- Total cost control — no surprise per-minute bills
- Data never leaves their network
- Full compliance ownership
- Customization and integration freedom
- Predictable annual budgeting

---

*© 2026 Vinisar AI Pvt. Ltd. — Confidential*
