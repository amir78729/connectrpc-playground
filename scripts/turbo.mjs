#!/usr/bin/env node

// Turbo shells out to the repository's package manager. Some version managers
// put a stale pnpm ahead of the one that launched this script, so make the
// active pnpm win before handing over to Turbo.
import { spawn } from "node:child_process";
import { delimiter, dirname, join } from "node:path";
import { fileURLToPath } from "node:url";

const root = join(dirname(fileURLToPath(import.meta.url)), "..");
const pnpmHome = process.env.PNPM_HOME;
const pathParts = [
  join(root, "node_modules", ".bin"),
  pnpmHome,
  ...(process.env.PATH ?? "").split(delimiter),
].filter((part) => Boolean(part));

const child = spawn("turbo", process.argv.slice(2), {
  stdio: "inherit",
  env: { ...process.env, PATH: [...new Set(pathParts)].join(delimiter) },
  shell: process.platform === "win32",
});

child.on("error", (error) => {
  console.error(error);
  process.exit(1);
});

child.on("exit", (code, signal) => {
  if (signal) {
    process.kill(process.pid, signal);
    return;
  }
  process.exit(code ?? 1);
});
