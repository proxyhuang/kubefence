# KubeFence API Documentation

## Overview

KubeFence provides a RESTful API for managing Kubernetes API access policies, RBAC analysis, and audit logs.

## Base URL

```
http://localhost:8080/api/v1
```

## Authentication

All API endpoints require a valid JWT token in the Authorization header:

```
Authorization: Bearer <your-jwt-token>
```

## Endpoints

### Policies

#### List Policies

```http
GET /api/v1/policies
```

**Response:**
```json
[
  {
    "id": "uuid",
    "name": "policy-name",
    "subject": {
      "kind": "ServiceAccount",
      "name": "service-account-name",
      "namespace": "default"
    },
    "rules": [
      {
        "apiGroups": ["", "apps"],
        "resources": ["pods", "deployments"],
        "verbs": ["get", "list"]
      }
    ],
    "status": "active",
    "createdAt": "2025-01-19T14:30:00Z",
    "updatedAt": "2025-01-19T14:30:00Z",
    "description": "Policy description"
  }
]
```

#### Create Policy

```http
POST /api/v1/policies
```

**Request Body:**
```json
{
  "name": "policy-name",
  "subject": {
    "kind": "ServiceAccount",
    "name": "service-account-name",
    "namespace": "default"
  },
  "rules": [
    {
      "apiGroups": ["", "apps"],
      "resources": ["pods", "deployments"],
      "verbs": ["get", "list"]
    }
  ],
  "description": "Policy description"
}
```

**Response (201 Created):**
```json
{
  "id": "uuid",
  "name": "policy-name",
  "subject": {
    "kind": "ServiceAccount",
    "name": "service-account-name",
    "namespace": "default"
  },
  "rules": [
    {
      "apiGroups": ["", "apps"],
      "resources": ["pods", "deployments"],
      "verbs": ["get", "list"]
    }
  ],
  "status": "active",
  "createdAt": "2025-01-19T14:30:00Z",
  "updatedAt": "2025-01-19T14:30:00Z",
  "description": "Policy description"
}
```

#### Get Policy

```http
GET /api/v1/policies/{id}
```

**Response:**
```json
{
  "id": "uuid",
  "name": "policy-name",
  "subject": {
    "kind": "ServiceAccount",
    "name": "service-account-name",
    "namespace": "default"
  },
  "rules": [
    {
      "apiGroups": ["", "apps"],
      "resources": ["pods", "deployments"],
      "verbs": ["get", "list"]
    }
  ],
  "status": "active",
  "createdAt": "2025-01-19T14:30:00Z",
  "updatedAt": "2025-01-19T14:30:00Z",
  "description": "Policy description"
}
```

#### Update Policy

```http
PUT /api/v1/policies/{id}
```

**Request Body:** Same as Create Policy

**Response:** Same as Create Policy (200 OK)

#### Delete Policy

```http
DELETE /api/v1/policies/{id}
```

**Response:** 204 No Content

### RBAC Analysis

#### Analyze RBAC

```http
POST /api/v1/analysis/rbac
```

**Request Body:**
```json
{
  "subject": {
    "kind": "ServiceAccount",
    "name": "service-account-name",
    "namespace": "default"
  }
}
```

**Response:**
```json
{
  "id": "analysis-uuid",
  "subject": {
    "kind": "ServiceAccount",
    "name": "service-account-name",
    "namespace": "default"
  },
  "currentRules": [
    {
      "apiGroups": ["", "apps"],
      "resources": ["pods", "deployments", "services"],
      "verbs": ["get", "list", "watch", "create", "update", "patch", "delete"]
    }
  ],
  "recommended": [
    {
      "apiGroups": ["", "apps"],
      "resources": ["pods", "deployments"],
      "verbs": ["get", "list"]
    }
  ],
  "riskScore": 85,
  "analysisDate": "2025-01-19T14:30:00Z"
}
```

#### Get RBAC Analysis

```http
GET /api/v1/analysis/rbac/{subject}
```

**Response:** Same as Analyze RBAC

### Audit Logs

#### List Audit Logs

```http
GET /api/v1/audit
```

**Response:**
```json
[
  {
    "id": "audit-uuid",
    "timestamp": "2025-01-19T14:30:00Z",
    "action": "CREATE",
    "subject": "service-account-name",
    "resource": "policy",
    "result": "SUCCESS",
    "details": "Created policy 'read-only-pods'"
  }
]
```

### Webhooks

#### List Webhooks

```http
GET /api/v1/webhooks
```

