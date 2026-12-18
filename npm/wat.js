#!/usr/bin/env node
// Runs the wat binary of the release whose version package.json names. The
// first run for a version downloads the release archive for this platform from
// GitHub, checks it against the release's sha256sums.txt and caches the binary
// per user; later runs start it from the cache. The archive names and the
// sha256sums.txt format are the ones the release workflow publishes.
"use strict";

const crypto = require("node:crypto");
const fs = require("node:fs");
const os = require("node:os");
const path = require("node:path");
const { spawnSync } = require("node:child_process");

const repo = "sviatsviatsviat/wat";
const platforms = { linux: "linux", darwin: "darwin", win32: "windows" };
const arches = { x64: "amd64", arm64: "arm64" };
const builds = new Set(["linux/amd64", "linux/arm64", "darwin/amd64", "darwin/arm64", "windows/amd64"]);

function fail(message) {
  process.stderr.write(`wat (npm): ${message}\n`);
  process.exit(1);
}

function cacheRoot() {
  if (process.env.XDG_CACHE_HOME) return process.env.XDG_CACHE_HOME;
  if (process.platform === "win32") return process.env.LOCALAPPDATA || path.join(os.homedir(), "AppData", "Local");
  if (process.platform === "darwin") return path.join(os.homedir(), "Library", "Caches");
  return path.join(os.homedir(), ".cache");
}

async function download(url) {
  const response = await fetch(url);
  if (!response.ok) throw new Error(`GET ${url}: HTTP ${response.status}`);
  return Buffer.from(await response.arrayBuffer());
}

function expectedSum(sums, archive) {
  for (const line of sums.split("\n")) {
    const [sum, name] = line.trim().split(/\s+/);
    if (name === `./${archive}` || name === `*./${archive}` || name === archive) return sum;
  }
  throw new Error(`sha256sums.txt has no entry for ${archive}`);
}

// The Windows tar, unlike the GNU tar that Git for Windows puts on PATH,
// extracts .zip archives.
function tarCommand() {
  if (process.platform !== "win32") return "tar";
  return path.join(process.env.SystemRoot || "C:\\Windows", "System32", "tar.exe");
}

async function fetchBinary(tag, target, binary) {
  const [goos, goarch] = target.split("/");
  const archive = `wat_${tag}_${goos}_${goarch}${goos === "windows" ? ".zip" : ".tar.gz"}`;
  const base = `https://github.com/${repo}/releases/download/${tag}`;
  process.stderr.write(`wat (npm): downloading ${archive}\n`);
  const [data, sums] = await Promise.all([download(`${base}/${archive}`), download(`${base}/sha256sums.txt`)]);
  const want = expectedSum(sums.toString("utf8"), archive);
  const got = crypto.createHash("sha256").update(data).digest("hex");
  if (got !== want) throw new Error(`checksum mismatch for ${archive}: want ${want}, got ${got}`);

  const dir = path.dirname(binary);
  fs.mkdirSync(dir, { recursive: true });
  // Concurrent first runs each extract into a directory of their own and
  // rename the binary into place, so none runs a half-written file.
  const stage = fs.mkdtempSync(path.join(dir, ".stage-"));
  try {
    fs.writeFileSync(path.join(stage, archive), data);
    const name = path.basename(binary);
    const tar = spawnSync(tarCommand(), ["-xf", archive, name], { cwd: stage, stdio: ["ignore", "ignore", "pipe"] });
    if (tar.error) throw tar.error;
    if (tar.status !== 0) throw new Error(`extract ${archive}: ${tar.stderr.toString().trim()}`);
    try {
      fs.renameSync(path.join(stage, name), binary);
    } catch (err) {
      if (!fs.existsSync(binary)) throw err;
    }
  } finally {
    fs.rmSync(stage, { recursive: true, force: true });
  }
}

async function main() {
  const { version } = require("../package.json");
  const target = `${platforms[process.platform]}/${arches[process.arch]}`;
  if (!builds.has(target)) fail(`no release binary for ${process.platform}/${process.arch}`);
  const tag = `v${version}`;
  const binary = path.join(cacheRoot(), "wat", tag, process.platform === "win32" ? "wat.exe" : "wat");
  if (!fs.existsSync(binary)) {
    try {
      await fetchBinary(tag, target, binary);
    } catch (err) {
      fail(`cannot install wat ${tag}: ${err.message}`);
    }
  }

  const run = spawnSync(binary, process.argv.slice(2), { stdio: "inherit" });
  if (run.error) fail(`cannot run ${binary}: ${run.error.message}`);
  if (run.signal) process.kill(process.pid, run.signal);
  process.exit(run.status ?? 1);
}

main();
