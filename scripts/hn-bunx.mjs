#!/usr/bin/env bun

import { spawnSync } from "node:child_process";
import { createHash } from "node:crypto";
import { existsSync, mkdirSync, readdirSync, statSync } from "node:fs";
import { homedir } from "node:os";
import path from "node:path";
import { fileURLToPath } from "node:url";

const scriptPath = fileURLToPath(import.meta.url);
const packageRoot = path.resolve(path.dirname(scriptPath), "..");
const binaryName = process.platform === "win32" ? "hn.exe" : "hn";
const cacheKey = createHash("sha256").update(packageRoot).digest("hex").slice(0, 16);
const binaryPath = path.join(cacheRoot(), cacheKey, binaryName);

try {
  if (process.env.HN_BUNX_REBUILD === "1" || !binaryIsFresh(binaryPath, packageRoot)) {
    build(binaryPath, packageRoot);
  }
  run(binaryPath, process.argv.slice(2));
} catch (error) {
  console.error(`hn: ${error.message}`);
  process.exit(1);
}

function cacheRoot() {
  if (process.env.HN_BUNX_CACHE) {
    return process.env.HN_BUNX_CACHE;
  }
  if (process.env.XDG_CACHE_HOME) {
    return path.join(process.env.XDG_CACHE_HOME, "hn-bunx");
  }
  if (process.platform === "darwin") {
    return path.join(homedir(), "Library", "Caches", "hn-bunx");
  }
  if (process.platform === "win32") {
    return path.join(process.env.LOCALAPPDATA ?? path.join(homedir(), "AppData", "Local"), "hn-bunx");
  }
  return path.join(homedir(), ".cache", "hn-bunx");
}

function binaryIsFresh(binPath, root) {
  if (!existsSync(binPath)) {
    return false;
  }
  return statSync(binPath).mtimeMs >= newestSourceMtime(root);
}

function newestSourceMtime(root) {
  let newest = 0;
  for (const relativePath of ["cmd", "internal", "go.mod", "go.sum"]) {
    newest = Math.max(newest, newestMtime(path.join(root, relativePath)));
  }
  return newest;
}

function newestMtime(targetPath) {
  const target = statSync(targetPath);
  if (!target.isDirectory()) {
    return target.mtimeMs;
  }

  let newest = target.mtimeMs;
  for (const entry of readdirSync(targetPath, { withFileTypes: true })) {
    if (entry.name === "node_modules" || entry.name === ".git") {
      continue;
    }
    const entryPath = path.join(targetPath, entry.name);
    newest = Math.max(newest, newestMtime(entryPath));
  }
  return newest;
}

function build(binPath, root) {
  mkdirSync(path.dirname(binPath), { recursive: true });
  console.error("hn: building Go binary for bunx...");

  const result = spawnSync(process.env.GO ?? "go", ["build", "-o", binPath, "./cmd/hn"], {
    cwd: root,
    env: process.env,
    stdio: "inherit",
  });

  if (result.error) {
    if (result.error.code === "ENOENT") {
      throw new Error("Go is required to run this package through bunx; install Go 1.22+ and retry");
    }
    throw result.error;
  }
  if (result.status !== 0) {
    process.exit(result.status ?? 1);
  }
}

function run(binPath, args) {
  const result = spawnSync(binPath, args, {
    cwd: process.cwd(),
    env: process.env,
    stdio: "inherit",
  });

  if (result.error) {
    throw result.error;
  }
  if (result.signal) {
    process.kill(process.pid, result.signal);
  }
  process.exit(result.status ?? 1);
}
