"use strict";
// A refresh must not disturb what the reader is doing (spec 033-desktop-steady-refresh):
// selected text stays selected, and only what changed is repainted.
const { test, before, after } = require("node:test");
const assert = require("node:assert/strict");
const fs = require("node:fs");
const path = require("node:path");
const { startDaemon, openBrowser, poll } = require("./support");

let d, b;
before(async () => { d = await startDaemon(); b = await openBrowser(); await d.register("ok.yaml"); await d.register("slow.yaml"); });
after(async () => { await b?.close(); await d?.stop(); });

// A page that refreshes every second, so "two ticks" is two and a half seconds.
async function openFast(hash = "#/") {
  const page = await b.newPage();
  await page.addInitScript(() => { try { localStorage.setItem("truss-settings", JSON.stringify({ refresh: 1000 })); } catch { /* none */ } });
  await page.goto(d.authedUrl());
  await page.evaluate((h) => { location.hash = h; }, hash);
  return page;
}
const twoTicks = (page) => page.waitForTimeout(2500);

// select selects all the text of the element and gives it a marker only that element has.
const select = (page, selector) => page.evaluate((sel) => {
  const el = document.querySelector(sel);
  el.__mark = "mine";
  const range = document.createRange();
  range.selectNodeContents(el);
  const s = getSelection();
  s.removeAllRanges();
  s.addRange(range);
  return s.toString();
}, selector);
const selected = (page) => page.evaluate(() => getSelection().toString());
const kept = (page, selector) => page.evaluate((sel) => document.querySelector(sel)?.__mark ?? null, selector);

test("selected text in a page stays selected across refreshes", async () => {
  const page = await openFast("#/");
  await page.locator(".tile .label", { hasText: "Flows registered" }).waitFor();
  const text = await select(page, ".tile .label");
  assert.match(text, /Flows registered/);
  await twoTicks(page);
  assert.equal(await selected(page), text);
  assert.equal(await kept(page, ".tile .label"), "mine", "the selected element was rebuilt");
  await page.context().close();
});

test("selected text in the sidebar stays selected across refreshes", async () => {
  const page = await openFast("#/");
  await page.locator("#daemon", { hasText: "Daemon running" }).waitFor();
  const text = await select(page, "#daemon strong");
  await twoTicks(page);
  assert.equal(await selected(page), text);
  assert.equal(await kept(page, "#daemon strong"), "mine", "the sidebar box was rebuilt");
  await page.context().close();
});

test("a refresh repaints what changed and leaves the rest standing", async () => {
  const page = await openFast("#/");
  const running = page.locator(".tile.run .num");
  await running.waitFor();
  await page.locator(".tile .label", { hasText: "Flows registered" }).waitFor();
  // Marked, not selected: nothing here may be rebuilt while the page shows the same thing.
  await page.evaluate(() => { document.querySelector(".tile .label").__mark = "stays"; });
  const run = await d.call("POST", "/pipelines/slow/runs");
  try {
    await poll(async () => (await d.call("GET", "/runs/" + run.id)).status === "running", "the run to start");
    await page.waitForFunction(() => document.querySelector(".tile.run .num")?.textContent === "1");
    await twoTicks(page);
    assert.equal(await kept(page, ".tile .label"), "stays", "an unchanged tile was rebuilt when a run started");
  } finally {
    await d.call("POST", `/runs/${run.id}/cancel`).catch(() => {});
    await d.waitRun(run.id).catch(() => {});
  }
  await page.context().close();
});

test("text selected while a run is live stays selected", async () => {
  const run = await d.call("POST", "/pipelines/slow/runs");
  const page = await openFast("#/runs/" + run.id);
  try {
    await page.locator("h1", { hasText: run.id }).waitFor();
    const text = await select(page, "h1");
    await twoTicks(page);
    assert.equal(await selected(page), text);
    assert.equal(await kept(page, "h1"), "mine", "the run page was rebuilt under a selection");
  } finally {
    await d.call("POST", `/runs/${run.id}/cancel`).catch(() => {});
    await d.waitRun(run.id).catch(() => {});
  }
  await page.context().close();
});

test("a page held by a selection catches up when the selection is gone", async () => {
  const page = await openFast("#/");
  await page.locator(".tile .label", { hasText: "Flows registered" }).waitFor();
  await select(page, ".tile .label");
  const run = await d.call("POST", "/pipelines/slow/runs");
  try {
    await poll(async () => (await d.call("GET", "/runs/" + run.id)).status === "running", "the run to start");
    await twoTicks(page);
    assert.equal(await page.locator(".tile.run .num").textContent(), "0", "the page changed under a selection");
    await page.evaluate(() => getSelection().removeAllRanges());
    await page.waitForFunction(() => document.querySelector(".tile.run .num")?.textContent === "1");
  } finally {
    await d.call("POST", `/runs/${run.id}/cancel`).catch(() => {});
    await d.waitRun(run.id).catch(() => {});
  }
  await page.context().close();
});

test("a finished run's log keeps its line count across refreshes", async () => {
  const run = await d.call("POST", "/pipelines/ok/runs");
  await d.waitRun(run.id);
  const page = await openFast("#/runs/" + run.id);
  await page.locator("#log details.sec").first().waitFor();
  await poll(async () => /\d+ lines?/.test(await page.locator("#log-count").textContent()), "the line count");
  await twoTicks(page);
  assert.match(await page.locator("#log-count").textContent(), /\d+ lines?/, "a refresh wiped the line count");
  await page.context().close();
});

test("Follow takes a finished run's long log to its end", async () => {
  fs.writeFileSync(path.join(d.pipelines, "many.yaml"), `version: "1"
pipeline:
  name: many
steps:
  - id: s
    run: node -e "for (let i = 1; i <= 300; i++) console.log('line ' + i)"
`);
  await d.register("many.yaml");
  const run = await d.call("POST", "/pipelines/many/runs");
  await d.waitRun(run.id);
  const page = await openFast("#/runs/" + run.id);
  await page.locator("#log details.sec").first().waitFor();
  await page.locator("#log-expand").click();
  const gap = () => page.evaluate(() => { const l = document.getElementById("log"); return l.scrollHeight - l.clientHeight - l.scrollTop; });
  await poll(async () => (await page.evaluate(() => { const l = document.getElementById("log"); return l.scrollHeight > l.clientHeight + 200; })), "a log taller than its panel");
  await page.evaluate(() => { const l = document.getElementById("log"); l.scrollTop = 0; });
  await poll(async () => (await page.locator("#follow").getAttribute("aria-pressed")) === "false", "follow to switch off");
  await page.locator("#follow").click();
  await poll(async () => (await gap()) < 40, "the log to scroll to its end");
  await page.context().close();
});

test("focus stays on a control that a refresh keeps, even when controls appear above it", async () => {
  const page = await openFast("#/");
  const all = page.getByRole("link", { name: "All runs" });
  await all.waitFor();
  await all.focus();
  await all.evaluate((el) => { el.__mark = "focused"; });
  const run = await d.call("POST", "/pipelines/slow/runs");
  try {
    await poll(async () => (await d.call("GET", "/runs/" + run.id)).status === "running", "the run to start");
    // The run's row, with its own links, now sits above the focused control.
    await page.waitForFunction(() => document.querySelector(".tile.run .num")?.textContent === "1");
    await twoTicks(page);
    assert.equal(await page.evaluate(() => document.activeElement?.__mark ?? null), "focused", "focus moved to another control");
  } finally {
    await d.call("POST", `/runs/${run.id}/cancel`).catch(() => {});
    await d.waitRun(run.id).catch(() => {});
  }
  await page.context().close();
});
