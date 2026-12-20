const assert = require("node:assert/strict");
const fs = require("node:fs");
const os = require("node:os");
const path = require("node:path");
const crypto = require("node:crypto");
const { spawnSync } = require("node:child_process");
const test = require("node:test");

const workflowPath = path.join(__dirname, "..", "..", ".github", "workflows", "release.yml");
const workflow = fs.readFileSync(workflowPath, "utf8");
const repoRoot = path.resolve(__dirname, "../..");
const bash = process.platform === "win32"
  ? path.join(process.env.ProgramFiles, "Git", "bin", "bash.exe")
  : "bash";

function jobBody(name, nextName) {
  const startMarker = `  ${name}:`;
  const start = workflow.indexOf(startMarker);
  assert.notEqual(start, -1, `missing ${name} job`);
  const end = nextName ? workflow.indexOf(`  ${nextName}:`, start + startMarker.length) : workflow.length;
  assert.notEqual(end, -1, `missing ${nextName} job`);
  return workflow.slice(start, end);
}

function shellScripts(job) {
  return [...job.matchAll(/        run: \|\r?\n((?:          .*\r?\n|\r?\n)+)/g)]
    .map((match) => match[1].replace(/^          /gm, "").replace(/\r/g, ""));
}

test("desktop test installers and published builds receive the same dedicated Google registration", () => {
  assert.ok(workflow.includes('BIGTOOLS_REQUIRE_GOOGLE_DESKTOP: ${{ vars.BIGTOOLS_REQUIRE_GOOGLE_DESKTOP }}'));
  const prepare = jobBody("prepare-release", "prepare-frontend");
  const check = prepare.indexOf('verify_google_desktop.cjs "${{ steps.publish_mode.outputs.PUBLISH }}"');
  assert.ok(check > 0 && check < prepare.indexOf('gh release create'));
  for (const [job, next, executable] of [
    ["build-windows", "build-macos-aarch64", '"target/${WINDOWS_TARGET}/release/big-tools.exe"'],
    ["build-macos-aarch64", "build-macos-x86_64", "target/aarch64-apple-darwin/release/big-tools"],
    ["build-macos-x86_64", "build-macos-universal", "target/x86_64-apple-darwin/release/big-tools"],
    ["build-linux", "build-linux-cli", "target/release/big-tools"],
  ]) {
    const build = jobBody(job, next).split(/\r?\n      - /).find(step => /^name: .*Build .* app\r?\n/.test(step));
    assert.ok(build, "missing desktop build in " + job);
    for (const key of ["BIGTOOLS_PUBLIC_GOOGLE_DESKTOP_ID", "BIGTOOLS_PUBLIC_GOOGLE_DESKTOP_SECRET"]) {
      assert.ok(build.includes(key + ": ${{ secrets." + key + " }}"));
      assert.ok(prepare.includes(key + ": ${{ secrets." + key + " }}"));
    }
    const verify = build.indexOf('verify_google_desktop.cjs "${{ needs.prepare-release.outputs.publish }}" ' + executable);
    assert.ok(verify > build.indexOf(' build --ci') && build.indexOf(' build --ci') >= 0, job);
  }
});

