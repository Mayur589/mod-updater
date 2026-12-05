#!/usr/bin/env node
import { spawn } from 'node:child_process';
import fs from 'node:fs';
import net from 'node:net';
import path from 'node:path';
import process from 'node:process';

const REPO_ROOT = path.resolve(import.meta.dirname, '..', '..', '..', '..');
const HELIUM_BIN = process.env.MOD_UPDATER_BROWSER || '/Applications/Helium.app/Contents/MacOS/Helium';

function parseArgs(argv) {
  const [cmd, ...rest] = argv;
  const opts = {};
  for (let i = 0; i < rest.length; i++) {
    const arg = rest[i];
    if (!arg.startsWith('--')) continue;
    const key = arg.slice(2);
    const next = rest[i + 1];
    if (next === undefined || next.startsWith('--')) {
      opts[key] = true;
    } else {
      opts[key] = next;
      i++;
    }
  }
  return { cmd, opts };
}

function fail(msg) {
  console.error(`ERROR: ${msg}`);
  process.exit(1);
}

function getFreePort() {
  return new Promise((resolve, reject) => {
    const srv = net.createServer();
    srv.unref();
    srv.on('error', reject);
    srv.listen(0, '127.0.0.1', () => {
      const { port } = srv.address();
      srv.close((err) => (err ? reject(err) : resolve(port)));
    });
  });
}

function isPortInUse(port, host = '127.0.0.1') {
  return new Promise((resolve) => {
    const sock = net.connect({ port, host });
    sock.once('connect', () => {
      sock.destroy();
      resolve(true);
    });
    sock.once('error', () => {
      sock.destroy();
      resolve(false);
    });
  });
}

function isAlive(pid) {
  if (!pid || typeof pid !== 'number') return false;
  try {
    process.kill(pid, 0);
    return true;
  } catch {
    return false;
  }
}

function readState(runDir) {
  if (!runDir) fail('--run-dir is required');
  const statePath = path.join(runDir, 'state.json');
  if (!fs.existsSync(statePath)) fail(`missing state.json in ${runDir}`);
  return JSON.parse(fs.readFileSync(statePath, 'utf8'));
}

async function fetchPageHtml(url) {
  const res = await fetch(url, {
    headers: { Accept: 'text/html' },
    signal: AbortSignal.timeout(2000),
  });
  const text = await res.text();
  return { status: res.status, text };
}

async function cdpEval(wsUrl, expression) {
  return new Promise((resolve, reject) => {
    const ws = new WebSocket(wsUrl);
    let settled = false;
    const timer = setTimeout(() => {
      if (!settled) {
        settled = true;
        ws.close();
        reject(new Error('CDP evaluation timed out'));
      }
    }, 15000);

    ws.addEventListener('open', () => {
      ws.send(
        JSON.stringify({
          id: 1,
          method: 'Runtime.evaluate',
          params: { expression, awaitPromise: true, returnByValue: true },
        })
      );
    });

    ws.addEventListener('message', (ev) => {
      const msg = JSON.parse(ev.data.toString());
      if (msg.id !== 1) return;
      clearTimeout(timer);
      settled = true;
      ws.close();
      if (msg.error) return reject(new Error(msg.error.message));
      if (msg.result?.exceptionDetails) {
        return reject(new Error(msg.result.exceptionDetails.text || 'JS exception'));
      }
      resolve(msg.result?.result?.value);
    });

    ws.addEventListener('error', (err) => {
      if (!settled) {
        clearTimeout(timer);
        settled = true;
        reject(err);
      }
    });
  });
}

async function cdpCall(wsUrl, method, params = {}) {
  return new Promise((resolve, reject) => {
    const ws = new WebSocket(wsUrl);
    let settled = false;
    const timer = setTimeout(() => {
      if (!settled) {
        settled = true;
        ws.close();
        reject(new Error(`CDP ${method} timed out`));
      }
    }, 15000);

    ws.addEventListener('open', () => {
      ws.send(JSON.stringify({ id: 1, method, params }));
    });

    ws.addEventListener('message', (ev) => {
      const msg = JSON.parse(ev.data.toString());
      if (msg.id !== 1) return;
      clearTimeout(timer);
      settled = true;
      ws.close();
      if (msg.error) return reject(new Error(msg.error.message));
      resolve(msg.result);
    });

    ws.addEventListener('error', (err) => {
      if (!settled) {
        clearTimeout(timer);
        settled = true;
        reject(err);
      }
    });
  });
}

