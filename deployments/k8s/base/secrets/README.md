# Kubernetes Secrets Management

## Overview

Sensitive credentials (database passwords, API keys, MinIO credentials) are stored in
Kubernetes Secrets rather than ConfigMaps. The files in this directory contain **template
values** (`CHANGE_ME_IN_PRODUCTION`) that must be replaced before deploying to any
non-development environment.

## Files

- `database-credentials.yaml` — PostgreSQL, Redis, and MinIO credentials

## Usage

### Development (Kind cluster)

Apply as-is with default dev credentials:

```bash
kubectl apply -f deployments/k8s/base/secrets/
```

### Production

1. Generate strong passwords/keys
2. Create secrets using `kubectl create secret` (don't commit real credentials):

```bash
kubectl create secret generic database-credentials \
  --namespace=unifiedvoice \
  --from-literal=DB_USER=unifiedvoice \
  --from-literal=DB_PASSWORD='<strong-password>'

kubectl create secret generic minio-credentials \
  --namespace=unifiedvoice \
  --from-literal=MINIO_ACCESS_KEY='<access-key>' \
  --from-literal=MINIO_SECRET_KEY='<secret-key>'
```

3. Consider integrating with an external secrets manager (Vault, AWS Secrets Manager, etc.)

## Service Configuration

Services use Viper for configuration, which reads environment variables with the prefix
`<SERVICE_NAME>_`. Database passwords in config.yaml are overridden by setting the env var:

```
AUTH_DATABASE_PASSWORD=<real-password>
```

The deployment manifests reference the secret via `envFrom` with `secretRef`, making all
secret keys available as environment variables.

## Security Notes

- Never commit real credentials to this repository
- Rotate credentials at least every 90 days
- Use RBAC to restrict access to secrets
- Enable encryption at rest for etcd in production clusters
