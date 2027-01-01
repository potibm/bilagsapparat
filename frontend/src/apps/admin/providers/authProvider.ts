import { createLogger } from "@core/logger/logger";
import { UserManager } from "oidc-client-ts";
import { AuthProvider } from "react-admin";
import { z } from "zod";

const log = createLogger("Auth");

let userManager: UserManager | null = null;
let activeCallbackPromise: Promise<void> | null = null;

export const DEFAULT_SCOPE = "openid profile email";

// The caller as resolved by the backend (GET /api/me). The backend decides who is admin.
const MeSchema = z.object({
  id: z.string(),
  name: z.string(),
  email: z.string().optional(),
  username: z.string().optional(),
  is_admin: z.boolean(),
});

export type Me = z.infer<typeof MeSchema>;
export type Permissions = "admin" | "user";

let meCache: { token: string | null; promise: Promise<Me> } | null = null;

export const configureOidc = (
  authority: string,
  clientId: string,
  scope = DEFAULT_SCOPE,
) => {
  meCache = null;
  userManager = new UserManager({
    authority,
    client_id: clientId,
    // No dedicated callback route: React Admin mounts at the root and handles
    // the `?code=` parameter on the login page itself. An `/auth-callback`
    // path would route nowhere, because no such route exists.
    redirect_uri: globalThis.location.origin + "/",
    post_logout_redirect_uri: `${globalThis.location.origin}/`,
    response_type: "code",
    scope,
  });
};

// Parameters the IdP appends to the redirect URI.
const CALLBACK_PARAMS = [
  "code",
  "state",
  "session_state",
  "iss",
  "error",
  "error_description",
  "error_uri",
];

// A callback URL works only once. Left in the address bar, a reload would process it again and fail.
const removeCallbackParams = (): void => {
  const url = new URL(globalThis.location.href);
  CALLBACK_PARAMS.forEach((name) => url.searchParams.delete(name));
  globalThis.history.replaceState(globalThis.history.state, "", url);
};

// processCallback exchanges the authorization code in the URL for tokens. It is
// idempotent: concurrent callers share one in-flight promise, and a callback that
// has already been processed leaves no `code`/`state` in the URL.
const processCallback = (manager: UserManager): Promise<void> => {
  if (activeCallbackPromise) return activeCallbackPromise;

  activeCallbackPromise = manager
    .signinRedirectCallback()
    .then(() => {})
    .catch(async (error) => {
      // An old callback URL, e.g. from the history, does not end an existing session.
      const user = await manager.getUser();
      if (user && !user.expired) {
        log.warn("Ignoring a callback that cannot be processed:", error);
        return;
      }
      log.error("Authentication error in callback:", error);
      throw error instanceof Error ? error : new Error(String(error));
    })
    .finally(() => {
      removeCallbackParams();
      activeCallbackPromise = null;
    });

  return activeCallbackPromise;
};

// URL still carries the IdP redirect parameters (i.e. the callback has not run yet).
const hasCallbackParams = (): boolean => {
  const params = new URL(globalThis.location.href).searchParams;
  return ["code", "state", "error"].some((name) => params.has(name));
};

export const authProvider: AuthProvider = {
  login: () => {
    if (!userManager) throw new Error("OIDC not configured");
    return userManager.signinRedirect();
  },

  handleCallback: async () => {
    if (!userManager) throw new Error("OIDC not configured");
    return processCallback(userManager);
  },

  checkAuth: async () => {
    if (!userManager) throw new Error("OIDC not configured");

    const user = await userManager.getUser();
    if (!user || user.expired) {
      throw new Error("User not authenticated or token expired");
    }
  },

  checkError: (error) =>
    error.status === 401 || error.status === 403
      ? Promise.reject(new Error("Unauthorized API access"))
      : Promise.resolve(),

  logout: async () => {
    meCache = null;
    if (!userManager) return;

    try {
      const user = await userManager.getUser();
      if (user) {
        await userManager.signoutRedirect();
      } else {
        await userManager.removeUser();
      }
    } catch (error) {
      if (
        error instanceof Error &&
        error.message.includes("No end session endpoint")
      ) {
        log.warn(
          "IdP does not support end session endpoint, clearing local data.",
        );
        await userManager.removeUser();
      } else {
        throw error instanceof Error ? error : new Error(String(error));
      }
    }
  },

  getIdentity: async () => {
    if (!userManager) throw new Error("OIDC not configured");

    const user = await userManager.getUser();
    if (!user?.profile) throw new Error("No identity profile found");

    const me = await fetchMe();
    return {
      id: me.id,
      fullName: me.name,
      avatar: user.profile.picture,
    };
  },

  getPermissions: async (): Promise<Permissions> => {
    try {
      const me = await fetchMe();
      return me.is_admin ? "admin" : "user";
    } catch (error) {
      log.warn("Could not resolve permissions, treating as user:", error);
      return "user";
    }
  },
};

export const getAccessToken = async (): Promise<string | null> => {
  if (!userManager) return null;
  const user = await userManager.getUser();
  return user && !user.expired ? user.access_token : null;
};

// fetchMe loads /api/me once per access token; React Admin asks for permissions on every page.
export const fetchMe = async (): Promise<Me> => {
  // On the first load after the IdP redirect, React Admin can ask for permissions
  // (which calls fetchMe) before handleCallback() has been triggered. If the URL still
  // carries the callback parameters, process them first; otherwise wait for a callback
  // that is already in flight. Without this, /api/me goes out without an Authorization
  // header and the backend answers 401.
  if (activeCallbackPromise) {
    await activeCallbackPromise;
  } else if (userManager && hasCallbackParams()) {
    await processCallback(userManager);
  }

  const token = await getAccessToken();
  if (meCache?.token === token) return meCache.promise;

  const headers: Record<string, string> = { Accept: "application/json" };
  if (token) headers.Authorization = `Bearer ${token}`;

  const promise = fetch("/api/me", { headers }).then(async (response) => {
    if (!response.ok) {
      throw new Error(`GET /api/me failed with status ${response.status}`);
    }
    return MeSchema.parse(await response.json());
  });

  meCache = { token, promise };
  promise.catch(() => {
    if (meCache?.promise === promise) meCache = null;
  });

  return promise;
};