async function waitForPageTarget(cdpPort, urlPrefix) {
  for (let i = 0; i < 40; i++) {
    try {
      const res = await fetch(`http://127.0.0.1:${cdpPort}/json/list`);
      const targets = await res.json();
      const page = targets.find((t) => t.type === 'page' && t.url.startsWith(urlPrefix));
      if (page?.webSocketDebuggerUrl) return page.webSocketDebuggerUrl;
    } catch {
      // Browser CDP server not up yet.
    }
    await new Promise((r) => setTimeout(r, 250));
  }
  throw new Error(`CDP target for ${urlPrefix} did not appear on port ${cdpPort}`);
}

async function cmdLaunch(opts) {
  const viteInUse = (await isPortInUse(5173, '127.0.0.1')) || (await isPortInUse(5173, '::1'));
  if (viteInUse) {
    fail('Port 5173 is already in use; refusing to collide with an existing Vite/Wails dev instance.');
  }

  if (!fs.existsSync(HELIUM_BIN)) {
    fail(`Browser binary not found at ${HELIUM_BIN} (set MOD_UPDATER_BROWSER to a Chromium binary).`);
  }

  const runDir = path.resolve(
    opts['run-dir'] || `/tmp/mod-updater-verify-${Date.now()}-${process.pid}`
  );
  const evidenceDir = path.resolve(opts['evidence-dir'] || path.join(runDir, 'evidence'));
  const homeDir = path.join(runDir, 'home');
  const modsDir = path.join(runDir, 'mods');
  const backupDir = path.join(runDir, 'backup');
  const profileDir = path.join(runDir, 'helium-profile');

  for (const dir of [runDir, evidenceDir, homeDir, modsDir, backupDir, profileDir]) {
    fs.mkdirSync(dir, { recursive: true });
  }

  const devPort = opts.port ? Number(opts.port) : await getFreePort();
  const cdpPort = await getFreePort();
  const devUrl = `http://127.0.0.1:${devPort}`;
  const logPath = path.join(runDir, 'wails.log');
  const logFd = fs.openSync(logPath, 'w');

  const env = {
    ...process.env,
    HOME: homeDir,
    GOPATH: process.env.GOPATH || '/Users/mayur/go',
    GOCACHE: process.env.GOCACHE || '/Users/mayur/Library/Caches/go-build',
    GOMODCACHE: process.env.GOMODCACHE || '/Users/mayur/go/pkg/mod',
    npm_config_cache: process.env.npm_config_cache || '/Users/mayur/.npm-cache',
  };

  const wailsProc = spawn(
    'wails',
    ['dev', '-devserver', `127.0.0.1:${devPort}`, '-noreload', '-nogorebuild', '-nocolour'],
    { cwd: REPO_ROOT, env, detached: true, stdio: ['ignore', logFd, logFd] }
  );
  wailsProc.unref();
  fs.closeSync(logFd);

  let browserProc = null;
  try {
    let serverReady = false;
    for (let i = 0; i < 120; i++) {
      await new Promise((r) => setTimeout(r, 500));
      if (!isAlive(wailsProc.pid)) {
        const logTail = fs.readFileSync(logPath, 'utf8').slice(-1500);
        throw new Error(`wails dev exited early:\n${logTail}`);
      }
      const logTxt = fs.readFileSync(logPath, 'utf8');
      if (!logTxt.includes(`navigate to: ${devUrl}`)) continue;
      try {
        const { status, text } = await fetchPageHtml(`${devUrl}/`);
        if (status === 200 && text.includes('/wails/ipc.js') && text.includes('<title>Mod Updater</title>')) {
          serverReady = true;
          break;
        }
      } catch {
        // Wait for HTTP server.
      }
    }
    if (!serverReady) {
      const logTail = fs.existsSync(logPath) ? fs.readFileSync(logPath, 'utf8').slice(-1500) : '';
      throw new Error(`Timed out waiting for wails dev readiness at ${devUrl}\n${logTail}`);
    }

    const browserLogFd = fs.openSync(path.join(runDir, 'browser.log'), 'w');
    browserProc = spawn(
      HELIUM_BIN,
      [
        '--headless=new',
        `--remote-debugging-port=${cdpPort}`,
        `--user-data-dir=${profileDir}`,
        '--no-first-run',
        '--no-default-browser-check',
        '--window-size=1280,960',
        `${devUrl}/`,
      ],
      { detached: true, stdio: ['ignore', browserLogFd, browserLogFd] }
    );
    browserProc.unref();
    fs.closeSync(browserLogFd);

    const cdpWsUrl = await waitForPageTarget(cdpPort, devUrl);

    // Wait until React renders and initial GetConfig() settles.
    let uiReady = false;
    for (let i = 0; i < 40; i++) {
      const statusText = await cdpEval(
        cdpWsUrl,
        `(() => document.querySelector('.status-text')?.textContent || '')()`
      );
      if (statusText && statusText !== 'Ready to scan.') {
        uiReady = true;
        break;
      }
      await new Promise((r) => setTimeout(r, 250));
    }
    if (!uiReady) {
      throw new Error('React UI did not complete initial GetConfig() load');
    }

    const state = {
      runDir,
      evidenceDir,
      homeDir,
      modsDir,
      backupDir,
      configPath: path.join(homeDir, 'Library', 'Application Support', 'mod-updater', 'config.json'),
      devPort,
      devUrl,
      cdpPort,
      cdpWsUrl,
      wailsPid: wailsProc.pid,
      browserPid: browserProc.pid,
      logPath,
    };
    fs.writeFileSync(path.join(runDir, 'state.json'), JSON.stringify(state, null, 2));
    console.log(JSON.stringify(state, null, 2));
  } catch (err) {
    try {
      if (browserProc?.pid) process.kill(-browserProc.pid, 'SIGTERM');
    } catch {}
    try {
      process.kill(-wailsProc.pid, 'SIGTERM');
    } catch {}
    fail(err.message);
  }
}