test("release checks allow unrelated updates but reject missing required, incomplete or stale registrations without exposing values", (t) => {
  const { verifyGoogleDesktop } = require('./verify_google_desktop.cjs');
  const folder = fs.mkdtempSync(path.join(os.tmpdir(), 'bigtools-test-registration-'));
  t.after(() => fs.rmSync(folder, { recursive: true, force: true }));
  const binary = path.join(folder, 'fixture.bin');
  const id = 'test-registration.apps.googleusercontent.com';
  const secret = 'synthetic-registration-value';
  const env = { BIGTOOLS_PUBLIC_GOOGLE_DESKTOP_ID: id, BIGTOOLS_PUBLIC_GOOGLE_DESKTOP_SECRET: secret };
  const required = { BIGTOOLS_REQUIRE_GOOGLE_DESKTOP: 'true' };
  assert.equal(verifyGoogleDesktop({ env: {}, publish: 'false' }), false);
  assert.equal(verifyGoogleDesktop({ env: {}, publish: 'true' }), false);
  assert.equal(verifyGoogleDesktop({ env: required, publish: 'false' }), false);
  for (const inputs of [required, { BIGTOOLS_PUBLIC_GOOGLE_DESKTOP_ID: id }, { BIGTOOLS_PUBLIC_GOOGLE_DESKTOP_SECRET: secret },
    { ...env, BIGTOOLS_PUBLIC_GOOGLE_DESKTOP_ID: 'bad' }, { ...env, BIGTOOLS_PUBLIC_GOOGLE_DESKTOP_SECRET: ' ' }]) {
    assert.throws(() => verifyGoogleDesktop({ env: inputs, publish: 'true' }), /Missing or invalid/);
  }
  assert.throws(() => verifyGoogleDesktop({ env: required }), /Missing or invalid/);
  assert.equal(verifyGoogleDesktop({ env: { ...required, ...env }, publish: 'true' }), true);
  assert.equal(verifyGoogleDesktop({ env, publish: 'true' }), true);
  for (const contents of [id, secret, 'stale']) {
    fs.writeFileSync(binary, contents);
    assert.throws(() => verifyGoogleDesktop({ env, binary, publish: 'true' }), /compiled desktop/);
  }
  const failed = spawnSync(process.execPath, [path.join(__dirname, 'verify_google_desktop.cjs'), 'true', binary],
    { env: { ...process.env, ...env }, encoding: 'utf8' });
  assert.equal(failed.status, 1);
  assert.match(failed.stderr, /compiled desktop/);
  for (const value of [id, secret]) assert.ok(!(failed.stdout + failed.stderr).includes(value));
  fs.writeFileSync(binary, `MZ\0${id}\0${secret}\0`);
  assert.equal(verifyGoogleDesktop({ env, binary, publish: 'true' }), true);
});

test("release remains draft until all assets, manifests, and checksums are ready", () => {
  const prepare = jobBody("prepare-release", "build-windows");
  const finalize = jobBody("finalize-legacy-latest", "publish-release");
  const publish = jobBody("publish-release", "validate-release-artifacts");

  assert.match(prepare, /gh release create "\$\{TAG\}" --verify-tag --draft/);
  assert.doesNotMatch(prepare, /--draft=false/);
  assert.doesNotMatch(finalize, /--draft=false/);
  assert.match(publish, /needs:[\s\S]*finalize-legacy-latest/);
  assert.match(publish, /gh release edit "\$\{TAG\}" --draft=false --prerelease=false --latest/);
});

test("public updater verification runs only after publication", () => {
  const publish = jobBody("publish-release", "validate-release-artifacts");


  assert.match(publish, /Verify complete published updater state/);
  assert.match(publish, /verify_published_updater_manifests\.cjs/);
  assert.doesNotMatch(workflow, /update-homebrew-cask/);
});

test("every release upload uses the draft-safe retry helper", () => {
  assert.doesNotMatch(workflow, /gh release upload/);
  for (const [job, next] of [
    ["build-windows", "build-macos-aarch64"],
    ["build-macos-aarch64", "build-macos-x86_64"],
    ["build-macos-x86_64", "build-macos-universal"],
    ["build-macos-universal", "build-linux"],
    ["build-linux", "build-linux-cli"],
    ["build-linux-cli", "finalize-legacy-latest"],
    ["finalize-legacy-latest", "publish-release"],
  ]) {
    const body = jobBody(job, next);
    assert.match(body, /actions\/checkout@v4/);
    assert.match(body, /actions\/setup-node@v4/);
    assert.match(body, /node scripts\/release\/upload_release_assets\.cjs/);
  }
});

test("standalone Linux CLI archives join release checksums and validation", () => {
  const cli = jobBody("build-linux-cli", "finalize-legacy-latest");
  const checksums = jobBody("finalize-legacy-latest", "publish-release");
  const validation = jobBody("validate-release-artifacts");

  assert.match(cli, /arch: x86_64[\s\S]*arch: aarch64/);
  assert.match(cli, /cargo build --locked --release --package bigtools-cli/);
  assert.match(cli, /tar -xzf .*\n.*ldd /);
  assert.match(cli, /env -u DISPLAY -u WAYLAND_DISPLAY/);
  assert.match(cli, /name: linux-cli-/);
  assert.doesNotMatch(cli, /prepare-frontend|tauri build|libwebkit2gtk-dev/);
  assert.match(checksums, /needs:[\s\S]*?- build-linux-cli/);
  assert.match(validation, /needs:[\s\S]*?- build-linux-cli/);
  assert.match(validation, /pattern: linux-cli-\*\n\s+path: validation-workspace\/release-assets/);
  assert.match(validation, /for arch in x86_64 aarch64; do\n\s+test -f .*bigtools-cli_/);
});

