import type { NextConfig } from "next";

const nextConfig: NextConfig = {
  output: "standalone",
  async headers() {
    return [
      {
        source: "/:path*",
        headers: [
          { key: "X-Content-Type-Options", value: "nosniff" },
          { key: "X-Frame-Options", value: "DENY" },
          { key: "Strict-Transport-Security", value: "max-age=31536000; includeSubDomains" },
          { key: "X-XSS-Protection", value: "0" },
          { key: "Referrer-Policy", value: "strict-origin-when-cross-origin" },
          { key: "Permissions-Policy", value: "camera=(), microphone=(self), geolocation=()" },
        ],
      },
    ];
  },
  async rewrites() {
    return [
      {
        source: "/api/auth/:path*",
        destination: `${process.env.API_AUTH_URL || "http://localhost:8081"}/v1/auth/:path*`,
      },
      {
        source: "/api/users/:path*",
        destination: `${process.env.API_AUTH_URL || "http://localhost:8081"}/v1/users/:path*`,
      },
      {
        source: "/api/audio/:path*",
        destination: `${process.env.API_INGESTION_URL || "http://localhost:8082"}/v1/audio/:path*`,
      },
      {
        source: "/api/jobs/:path*",
        destination: `${process.env.API_INGESTION_URL || "http://localhost:8082"}/v1/jobs/:path*`,
      },
      {
        source: "/api/pipelines/:path*",
        destination: `${process.env.API_ORCHESTRATOR_URL || "http://localhost:8083"}/v1/pipelines/:path*`,
      },
      {
        source: "/api/transcripts/:path*",
        destination: `${process.env.API_TRANSCRIPT_URL || "http://localhost:8086"}/v1/transcripts/:path*`,
      },
      {
        source: "/api/webhooks/:path*",
        destination: `${process.env.API_NOTIFICATION_URL || "http://localhost:8090"}/v1/webhooks/:path*`,
      },
      {
        source: "/api/notifications/:path*",
        destination: `${process.env.API_NOTIFICATION_URL || "http://localhost:8090"}/v1/notifications/:path*`,
      },
      {
        source: "/api/notifications",
        destination: `${process.env.API_NOTIFICATION_URL || "http://localhost:8090"}/v1/notifications`,
      },
      {
        source: "/api/billing/:path*",
        destination: `${process.env.API_BILLING_URL || "http://localhost:8092"}/v1/billing/:path*`,
      },
      {
        source: "/api/members",
        destination: `${process.env.API_AUTH_URL || "http://localhost:8081"}/v1/members`,
      },
      {
        source: "/api/members/:path*",
        destination: `${process.env.API_AUTH_URL || "http://localhost:8081"}/v1/members/:path*`,
      },
      {
        source: "/api/api-keys",
        destination: `${process.env.API_AUTH_URL || "http://localhost:8081"}/v1/api-keys`,
      },
      {
        source: "/api/api-keys/:path*",
        destination: `${process.env.API_AUTH_URL || "http://localhost:8081"}/v1/api-keys/:path*`,
      },
      {
        source: "/api/analytics/:path*",
        destination: `${process.env.API_ANALYTICS_URL || "http://localhost:8093"}/v1/analytics/:path*`,
      },
      {
        source: "/api/admin/:path*",
        destination: `${process.env.API_ADMIN_URL || "http://localhost:8094"}/v1/admin/:path*`,
      },
      {
        source: "/api/tts/:path*",
        destination: `${process.env.API_TTS_URL || "http://localhost:8095"}/v1/tts/:path*`,
      },
      {
        source: "/api/enrichments/:path*",
        destination: `${process.env.API_ENRICHMENT_URL || "http://localhost:8096"}/v1/enrichments/:path*`,
      },
      {
        source: "/api/ragflow/:path*",
        destination: `${process.env.API_AGENT_ENGINE_URL || "http://localhost:8097"}/v1/ragflow/:path*`,
      },
      {
        source: "/api/ragflow",
        destination: `${process.env.API_AGENT_ENGINE_URL || "http://localhost:8097"}/v1/ragflow`,
      },
      {
        source: "/api/settings/:path*",
        destination: `${process.env.API_AGENT_ENGINE_URL || "http://localhost:8097"}/v1/settings/:path*`,
      },
      {
        source: "/api/llm/providers",
        destination: `${process.env.API_AGENT_ENGINE_URL || "http://localhost:8097"}/v1/llm/providers`,
      },
      {
        source: "/api/stt/providers",
        destination: `${process.env.API_AGENT_ENGINE_URL || "http://localhost:8097"}/v1/stt/providers`,
      },
      {
        source: "/api/tts/providers",
        destination: `${process.env.API_AGENT_ENGINE_URL || "http://localhost:8097"}/v1/tts/providers`,
      },
      {
        source: "/api/diarization/providers",
        destination: `${process.env.API_AGENT_ENGINE_URL || "http://localhost:8097"}/v1/diarization/providers`,
      },
      {
        source: "/api/agents/:path*",
        destination: `${process.env.API_AGENT_ENGINE_URL || "http://localhost:8097"}/v1/agents/:path*`,
      },
      {
        source: "/api/sessions/:path*",
        destination: `${process.env.API_AGENT_ENGINE_URL || "http://localhost:8097"}/v1/sessions/:path*`,
      },
      {
        source: "/api/credentials/:path*",
        destination: `${process.env.API_AGENT_ENGINE_URL || "http://localhost:8097"}/v1/credentials/:path*`,
      },
      {
        source: "/api/credentials",
        destination: `${process.env.API_AGENT_ENGINE_URL || "http://localhost:8097"}/v1/credentials`,
      },
      {
        source: "/api/templates",
        destination: `${process.env.API_AGENT_ENGINE_URL || "http://localhost:8097"}/v1/templates`,
      },
      {
        source: "/api/database/:path*",
        destination: `${process.env.API_AGENT_ENGINE_URL || "http://localhost:8097"}/v1/database/:path*`,
      },
      {
        source: "/api/database",
        destination: `${process.env.API_AGENT_ENGINE_URL || "http://localhost:8097"}/v1/database`,
      },
      {
        source: "/api/sip/:path*",
        destination: `${process.env.API_AGENT_ENGINE_URL || "http://localhost:8097"}/v1/sip/:path*`,
      },
      {
        source: "/api/sip",
        destination: `${process.env.API_AGENT_ENGINE_URL || "http://localhost:8097"}/v1/sip`,
      },
      {
        source: "/api/campaigns/:path*",
        destination: `${process.env.API_AGENT_ENGINE_URL || "http://localhost:8097"}/v1/campaigns/:path*`,
      },
      {
        source: "/api/campaigns",
        destination: `${process.env.API_AGENT_ENGINE_URL || "http://localhost:8097"}/v1/campaigns`,
      },
      {
        source: "/api/gateway/:path*",
        destination: `${process.env.API_VOICE_GATEWAY_URL || "http://localhost:8098"}/:path*`,
      },
      {
        source: "/api/gateway",
        destination: `${process.env.API_VOICE_GATEWAY_URL || "http://localhost:8098"}`,
      },
    ];
  },
};

export default nextConfig;
