---
id: MEM-0018
type: procedural
title: Testing the daemon API: refuse redirects, keep the raw ResponseWriter for MaxBytesReader
summary: Use a no-redirect client in API tests; never wrap the ResponseWriter that http.MaxBytesReader sees; mutation-check every guard
topics: [daemon, testing, api]
created: 2026-12-08T23:43:25Z
updated: 2026-12-08T23:43:25Z
author: orchestrator
source: PR 44 (feature/035-daemon-api-v1)
status: active
confidence: high
related: [specs/035-daemon-api-v1, ADR-0030, MEM-0016]
---

## What

Traps met building the daemon API v1 (spec 035).

- A test client that follows redirects hides a redirect-before-token bug: the redirect lands on a 401. Use a client whose CheckRedirect returns http.ErrUseLastResponse (noRedirects in internal/daemon/api_v1_test.go).
- Wrapping the http.ResponseWriter (trackWriter) hides the unexported requestTooLarge signal, so an oversized body no longer closes the connection while a 413 test still passes. Hand http.MaxBytesReader the unwrapped writer (base(w)) and test resp.Close.
- Encode JSON before WriteHeader (writeJSON), or an encode failure is an empty 200.
- A 1 MiB body over a real connection can be reset on Windows and macOS before the 413 is read: test the 413 through handler().ServeHTTP with httptest, and keep one wire test that skips off Linux.

## Why it matters

Three regression tests of this PR passed without their fix until each fix was removed in a scratch copy.

## How to apply

Remove each fix in a scratch copy and watch its test fail (MEM-0017).