test("macOS release builds use the wrapper that cleans temporary DMG mounts", () => {
  for (const [job, next, target] of [
    ["build-macos-aarch64", "build-macos-x86_64", "aarch64-apple-darwin"],
    ["build-macos-x86_64", "build-macos-universal", "x86_64-apple-darwin"],
  ]) {
    assert.ok(jobBody(job, next).includes(`node scripts/tauri.cjs build --ci --target ${target}`));
  }
  assert.match(jobBody("build-macos-universal", "build-linux"), /node scripts\/tauri.cjs bundle --ci --target universal-apple-darwin/);
});

test("all macOS releases use ad-hoc app signing and protected updater signing", () => {
  for (const [job, next] of [
    ["build-macos-aarch64", "build-macos-x86_64"],
    ["build-macos-x86_64", "build-macos-universal"],
    ["build-macos-universal", "build-linux"],
  ]) {
    const body = jobBody(job, next);
    assert.equal(require('../../src-tauri/tauri.conf.json').bundle.macOS.signingIdentity, '-');
    const build = body.search(/node scripts\/tauri.cjs (build|bundle)/);
    const dmg = body.indexOf('inject-dmg-readme.cjs');
    assert.match(body, /TAURI_SIGNING_PRIVATE_KEY_PASSWORD: .*secrets.BIGTOOLS_UPDATER_PASSWORD/);
    const stage = body.indexOf('stage_release_assets.cjs');
    const upload = body.indexOf('upload_release_assets.cjs');
    assert.ok(build >= 0 && build < dmg && dmg < stage && stage < upload, job);
    assert.match(body, /TAURI_SIGNING_PRIVATE_KEY: .*secrets.BIGTOOLS_UPDATER_KEY/);
  }
  assert.doesNotMatch(jobBody('build-windows', 'build-macos-aarch64'), /APPLE_PASSWORD/);
  assert.doesNotMatch(jobBody('build-linux', 'finalize-legacy-latest'), /APPLE_PASSWORD/);
});

test("Universal consumes this run's verified thin inputs and does not recompile", () => {
  const universal = jobBody("build-macos-universal", "build-linux");
  assert.match(universal, /needs:\s+- prepare-release\s+- build-macos-aarch64\s+- build-macos-x86_64/);
  assert.match(universal, /macos-universal.cjs --mode merge/);
  assert.doesNotMatch(universal, /tauri\.cjs build|npx tauri build|setup-go|host-build-cache/);
  for (const [job, next, name, target] of [
    ["build-macos-aarch64", "build-macos-x86_64", "aarch64", "aarch64-apple-darwin"],
    ["build-macos-x86_64", "build-macos-universal", "x86_64", "x86_64-apple-darwin"],
  ]) {
    const producer = jobBody(job, next);
    assert.match(producer, /macos-universal.cjs --mode stage/);
    assert.ok(producer.includes(`name: universal-inputs-${name}`));
    assert.ok(universal.includes(`name: universal-inputs-${name}`));
    assert.ok(universal.includes(`path: universal-inputs/${target}`));
    assert.match(producer, /if-no-files-found: error/);
  }
});

