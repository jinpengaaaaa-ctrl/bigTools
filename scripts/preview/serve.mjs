import { createServer } from 'vite';
import { readFile } from 'node:fs/promises';
import path from 'node:path';
import { fileURLToPath } from 'node:url';

// Only this development entry point loads the synthetic desktop bridge.
const root = fileURLToPath(new URL('../../', import.meta.url));
const bridge = fileURLToPath(new URL('./desktop-demo.js', import.meta.url));
const server = await createServer({
  configFile: path.join(root, 'vite.config.ts'),
  mode: 'browser-preview',
  plugins: [{
    name: 'bigtools-local-browser-preview',
    apply: 'serve',
    transformIndexHtml: { order: 'pre', async handler() {
      return [{ tag: 'script', children: await readFile(bridge, 'utf8'), injectTo: 'head-prepend' }];
    } },
    configureServer(dev) {
      dev.watcher.add(bridge);
      dev.watcher.on('change', file => { if (path.resolve(file) === bridge) dev.ws.send({ type: 'full-reload' }); });
    },
  }],
  server: {
    host: '127.0.0.1', port: 4177, strictPort: true, hmr: { host: '127.0.0.1', port: 4177 },
    headers: {
      'Content-Security-Policy': "connect-src 'self' ws://127.0.0.1:4177; img-src 'self' data: blob:; frame-src 'none'; form-action 'none'; object-src 'none'",
      'Referrer-Policy': 'no-referrer',
    },
    fs: { strict: true, deny: ['.env', '.env.*', '*.{crt,pem,key,p12,db,sqlite,log}', '**/.git/**', '**/.local/**', '**/.upstream/**', '**/设计/**', '**/src-tauri/**', '**/.github/**'] },
  },
});
await server.listen();
server.printUrls();