async function cmdDoctor(opts) {
  const state = readState(opts['run-dir']);
  const checks = {
    wailsAlive: isAlive(state.wailsPid),
    browserAlive: isAlive(state.browserPid),
    httpReady: false,
    wailsBindingsReady: false,
    statusText: '',
  };

  if (!checks.wailsAlive || !checks.browserAlive) {
    console.log(JSON.stringify(checks, null, 2));
    fail('One or more tracked verification processes are not alive');
  }

  const { status, text } = await fetchPageHtml(`${state.devUrl}/`);
  checks.httpReady = status === 200 && text.includes('/wails/ipc.js');

  const ui = await cdpEval(
    state.cdpWsUrl,
    `(() => ({
      title: document.querySelector('h1')?.textContent || '',
      hasBindings: typeof window.go?.main?.App?.GetConfig === 'function',
      statusText: document.querySelector('.status-text')?.textContent || ''
    }))()`
  );
  checks.wailsBindingsReady = Boolean(ui?.hasBindings && ui?.title === 'Mod Updater');
  checks.statusText = ui?.statusText || '';
  checks.url = state.devUrl;
  checks.configPath = state.configPath;

  console.log(JSON.stringify(checks, null, 2));
  if (!checks.httpReady || !checks.wailsBindingsReady) {
    fail('Doctor check failed');
  }
}

