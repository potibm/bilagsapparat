# Bilagsapparat

## OIDC Authentication

Bilagsapparat supports OIDC-based authentication for the admin panel. The backend validates JWT Bearer tokens against any configurable OIDC provider (the bundled Dex instance locally, your own IdP in production), and the React Admin frontend handles the login flow via `oidc-client-ts`.

### Configuration

Authentication is configured via the `auth` section in `backend/config/config.yaml` (or environment variables):

```yaml
auth:
  type: "oidc"
  name: "Dex"
  authority: "https://dex.bilagsapparat.test/dex"
  client_id: "react-admin-client"
  scope: "openid profile email" # 'groups' is added automatically while admin_group is set
  skip_tls_verify: false
  groups_claim: "groups"
  admin_group: "bilagsapparat_admin"
  admins: # matched against email, preferred_username or sub
    - "admin@example.com"
```

| Key                    | Environment Variable   | Description                                                                                                                        |
| ---------------------- | ---------------------- | ---------------------------------------------------------------------------------------------------------------------------------- |
| `auth.type`            | `AUTH_TYPE`            | Authentication type. Currently only `oidc` is supported.                                                                           |
| `auth.name`            | `AUTH_NAME`            | Display name of the Identity Provider (shown on the login button).                                                                 |
| `auth.authority`       | `AUTH_AUTHORITY`       | OIDC Issuer URL (must expose `/.well-known/openid-configuration`).                                                                 |
| `auth.client_id`       | `AUTH_CLIENT_ID`       | OIDC Client ID registered with the provider.                                                                                       |
| `auth.scope`           | `AUTH_SCOPE`           | Scopes the frontend requests. Default `openid profile email`. `groups` is appended automatically while `admin_group` is set (providers only emit the groups claim with that scope). |
| `auth.skip_tls_verify` | `AUTH_SKIP_TLS_VERIFY` | **Development only.** Disables TLS certificate verification for the OIDC discovery endpoint. Must be `false` in production.        |
| `auth.groups_claim`    | `AUTH_GROUPS_CLAIM`    | Access-token claim with the user's groups (list or single string). Default `groups`.                                               |
| `auth.admin_group`     | `AUTH_ADMIN_GROUP`     | Members of this group are admins. Default `bilagsapparat_admin`.                                                                   |
| `auth.admins`          | –                      | Additional admins by email, `preferred_username` or `sub` (case-insensitive). For providers without groups, such as the local Dex. |

### Roles

There are two roles. **Admins** may use `/api/admin/*`; everyone else who is authenticated gets `403` there.
**Every authenticated user** may use `/api/me/*`, which only ever returns the caller's own data.
`GET /api/me` returns the caller's identity and role (`{"id", "name", "email", "is_admin"}`); the frontend's
`authProvider.getPermissions()` turns it into `"admin"` or `"user"`. The role is decided by the backend on every
request from the access token, never by the frontend.

### Authentication Flow

1. **Frontend**: When `auth.type` is `oidc`, the admin app bootstraps a `UserManager` from `oidc-client-ts` using the authority and client ID from `/api/config`.
2. **Login**: The user clicks "Login with {Name}" on the custom login page. This triggers `signinRedirect()` to the OIDC provider.
3. **Callback**: After successful authentication, the provider redirects back to the app root (`https://bilagsapparat.test/?code=...`). React Admin's login page detects the `code` parameter and `authProvider.handleCallback()` exchanges it for tokens. There is deliberately **no** separate `/auth-callback` route — the redirect URI is the origin root.
4. **API Calls**: The `dataProvider` automatically attaches the access token as a `Bearer` header to every `/api/admin` request; `authProvider` does the same for `/api/me`.
5. **Backend Validation**: The `AuthMiddleware` verifies the JWT signature, issuer and subject against the configured OIDC provider. Valid tokens put a `domain.Identity` (subject, name, email, groups, admin flag) and the `userID` into the Gin context and the request context; `RequireAdmin` guards `/api/admin`.
6. **Audit Trail**: The GORM audit callbacks automatically populate `created_by`, `modified_by`, and `deleted_by` fields on all models that embed `AuditModel`.

### Default Local Credentials

The bundled Dex instance ships with two static development users so the login loop works out of the
box after `mise run infra:up` (password `password` for both):

- `admin@example.com` — admin, because `go run . config create` lists it in `auth.admins` (Dex' static users
  carry no groups)
- `user@example.com` — regular user

> **DEV ONLY.** This is a well-known development default, not a secret. Never carry it into a
> deployed environment — replace `enablePasswordDB` in `infra/dex-config.yaml` with a real
> connector, or point `auth.authority` at your own IdP.

### Disabling Authentication

To run the admin panel without authentication (not recommended for production), omit the `auth` section from the configuration entirely. The frontend will then skip OIDC bootstrapping and the backend treats every request as one anonymous admin (`/api/me` and `/api/admin` both open).
