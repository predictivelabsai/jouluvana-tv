import { createHmac } from 'crypto';

// Builds the signed jv_admin cookie exactly like internal/web/admin.go (adminToken):
//   base64url(email) "." exp "." hex(HMAC-SHA256(SESSION_SECRET, "admin|" + email + "|" + exp))
// Used only against staging, where SESSION_SECRET is known, to test the allowlist logic without a real Google login.
export function adminToken(secret: string, email: string, expUnix = Math.floor(Date.now() / 1000) + 3600, signWith = secret): string {
  const e = email.toLowerCase().trim();
  const sig = createHmac('sha256', signWith).update('admin|' + e + '|' + expUnix).digest('hex');
  return Buffer.from(e).toString('base64url') + '.' + expUnix + '.' + sig;
}
