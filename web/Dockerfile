FROM node:20-alpine AS builder
WORKDIR /app
COPY package.json package-lock.json ./
RUN npm ci
COPY . .

ARG API_AUTH_URL=http://auth:8081
ARG API_INGESTION_URL=http://ingestion:8082
ARG API_ORCHESTRATOR_URL=http://orchestrator:8083
ARG API_TRANSCRIPT_URL=http://transcript:8086
ARG API_NOTIFICATION_URL=http://notification:8090
ARG API_BILLING_URL=http://billing:8092
ARG API_ANALYTICS_URL=http://analytics:8093
ARG API_ADMIN_URL=http://admin:8094
ARG API_TTS_URL=http://tts:8095
ARG API_ENRICHMENT_URL=http://llm-enrichment:8096
ARG API_AGENT_ENGINE_URL=http://agent-engine:8097
ARG API_VOICE_GATEWAY_URL=http://voice-gateway:8080
ENV API_AUTH_URL=$API_AUTH_URL
ENV API_INGESTION_URL=$API_INGESTION_URL
ENV API_ORCHESTRATOR_URL=$API_ORCHESTRATOR_URL
ENV API_TRANSCRIPT_URL=$API_TRANSCRIPT_URL
ENV API_NOTIFICATION_URL=$API_NOTIFICATION_URL
ENV API_BILLING_URL=$API_BILLING_URL
ENV API_ANALYTICS_URL=$API_ANALYTICS_URL
ENV API_ADMIN_URL=$API_ADMIN_URL
ENV API_TTS_URL=$API_TTS_URL
ENV API_ENRICHMENT_URL=$API_ENRICHMENT_URL
ENV API_AGENT_ENGINE_URL=$API_AGENT_ENGINE_URL
ENV API_VOICE_GATEWAY_URL=$API_VOICE_GATEWAY_URL

RUN npm run build

FROM node:20-alpine AS runner
WORKDIR /app
ENV NODE_ENV=production
ENV NEXT_TELEMETRY_DISABLED=1

RUN addgroup --system --gid 1001 nodejs && \
    adduser --system --uid 1001 nextjs

COPY --from=builder /app/public ./public
COPY --from=builder --chown=nextjs:nodejs /app/.next/standalone ./
COPY --from=builder --chown=nextjs:nodejs /app/.next/static ./.next/static

USER nextjs
EXPOSE 3000
ENV PORT=3000
ENV HOSTNAME="0.0.0.0"

CMD ["node", "server.js"]
