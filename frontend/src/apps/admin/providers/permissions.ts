// Without authentication the backend treats every request as an admin, so the UI does too:
// only an explicit "user" (from authProvider.getPermissions) hides the admin resources.
export const isAdmin = (permissions: unknown): boolean =>
  permissions !== "user";
