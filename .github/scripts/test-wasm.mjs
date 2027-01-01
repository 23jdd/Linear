// Run a compiled Go js/wasm test binary in a real browser, with no npm
// dependencies. Usage: node .github/scripts/test-wasm.mjs /path/to/test.wasm
import http from "node:http";
import { execFileSync, spawn } from "node:child_process";
import { existsSync, mkdtempSync, readFileSync, realpathSync, rmSync } from "node:fs";
import { tmpdir } from "node:os";
import { basename, dirname, join, resolve } from "node:path";
import { serveFetchFixture } from "./fetch-fixtures.mjs";

const wasmPath = process.argv[2];
if (!wasmPath || !existsSync(wasmPath)) {
  throw new Error("Usage: node .github/scripts/test-wasm.mjs <compiled-wasm-test>");
}
const goroot = execFileSync("go", ["env", "GOROOT"], { encoding: "utf8" }).trim();
const runtimePath = [join(goroot, "lib", "wasm", "wasm_exec.js"),
  join(goroot, "misc", "wasm", "wasm_exec.js")].find(existsSync);
if (!runtimePath) throw new Error("Could not locate the Go WASM runtime");

function locateBrowser() {
  if (process.env.BROWSER) return process.env.BROWSER;
  for (const candidate of ["google-chrome", "google-chrome-stable", "chromium", "chromium-browser"]) {
    try {
      const command = process.platform === "win32" ? "where.exe" : "which";
      return execFileSync(command, [candidate], { encoding: "utf8" }).trim().split(/\r?\n/)[0];
    } catch {
      // Try another installed browser.
    }
  }
  for (const path of [
    "C:/Program Files/Google/Chrome/Application/chrome.exe",
    "C:/Program Files (x86)/Microsoft/Edge/Application/msedge.exe",
    "/Applications/Google Chrome.app/Contents/MacOS/Google Chrome",
  ]) {
    if (existsSync(path)) return path;
  }
  throw new Error("Set BROWSER to the path of an installed Chrome/Chromium browser");
}

const page = `<!doctype html>
<html lang="en"><head><meta charset="utf-8"><title>Linear WASM tests</title></head>
<body><script src="/wasm_exec.js"></script><script>
const lines = [];
for (const name of ["log", "info", "warn", "error"]) {
  const original = console[name].bind(console);
  console[name] = (...args) => {
    lines.push(args.map(String).join(" "));
    original(...args);
  };
}
let finished = false;
async function report(code, error = "") {
  if (finished) return;
  finished = true;
  await fetch("/result", {
    method: "POST",
    headers: {"Content-Type": "application/json"},
    body: JSON.stringify({ code, error, lines }),
  });
}
addEventListener("error", e => report(1, e.error?.stack || e.message || "Browser script error"));
addEventListener("unhandledrejection", e => report(1, e.reason?.stack || String(e.reason)));
(async () => {
  const go = new Go();
  go.argv = ["linear.test", "-test.v", "-test.count=1", "-test.timeout=45s"];
  // Capture the actual exit status rather than treating WASM instantiation
  // or the presence of console output as a passing test.
  let code = 1;
  go.exit = status => { code = status; };
  const { instance } = await WebAssembly.instantiateStreaming(
    fetch("/linear.test.wasm"), go.importObject);
  await go.run(instance);
  await report(code);
})().catch(error => report(1, error.stack || String(error)));
</script></body></html>`;

const tempRoot = realpathSync(tmpdir());
const profile = mkdtempSync(join(tempRoot, "linear-browser-"));
let browser, server, watchdog;
let diagnostics = "";
let resolveResult, rejectResult;
const result = new Promise((resolve, reject) => {
  resolveResult = resolve;
  rejectResult = reject;
});

try {
  server = http.createServer(async (req, res) => {
    const path = new URL(req.url, "http://localhost").pathname;
    if (path.startsWith("/__fetch_test__/")) {
      try { await serveFetchFixture(req, res); }
      catch (error) { res.writeHead(500).end(String(error)); }
      return;
    }
    if (path === "/result" && req.method === "POST") {
      let body = "";
      req.setEncoding("utf8");
      req.on("data", chunk => { body += chunk; });
      req.on("end", () => {
        try {
          const data = JSON.parse(body);
          if (!Number.isInteger(data.code) || !Array.isArray(data.lines)) {
            throw new Error("Invalid browser test result");
          }
          res.end("ok");
          resolveResult(data);
        } catch (error) {
          res.writeHead(400).end();
          rejectResult(error);
        }
      });
      return;
    }
    if (path === "/favicon.ico") {
      res.writeHead(204).end();
      return;
    }
    let type, body;
    switch (path) {
      case "/":
        type = "text/html; charset=utf-8"; body = page; break;
      case "/wasm_exec.js":
        type = "text/javascript; charset=utf-8"; body = readFileSync(runtimePath); break;
      case "/linear.test.wasm":
        type = "application/wasm"; body = readFileSync(resolve(wasmPath)); break;
      default:
        res.writeHead(404).end("Unexpected test navigation: " + path);
        return;
    }
    res.writeHead(200, { "Content-Type": type, "Cache-Control": "no-store" });
    res.end(body);
  });
  await new Promise((resolve, reject) => {
    server.once("error", reject);
    server.listen(0, "127.0.0.1", resolve);
  });
  const address = `http://127.0.0.1:${server.address().port}/`;
  const args = [
    "--headless=new", "--disable-gpu", "--disable-dev-shm-usage",
    "--no-first-run", "--no-default-browser-check", "--disable-background-networking",
    `--user-data-dir=${profile}`, address,
  ];
  // GitHub-hosted Linux test jobs are isolated and can lack a usable Chrome
  // user-namespace sandbox. Only disable it on CI or when running as root.
  if (process.platform === "linux" && (process.env.CI === "true" || process.getuid?.() === 0)) {
    args.unshift("--no-sandbox");
  }
  browser = spawn(locateBrowser(), args, {
    stdio: ["ignore", "ignore", "pipe"], windowsHide: true,
  });
  browser.stderr.on("data", chunk => {
    diagnostics = (diagnostics + chunk.toString()).slice(-12000);
  });
  browser.once("error", rejectResult);
  browser.once("exit", (code, signal) =>
    rejectResult(new Error(`Browser exited before reporting tests (${code ?? signal})`)));
  watchdog = setTimeout(() =>
    rejectResult(new Error("Browser tests timed out after 90 seconds")), 90000);
  const { code, lines, error } = await result;
  console.log(lines.join("\n"));
  if (code !== 0 || error) throw new Error(error || `WASM test exit code: ${code}`);
  console.log("WASM browser tests passed");
} catch (error) {
  if (diagnostics) console.error(diagnostics);
  throw error;
} finally {
  clearTimeout(watchdog);
  if (browser && browser.exitCode === null && browser.signalCode === null) {
    browser.kill();
  }
  browser?.stderr?.destroy();
  browser?.unref();
  if (server) {
    server.closeAllConnections();
    server.close();
  }
  // Remove only this fresh, task-owned temporary browser profile.
  try {
    const target = realpathSync(profile);
    if (dirname(target) === tempRoot && basename(target).startsWith("linear-browser-")) {
      rmSync(target, { recursive: true, force: true, maxRetries: 3, retryDelay: 100 });
    }
  } catch (error) {
    console.warn("Unable to remove temporary browser profile:", error.message);
  }
}
