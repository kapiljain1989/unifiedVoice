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
    ];
  },
};

export default nextConfig;
