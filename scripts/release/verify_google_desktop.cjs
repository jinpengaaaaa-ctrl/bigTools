// Check only the publisher's desktop client, never local credentials or user accounts.
const fs = require('node:fs');

function verifyGoogleDesktop({ env, publish, binary }) {
  const id = env.BIGTOOLS_PUBLIC_GOOGLE_DESKTOP_ID ?? '';
  const secret = env.BIGTOOLS_PUBLIC_GOOGLE_DESKTOP_SECRET ?? '';
  // A release without the optional integration must not block unrelated updates.
  // Once enabled for production, losing both secrets must fail the release too.
  const required = publish !== 'false' && env.BIGTOOLS_REQUIRE_GOOGLE_DESKTOP === 'true';
  if (!id && !secret && !required) return false;
  if (!/^[a-zA-Z0-9_-][a-zA-Z0-9._-]*\.apps\.googleusercontent\.com$/.test(id) ||
      id.length > 512 || /\s/.test(id) || !secret || /\s/.test(secret) || Buffer.byteLength(secret) > 1024) {
    throw new Error('Missing or invalid big Tools Google desktop registration. Check both BIGTOOLS_PUBLIC_GOOGLE_DESKTOP_* repository secrets.');
  }
  if (binary !== undefined) {
    // Compare against the exact pair provided to this build. A cached executable
    // from an earlier registration must not be shipped as the current build.
    const bytes = fs.readFileSync(binary);
    if (!bytes.includes(id) || !bytes.includes(secret)) {
      throw new Error('The compiled desktop application is missing the configured Google registration.');
    }
  }
  return true;
}

if (require.main === module) {
  const [, , publish, binary] = process.argv;
  try {
    if (!verifyGoogleDesktop({ env: process.env, publish, binary })) {
      console.warn('::warning::No Google desktop client. This build cannot add Antigravity account cards via Google OAuth on a clean install.');
    } else {
      console.log(binary ? 'Google desktop registration found in the application.' : 'Google desktop registration inputs present.');
    }
  } catch (error) {
    console.error('::error::' + error.message);
    process.exitCode = 1;
  }
}

module.exports = { verifyGoogleDesktop };
