const assert = require('node:assert/strict');
const { spawnSync } = require('node:child_process');
const fs = require('node:fs');
const os = require('node:os');
const path = require('node:path');
const test = require('node:test');

const script = path.resolve(__dirname, '../sync-version.js');

function fixture(t, lock) {
  const cwd = fs.mkdtempSync(path.join(os.tmpdir(), 'bigtools-version-'));
  t.after(() => fs.rmSync(cwd, { recursive: true, force: true }));
  fs.mkdirSync(path.join(cwd, 'src-tauri'));
  const write = (name, data) => fs.writeFileSync(path.join(cwd, name), data);
  write('package.json', '{"version":"1.0.9"}');
  write('src-tauri/tauri.conf.json', '{"version":"1.0.9"}');
  write('src-tauri/Cargo.toml', '[package]\nname = "big-tools"\nversion = "1.0.9"\n');
  write('Cargo.lock', lock);
  return {
    run: () => spawnSync(process.execPath, [script], { cwd, encoding: 'utf8' }),
    lock: () => fs.readFileSync(path.join(cwd, 'Cargo.lock'), 'utf8'),
  };
}

const app = '[[package]]\nname = "big-tools"\nversion = "1.0.8"\n';
const registry = app + 'source = "registry+https://example.invalid/index"\n';

test('sync repairs only the workspace app when the manifests were already bumped', t => {
  const other = '[[package]]\nname = "bigtools-cli"\nversion = "0.1.0"\n';
  for (const eol of ['\n', '\r\n']) {
    const lock = entry => ('version = 4\n\n' + registry + '\n' + entry + '\n' + other).replaceAll('\n', eol);
    const project = fixture(t, lock(app));
    const expected = lock(app.replace('1.0.8', '1.0.9'));
    for (let i = 0; i < 2; i++) {
      const result = project.run();
      assert.equal(result.status, 0, result.stderr);
      assert.equal(project.lock(), expected);
    }
  }
});

test('a missing or ambiguous workspace entry fails without rewriting any dependency', t => {
  for (const lock of [registry, app + '\n' + app]) {
    const project = fixture(t, lock);
    const result = project.run();
    assert.notEqual(result.status, 0);
    assert.match(result.stderr, /local big-tools package.*Cargo\.lock/);
    assert.equal(project.lock(), lock);
  }
});