async function cmdFill(opts) {
  const state = readState(opts['run-dir']);
  if (!opts.label && !opts.id) fail('--label or --id is required');
  if (opts.value === undefined) fail('--value is required');

  const result = await cdpEval(
    state.cdpWsUrl,
    `(() => {
      const labelText = ${JSON.stringify(opts.label || '')};
      const id = ${JSON.stringify(opts.id || '')};
      const val = ${JSON.stringify(String(opts.value))};
      let el = id ? document.getElementById(id) : null;
      if (!el && labelText) {
        const label = Array.from(document.querySelectorAll('label')).find(
          (l) => l.textContent.trim() === labelText
        );
        if (label?.htmlFor) el = document.getElementById(label.htmlFor);
      }
      if (!el) return { ok: false, error: 'Field not found' };
      const proto = el.tagName === 'SELECT' ? HTMLSelectElement.prototype : HTMLInputElement.prototype;
      const setter = Object.getOwnPropertyDescriptor(proto, 'value')?.set;
      setter.call(el, val);
      el.dispatchEvent(new Event('input', { bubbles: true }));
      el.dispatchEvent(new Event('change', { bubbles: true }));
      return { ok: true, id: el.id, value: el.value };
    })()`
  );
  if (!result?.ok) fail(result?.error || 'fill failed');
  console.log(JSON.stringify(result));
}

async function cmdToggle(opts) {
  const state = readState(opts['run-dir']);
  if (!opts.label) fail('--label is required');
  const target = opts.checked === undefined ? null : opts.checked === 'true';

  const result = await cdpEval(
    state.cdpWsUrl,
    `(() => {
      const labelText = ${JSON.stringify(opts.label)};
      const desired = ${JSON.stringify(target)};
      const label = Array.from(document.querySelectorAll('label')).find(
        (l) => l.textContent.includes(labelText)
      );
      const cb = label?.querySelector('input[type="checkbox"]');
      if (!cb) return { ok: false, error: 'Checkbox not found' };
      if (desired === null || cb.checked !== desired) cb.click();
      return { ok: true, checked: cb.checked };
    })()`
  );
  if (!result?.ok) fail(result?.error || 'toggle failed');
  console.log(JSON.stringify(result));
}

async function cmdClick(opts) {
  const state = readState(opts['run-dir']);
  if (!opts.name) fail('--name is required');

  const result = await cdpEval(
    state.cdpWsUrl,
    `(() => {
      const name = ${JSON.stringify(opts.name)};
      const btn = Array.from(document.querySelectorAll('button')).find(
        (b) =>
          b.textContent.trim() === name ||
          b.getAttribute('aria-label') === name ||
          b.querySelector('.sr-only')?.textContent.trim() === name
      );
      if (!btn) return { ok: false, error: 'Button not found: ' + name };
      if (btn.disabled) return { ok: false, error: 'Button is disabled: ' + name };
      btn.click();
      return { ok: true, clicked: name };
    })()`
  );
  if (!result?.ok) fail(result?.error || 'click failed');
  console.log(JSON.stringify(result));
}

async function cmdWaitStatus(opts) {
  const state = readState(opts['run-dir']);
  if (!opts.contains) fail('--contains is required');
  const timeoutMs = Number(opts.timeout || 15000);
  const start = Date.now();

  while (Date.now() - start < timeoutMs) {
    const statusText = await cdpEval(
      state.cdpWsUrl,
      `(() => document.querySelector('.status-text')?.textContent || '')()`
    );
    if (statusText.includes(opts.contains)) {
      console.log(JSON.stringify({ status: statusText }));
      return;
    }
    await new Promise((r) => setTimeout(r, 200));
  }
  const finalStatus = await cdpEval(
    state.cdpWsUrl,
    `(() => document.querySelector('.status-text')?.textContent || '')()`
  );
  fail(`Timed out waiting for status containing "${opts.contains}" (last: "${finalStatus}")`);
}