test("release caches are separated by platform and only trusted main runs populate them", () => {
  const cache = fs.readFileSync(path.join(__dirname, "../../.github/actions/host-build-cache/action.yml"), "utf8");
  const mac = fs.readFileSync(path.join(__dirname, "../../.github/actions/macos-release-cache/action.yml"), "utf8");
  assert.match(mac, /shared-key: macos-tauri-release-v1-.*inputs.target/);
  const { windowsMatrix } = require('./release_scope.cjs');
  assert.equal(windowsMatrix('all').find(row => row.arch === 'arm64').cache_target, 'windows-aarch64');
  assert.deepEqual(windowsMatrix('windows-x64-nsis').map(row => [row.arch, row.bundles, row.portable]), [['x64', 'nsis', false]]);
  assert.match(workflow, /target: linux-.*matrix.label/);
  assert.match(cache, /shared-key: host-release-v2-\$\{\{ inputs.target \}\}/);
  assert.match(cache, /workspaces: "\. -> target"/);
  assert.match(cache, /cache-workspace-crates: "false"/);
  const save = cache.match(/save-if: (.*)/)[1];
  assert.equal(save, "${{ github.ref == 'refs/heads/main' && (github.event_name == 'push' || github.event_name == 'workflow_dispatch') }}");
  assert.match(cache, /github.ref != 'refs\/heads\/main'\s+uses: actions\/cache\/restore@v4/);
  assert.match(cache, /if: >-\s+runner.os != 'macOS' && github.ref == 'refs\/heads\/main' &&[\s\S]*?uses: actions\/cache@v4/);
  const tools = [...cache.matchAll(/path: (.+)\s+key: (.+)\s+restore-keys: \|\s+(.+)/g)];
  assert.equal(tools.length, 2);
  assert.deepEqual(tools[0].slice(1), tools[1].slice(1));
  assert.doesNotMatch(workflow, /Library\/Caches\/tauri|uses: swatinem\/rust-cache/);
});

