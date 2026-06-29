import type { NextConfig } from "next";

const nextConfig: NextConfig = {
  output: "standalone",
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
    ];
  },
};

export default nextConfig;
