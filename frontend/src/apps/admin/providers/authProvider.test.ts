import { afterEach, beforeEach, describe, expect, it, vi } from "vitest";

const { getUser, signinRedirectCallback } = vi.hoisted(() => ({
  getUser: vi.fn(),
  signinRedirectCallback: vi.fn(),
}));

vi.mock("oidc-client-ts", () => ({
  UserManager: class {
    getUser = getUser;
    signinRedirectCallback = signinRedirectCallback;
  },
}));

import { authProvider, configureOidc, fetchMe } from "./authProvider";

const mockMe = (body: unknown, ok = true, status = 200) =>
  vi.fn(() =>
    Promise.resolve({
      ok,
      status,
      json: () => Promise.resolve(body),
    } as Response),
  );

describe("authProvider permissions", () => {
  beforeEach(() => {
    configureOidc("https://idp.example.com", "client");
    getUser.mockResolvedValue({
      access_token: "token-1",
      expired: false,
      profile: { sub: "u1", picture: "https://example.com/a.png" },
    });
  });

  afterEach(() => {
    vi.unstubAllGlobals();
    getUser.mockReset();
    signinRedirectCallback.mockReset();
    globalThis.history.replaceState({}, "", "/");
  });

  it("returns admin when the backend says so", async () => {
    const fetchSpy = mockMe({ id: "u1", name: "Ada", is_admin: true });
    vi.stubGlobal("fetch", fetchSpy);

    await expect(authProvider.getPermissions!({})).resolves.toBe("admin");
    expect(fetchSpy).toHaveBeenCalledWith("/api/me", {
      headers: { Accept: "application/json", Authorization: "Bearer token-1" },
    });
  });

  it("returns user for non-admins", async () => {
    vi.stubGlobal("fetch", mockMe({ id: "u2", name: "Bo", is_admin: false }));

    await expect(authProvider.getPermissions!({})).resolves.toBe("user");
  });

  it("falls back to user when /api/me fails", async () => {
    vi.stubGlobal("fetch", mockMe({}, false, 500));

    await expect(authProvider.getPermissions!({})).resolves.toBe("user");
  });

  it("asks the backend only once per token", async () => {
    const fetchSpy = mockMe({ id: "u1", name: "Ada", is_admin: true });
    vi.stubGlobal("fetch", fetchSpy);

    await fetchMe();
    await fetchMe();
    expect(fetchSpy).toHaveBeenCalledTimes(1);

    getUser.mockResolvedValue({
      access_token: "token-2",
      expired: false,
      profile: { sub: "u1" },
    });
    await fetchMe();
    expect(fetchSpy).toHaveBeenCalledTimes(2);
  });

  it("builds the identity from /api/me", async () => {
    vi.stubGlobal("fetch", mockMe({ id: "u1", name: "Ada", is_admin: true }));

    await expect(authProvider.getIdentity!()).resolves.toEqual({
      id: "u1",
      fullName: "Ada",
      avatar: "https://example.com/a.png",
    });
  });

  it("processes the IdP callback before asking /api/me", async () => {
    // React Admin may ask for permissions before handleCallback() runs; the URL
    // still carries ?code=...&state=..., so fetchMe must process it first.
    globalThis.history.replaceState({}, "", "/?code=abc&state=xyz");
    signinRedirectCallback.mockResolvedValue(undefined);
    const fetchSpy = mockMe({ id: "u1", name: "Ada", is_admin: true });
    vi.stubGlobal("fetch", fetchSpy);

    await expect(authProvider.getPermissions!({})).resolves.toBe("admin");

    expect(signinRedirectCallback).toHaveBeenCalledTimes(1);
    expect(fetchSpy).toHaveBeenCalledWith("/api/me", {
      headers: { Accept: "application/json", Authorization: "Bearer token-1" },
    });
  });
});

describe("authProvider login callback", () => {
  const signedIn = {
    access_token: "token-1",
    expired: false,
    profile: { sub: "u1" },
  };

  beforeEach(() => {
    configureOidc("https://idp.example.com", "client");
    vi.stubGlobal("fetch", mockMe({ id: "u1", name: "Ada", is_admin: true }));
    globalThis.history.replaceState(
      {},
      "",
      "/events?code=abc&state=xyz&session_state=s&iss=i&filter=1#top",
    );
  });

  afterEach(() => {
    vi.unstubAllGlobals();
    getUser.mockReset();
    signinRedirectCallback.mockReset();
    globalThis.history.replaceState({}, "", "/");
  });

  const location = () =>
    globalThis.location.pathname +
    globalThis.location.search +
    globalThis.location.hash;

  it("removes the callback parameters from the URL", async () => {
    getUser.mockResolvedValue(signedIn);
    signinRedirectCallback.mockResolvedValue(undefined);

    await expect(authProvider.getPermissions!({})).resolves.toBe("admin");
    expect(location()).toBe("/events?filter=1#top");
  });

  it("keeps a signed-in admin when the callback was already used", async () => {
    getUser.mockResolvedValue(signedIn);
    signinRedirectCallback.mockRejectedValue(
      new Error("No matching state found in storage"),
    );

    await expect(authProvider.getPermissions!({})).resolves.toBe("admin");
    expect(location()).toBe("/events?filter=1#top");
  });

  it("fails when the callback fails and nobody is signed in", async () => {
    getUser.mockResolvedValue(null);
    signinRedirectCallback.mockRejectedValue(new Error("invalid_grant"));

    await expect(authProvider.handleCallback!({})).rejects.toThrow(
      "invalid_grant",
    );
    expect(location()).toBe("/events?filter=1#top");
  });

  it("does not keep an expired session", async () => {
    getUser.mockResolvedValue({ ...signedIn, expired: true });
    signinRedirectCallback.mockRejectedValue(new Error("invalid_grant"));

    await expect(authProvider.handleCallback!({})).rejects.toThrow(
      "invalid_grant",
    );
  });

  it("processes an error response without a state", async () => {
    getUser.mockResolvedValue(signedIn);
    signinRedirectCallback.mockRejectedValue(new Error("access_denied"));
    globalThis.history.replaceState(
      {},
      "",
      "/?error=access_denied&error_description=d&error_uri=u",
    );

    await expect(authProvider.getPermissions!({})).resolves.toBe("admin");
    expect(location()).toBe("/");
  });
});