**Response:**
```json
[
  {
    "id": "webhook-uuid",
    "name": "webhook-name",
    "url": "https://example.com/webhook",
    "rules": [
      {
        "apiGroups": ["", "apps"],
        "resources": ["pods", "deployments"],
        "verbs": ["create"]
      }
    ],
    "timeout": 30,
    "enabled": true,
    "createdAt": "2025-01-19T14:30:00Z",
    "updatedAt": "2025-01-19T14:30:00Z"
  }
]
```

#### Create Webhook

```http
POST /api/v1/webhooks
```

**Request Body:**
```json
{
  "name": "webhook-name",
  "url": "https://example.com/webhook",
  "rules": [
    {
      "apiGroups": ["", "apps"],
      "resources": ["pods", "deployments"],
      "verbs": ["create"]
    }
  ],
  "timeout": 30
}
```

**Response:** Same as Get Webhook (201 Created)

#### Update Webhook

```http
PUT /api/v1/webhooks/{id}
```

**Request Body:** Same as Create Webhook

**Response:** Same as Get Webhook (200 OK)

#### Delete Webhook

```http
DELETE /api/v1/webhooks/{id}
```

**Response:** 204 No Content

### Health Check

#### Health Check

```http
GET /health
```

**Response:**
```json
{
  "status": "healthy",
  "service": "kubefence-api"
}
```

## Error Responses

All error responses follow this format:

```json
{
  "error": "Error message describing what went wrong"
}
```

### Common Error Codes

- **400 Bad Request** - Invalid input data
- **401 Unauthorized** - Missing or invalid JWT token
- **403 Forbidden** - Insufficient permissions
- **404 Not Found** - Resource not found
- **409 Conflict** - Resource already exists
- **422 Unprocessable Entity** - Validation failed
- **500 Internal Server Error** - Server error

## Rate Limiting

API endpoints are rate limited to 100 requests per 15 minutes per IP address.

## Data Types

### Subject

```json
{
  "kind": "User|Group|ServiceAccount",
  "name": "string",
  "namespace": "string (optional)"
}
```

### Rule

```json
{
  "apiGroups": ["array", "of", "apiGroups"],
  "resources": ["array", "of", "resources"],
  "verbs": ["array", "of", "verbs"]
}
```

### Status Values

- `active` - Policy is currently active
- `inactive` - Policy is disabled
- `pending` - Policy is being processed

## Examples

### Example: Creating a Read-Only Policy for a ServiceAccount

```bash
curl -X POST http://localhost:8080/api/v1/policies \
  -H "Content-Type: application/json" \
  -H "Authorization: Bearer your-jwt-token" \
  -d '{
    "name": "read-only-pods",
    "subject": {
      "kind": "ServiceAccount",
      "name": "pod-reader",
      "namespace": "default"
    },
    "rules": [
      {
        "apiGroups": [""],
        "resources": ["pods"],
        "verbs": ["get", "list"]
      }
    ],
    "description": "Allow service account to read pods only"
  }'
```

### Example: Analyzing RBAC for a ServiceAccount

```bash
curl -X POST http://localhost:8080/api/v1/analysis/rbac \
  -H "Content-Type: application/json" \
  -H "Authorization: Bearer your-jwt-token" \
  -d '{
    "subject": {
      "kind": "ServiceAccount",
      "name": "pod-reader",
      "namespace": "default"
    }
  }'
```

## SDK and Client Libraries

### Go Client

```go
import "github.com/kubefence/kubefence-go/client"

client := kubefence.NewClient("http://localhost:8080", "your-jwt-token")
policies, err := client.Policies().List()
```

### Python Client

```python
from kubefence import KubeFenceClient

client = KubeFenceClient("http://localhost:8080", "your-jwt-token")
policies = client.policies.list()
```

### JavaScript/TypeScript Client

```typescript
import { KubeFenceClient } from '@kubefence/client'

const client = new KubeFenceClient("http://localhost:8080", "your-jwt-token")
const policies = await client.policies.list()
```

## WebSocket Events

KubeFence provides WebSocket endpoints for real-time updates:

- **Policy Changes** - ws://localhost:8080/ws/policies
- **Audit Events** - ws://localhost:8080/ws/audit
- **RBAC Updates** - ws://localhost:8080/ws/rbac

## Pagination

List endpoints support pagination:

```http
GET /api/v1/policies?page=1&limit=20&sort=createdAt:desc
```

**Response:**
```json
{
  "data": [...],
  "pagination": {
    "page": 1,
    "limit": 20,
    "total": 150,
    "totalPages": 8,
    "hasNext": true,
    "hasPrev": false
  }
}
```

## Support

For support and questions:
- Documentation: https://docs.kubefence.io
- GitHub Issues: https://github.com/kubefence/kubefence/issues
- Community: https://discord.gg/kubefence
- Email: support@kubefence.io