test('Windows cache maintenance matches release settings and cannot sign or publish', () => {
  const warm = fs.readFileSync(path.join(repoRoot, '.github/workflows/windows-cache.yml'), 'utf8');
  const cache = fs.readFileSync(path.join(repoRoot, '.github/actions/host-build-cache/action.yml'), 'utf8');
  const win = jobBody('build-windows', 'build-macos-aarch64');
  const [x64] = require('./release_scope.cjs').windowsMatrix('windows-x64-nsis');
  const profiles = text => Object.fromEntries([...text.matchAll(/^\s*(CARGO_PROFILE_RELEASE_\w+): (.+)$/gm)].map(m => m.slice(1)));
  assert.deepEqual(profiles(warm), profiles(workflow));
  assert.ok(warm.includes(`runs-on: ${x64.platform}`));
  assert.ok(warm.includes(`WINDOWS_TARGET: ${x64.target}`));
  assert.ok(warm.split(/\r?\n/).some(line => line.trim() === `target: ${x64.cache_target}`));
  assert.equal(warm.match(/dtolnay\/rust-toolchain@\S+/)[0], win.match(/dtolnay\/rust-toolchain@\S+/)[0]);
  assert.match(warm, /branches: \[main\]/);
  assert.match(warm, /if: github.ref == 'refs\/heads\/main'/);
  assert.match(warm, /permissions:\s+contents: read/);
  assert.doesNotMatch(warm, /secrets\.|gh release|upload-artifact|contents: write|pull_request/);
  assert.match(warm, /uses: \.\/\.github\/actions\/host-build-cache[\s\S]+warm: "true"/);
  assert.match(cache, /lookup-only: \$\{\{ inputs.warm \}\}/);
  assert.match(cache, /value: \$\{\{ steps.rust.outputs.cache-hit \}\}/);
  assert.match(warm, /if: steps.deps.outputs.cache-hit != 'true'\s+shell: bash\s+run: \|[\s\S]*?createUpdaterArtifacts":false/);
  assert.doesNotMatch(win, /warm:|lookup-only:/);
  assert.match(win, /TAURI_SIGNING_PRIVATE_KEY: .*secrets.BIGTOOLS_UPDATER_KEY/);
  assert.match(win, /node scripts\/tauri.cjs build --ci/);
  assert.match(workflow, /push:\s+tags:\s+- "v\*"/);
});

test('Windows and frontend builds reuse npm downloads across version bumps, never node_modules', () => {
  const install = fs.readFileSync(path.join(repoRoot, '.github/actions/install-release-deps/action.yml'), 'utf8');
  for (const job of [jobBody('prepare-frontend', 'build-windows'), jobBody('build-windows', 'build-macos-aarch64')]) {
    assert.match(job, /actions\/setup-node@v4[\s\S]+uses: \.\/\.github\/actions\/install-release-deps/);
    assert.doesNotMatch(job, /cache: "?npm/);
  }
  assert.match(install, /npm config get cache/);
  assert.match(install, /restore-keys: \$\{\{ steps.npm.outputs.prefix \}\}/);
  assert.match(install, /actions\/cache\/save@v4\s+if: >-\s+github.ref == 'refs\/heads\/main' &&/);
  assert.match(install, /npm ci --ignore-scripts --prefer-offline/);
  assert.doesNotMatch(install, /node_modules/);
});

test("finalizes from one download, checksums the freshly generated manifest and stops if a signature is missing", {
  skip: process.platform === "win32",
}, (context) => {
  const directory = fs.mkdtempSync(path.join(os.tmpdir(), "cockpit-release-finalize-"));
  context.after(() => fs.rmSync(directory, { recursive: true, force: true }));
  const fixtures = path.join(directory, "draft");
  const metadata = path.join(directory, "release-metadata");
  fs.mkdirSync(fixtures);
  fs.mkdirSync(metadata);
  fs.writeFileSync(path.join(metadata, "release-notes.md"), "Release notes");
  fs.writeFileSync(path.join(metadata, "published-at.txt"), "2026-11-18T02:00:00Z");
  const installers = [
    "big.Tools_aarch64.app.tar.gz", "big.Tools_x64.app.tar.gz",
    "big.Tools_1.2.3_x64_en-US.msi", "big.Tools_1.2.3_x64-setup.exe",
    "big.Tools_1.2.3_arm64-setup.exe",
    "big.Tools_1.2.3_amd64.AppImage", "big.Tools_1.2.3_aarch64.AppImage",
    "big.Tools_1.2.3_amd64.deb", "big.Tools_1.2.3_arm64.deb",
    "big.Tools-1.2.3-1.x86_64.rpm", "big.Tools-1.2.3-1.aarch64.rpm",
  ];
  for (const installer of installers) {
    fs.writeFileSync(path.join(fixtures, installer), "installer");
    fs.writeFileSync(path.join(fixtures, installer + ".sig"), "test-signature");
  }
  const cliArchives = ["bigtools-cli_1.2.3_linux_x86_64.tar.gz", "bigtools-cli_1.2.3_linux_aarch64.tar.gz"];
  for (const archive of cliArchives) {
    fs.writeFileSync(path.join(fixtures, archive), archive);
  }
  fs.writeFileSync(path.join(fixtures, "latest.json"), "stale draft manifest");
  fs.writeFileSync(path.join(fixtures, "SHA256SUMS.txt"), "stale checksum");

  const scripts = shellScripts(jobBody("finalize-legacy-latest", "publish-release"));
  const fakeCommands = [
    'gh() { test "$1 $2" = "release download" || return 99; echo "DOWNLOAD"; cp draft/* release-assets/; }',
    'node() { if [[ "$1" == scripts/release/upload_release_assets.cjs ]]; then echo "UPLOAD $*"; else "$NODE_BIN" "$REPO_ROOT/$1" "${@:2}"; fi; }',
  ];
  const run = () => spawnSync(bash, ["--noprofile", "--norc", "-e", "-o", "pipefail", "-c", [...fakeCommands, ...scripts].join("\n")], {
    cwd: directory,
    encoding: "utf8",
    env: { ...process.env, NODE_BIN: process.execPath, REPO_ROOT: repoRoot, VERSION: "1.2.3", GITHUB_REPOSITORY: "example/big-tools" },
  });
  const good = run();
  assert.ifError(good.error);
  assert.equal(good.status, 0, good.stderr);
  assert.equal(good.stdout.match(/^DOWNLOAD$/gm)?.length, 1);
  assert.match(good.stdout, /UPLOAD .* v1\.2\.3 latest\.json SHA256SUMS\.txt/);
  const latest = fs.readFileSync(path.join(directory, "latest.json"));
  const checksum = crypto.createHash("sha256").update(latest).digest("hex");
  const lines = fs.readFileSync(path.join(directory, "SHA256SUMS.txt"), "utf8").trim().split("\n");
  assert.ok(lines.includes(checksum + "  latest.json"));
  for (const archive of cliArchives) {
    assert.ok(lines.includes(crypto.createHash("sha256").update(archive).digest("hex") + "  " + archive));
  }
  assert.equal(lines.length, installers.length * 2 + cliArchives.length + 1);

  fs.rmSync(path.join(directory, "release-assets"), { recursive: true });
  fs.rmSync(path.join(fixtures, installers[0] + ".sig"));
  const missing = run();
  assert.ifError(missing.error);
  assert.notEqual(missing.status, 0);
  assert.match(missing.stderr, /Missing signature file/);
  assert.doesNotMatch(missing.stdout, /UPLOAD/);
});

function runPublishJob(overrides = {}) {
  const scripts = shellScripts(jobBody("publish-release", "validate-release-artifacts"));
  assert.equal(scripts.length, 2, "expected publication and verification shell steps");
  const result = spawnSync(bash, ["--noprofile", "--norc", "-e", "-o", "pipefail", "-c", `
    gh() {
      case "$1 $2" in
        "release view") printf '%s\\n' "$TEST_DRAFT"; return "$TEST_VIEW_STATUS" ;;
        "release edit") echo "EDIT $*"; return "$TEST_EDIT_STATUS" ;;
        *) echo "Unexpected gh command: $*" >&2; return 99 ;;
      esac
    }
    node() { echo "VERIFY $*"; return "$TEST_VERIFY_STATUS"; }
    ${scripts.join("\n")}
  `], {
    encoding: "utf8",
    env: {
      ...process.env,
      VERSION: "1.2.3",
      GITHUB_REPOSITORY: "example/big-tools",
      PUBLISHED_TARGETS: "windows-x86_64-nsis",
      TEST_DRAFT: "true",
      TEST_VIEW_STATUS: "0",
      TEST_EDIT_STATUS: "0",
      TEST_VERIFY_STATUS: "0",
      ...overrides,
    },
  });
  assert.ifError(result.error);
  return result;
}

test("failed public verification can be retried without republishing the release", () => {
  const first = runPublishJob({ TEST_VERIFY_STATUS: "1" });
  assert.equal(first.status, 1, first.stderr);
  assert.match(first.stdout, /EDIT release edit v1\.2\.3 --draft=false --prerelease=false --latest/);
  assert.match(first.stdout, /VERIFY scripts\/release\/verify_published_updater_manifests\.cjs/);

  const retry = runPublishJob({ TEST_DRAFT: "false" });
  assert.equal(retry.status, 0, retry.stderr);
  assert.doesNotMatch(retry.stdout, /EDIT /);
  assert.match(retry.stdout, /VERIFY scripts\/release\/verify_published_updater_manifests\.cjs --version 1\.2\.3 --repo example\/big-tools/);
  assert.match(retry.stdout, /--legacy/);
});

test("verification failure still fails a retry of an already public release", () => {
  const result = runPublishJob({ TEST_DRAFT: "false", TEST_VERIFY_STATUS: "1" });
  assert.equal(result.status, 1, result.stderr);
  assert.doesNotMatch(result.stdout, /EDIT /);
  assert.match(result.stdout, /VERIFY /);
});

test("release lookup and publication failures stop before public verification", () => {
  for (const overrides of [
    { TEST_VIEW_STATUS: "1" },
    { TEST_EDIT_STATUS: "1" },
    { TEST_DRAFT: "null" },
  ]) {
    const result = runPublishJob(overrides);
    assert.equal(result.status, 1, result.stderr);
    assert.doesNotMatch(result.stdout, /VERIFY /);
  }
});

test("Linux AppImage builds exclude host-graphics libwayland libraries", () => {
  const linux = jobBody("build-linux", "build-linux-cli");
  assert.match(linux, /LINUXDEPLOY_EXCLUDED_LIBRARIES: libwayland-\*/);
  assert.match(linux, /npx tauri build --ci --config src-tauri\/tauri\.prebuilt-frontend\.conf\.json/);

  const packageJson = JSON.parse(
    fs.readFileSync(path.join(repoRoot, "package.json"), "utf8"),
  );
  const cliVersion = packageJson.devDependencies["@tauri-apps/cli"];
  const [major, minor] = String(cliVersion).replace(/^\^/, "").split(".").map(Number);
  assert.ok(
    major > 2 || (major === 2 && minor >= 12),
    `@tauri-apps/cli ${cliVersion} is too old to honor LINUXDEPLOY_EXCLUDED_LIBRARIES`,
  );
});