async function cmdSnapshot(opts) {
  const state = readState(opts['run-dir']);
  const snap = await cdpEval(
    state.cdpWsUrl,
    `(() => {
      const fields = Array.from(document.querySelectorAll('input, select')).map((el) => {
        const label = el.id
          ? document.querySelector('label[for="' + el.id + '"]')?.textContent.trim()
          : el.closest('label')?.textContent.trim();
        return {
          id: el.id || null,
          label: label || null,
          type: el.type || el.tagName.toLowerCase(),
          value: el.type === 'checkbox' ? el.checked : el.value,
        };
      });
      const buttons = Array.from(document.querySelectorAll('button')).map((b) => ({
        name: b.textContent.trim(),
        disabled: b.disabled,
      }));
      const mods = Array.from(document.querySelectorAll('.list-item')).map((item) => ({
        title: item.querySelector('.list-title')?.textContent.trim() || '',
        details: Array.from(item.querySelectorAll('.list-sub')).map((s) => s.textContent.trim()),
        size: item.querySelector('.chip')?.textContent.trim() || '',
      }));
      const actions = Array.from(document.querySelectorAll('.updates li')).map((li) =>
        Array.from(li.querySelectorAll('span')).map((s) => s.textContent.trim())
      );
      const errors = Array.from(document.querySelectorAll('.errors')).map((box) => ({
        heading: box.querySelector('h3')?.textContent.trim() || '',
        items: Array.from(box.querySelectorAll('li')).map((li) => li.textContent.trim()),
      }));
      const diagnostics = Array.from(document.querySelectorAll('.diagnostics-grid > div')).map((d) => ({
        label: d.querySelector('.diag-label')?.textContent.trim() || '',
        value: d.querySelector('.diag-value')?.textContent.trim() || '',
      }));
      return {
        heading: document.querySelector('h1')?.textContent.trim() || '',
        status: document.querySelector('.status-text')?.textContent.trim() || '',
        meta: Array.from(document.querySelectorAll('.meta span')).map((s) => s.textContent.trim()),
        fields,
        buttons,
        mods,
        actions,
        errors,
        diagnostics,
      };
    })()`
  );

  const outText = JSON.stringify(snap, null, 2);
  if (opts.out) {
    fs.mkdirSync(path.dirname(path.resolve(opts.out)), { recursive: true });
    fs.writeFileSync(path.resolve(opts.out), outText + '\n');
  }
  console.log(outText);
}

async function cmdScreenshot(opts) {
  const state = readState(opts['run-dir']);
  if (!opts.out) fail('--out is required');
  const outPath = path.resolve(opts.out);
  fs.mkdirSync(path.dirname(outPath), { recursive: true });

  const { data } = await cdpCall(state.cdpWsUrl, 'Page.captureScreenshot', {
    format: 'png',
    captureBeyondViewport: true,
  });
  fs.writeFileSync(outPath, Buffer.from(data, 'base64'));
  console.log(JSON.stringify({ screenshot: outPath, bytes: fs.statSync(outPath).size }));
}

async function cmdCleanup(opts) {
  const runDir = opts['run-dir'];
  if (!runDir) fail('--run-dir is required');
  const statePath = path.join(runDir, 'state.json');
  if (fs.existsSync(statePath)) {
    const state = JSON.parse(fs.readFileSync(statePath, 'utf8'));
    for (const pid of [state.browserPid, state.wailsPid]) {
      if (!pid) continue;
      try {
        process.kill(-pid, 'SIGTERM');
      } catch {
        try {
          process.kill(pid, 'SIGTERM');
        } catch {}
      }
    }
    await new Promise((r) => setTimeout(r, 800));
    for (const pid of [state.browserPid, state.wailsPid]) {
      if (isAlive(pid)) {
        try {
          process.kill(-pid, 'SIGKILL');
        } catch {
          try {
            process.kill(pid, 'SIGKILL');
          } catch {}
        }
      }
    }
  }

  for (const rel of ['home', 'helium-profile', 'mods', 'backup', 'state.json', 'wails.log', 'browser.log']) {
    fs.rmSync(path.join(runDir, rel), { recursive: true, force: true });
  }
  console.log(JSON.stringify({ cleaned: runDir, evidenceRetained: fs.existsSync(path.join(runDir, 'evidence')) }));
}

const { cmd, opts } = parseArgs(process.argv.slice(2));
const handlers = {
  launch: cmdLaunch,
  doctor: cmdDoctor,
  fill: cmdFill,
  toggle: cmdToggle,
  click: cmdClick,
  'wait-status': cmdWaitStatus,
  snapshot: cmdSnapshot,
  screenshot: cmdScreenshot,
  cleanup: cmdCleanup,
};

if (!cmd || !handlers[cmd]) {
  fail(`Usage: control-mod-updater.mjs <${Object.keys(handlers).join('|')}> [options]`);
}

handlers[cmd](opts).catch((err) => fail(err.message));
