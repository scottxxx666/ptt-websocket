# CLAUDE.md

This file provides guidance to Claude Code (claude.ai/code) when working with code in this repository.

## Overview

A Go client that drives the PTT BBS terminal over its WebSocket gateway (`wss://ws.ptt.cc/bbs`). It logs in, navigates to a board and article, polls the push (推文) messages at the bottom of the article, and can post new pushes. There is no HTTP server or public API. It builds two ways from the same tree: a native CLI driver for local testing, and a `GOOS=js GOARCH=wasm` build that exposes the same flow to a browser page.

## Commands

```sh
go run .            # build and run the native driver
go build ./...      # compile check (native)
./build.sh          # GOOS=js GOARCH=wasm build -> ptt.wasm
go vet ./...        # static checks
gofmt -l .          # list unformatted files
```

New tests go in `*_test.go` in the same package; run a single one with `go test -run TestName ./...`.

Runtime config comes from a `.env` file loaded by `godotenv` in `init()`, and a missing file panics. Required keys: `account`, `password`, `board`, `article`. The file is gitignored and holds real credentials, so never print or commit its values.

## Architecture

Everything is `package main` in the repo root, layered as connection → client → driver.

**`pttConnection.go` — transport.** Holds the shared read/write path; `Connect` itself is platform-split (see below). `Read` loops on frames until one arrives shorter than 1024 bytes, treating that as the end of a terminal screen — except while inside a DEC 2026 synchronized-output block (`ESC[?2026h` ... `ESC[?2026l`, which PTT wraps in-progress redraws in); `inSyncOutput` keeps the loop reading past a short frame until the block closes, so a mid-redraw pause never gets parsed as a finished screen. Once complete, `cleanData` strips terminal control output and the result is decoded from Big5-UAO to UTF-8. `cleanData` is the fragile part: it drops escape bytes and SGR codes (this also consumes the 2026h/2026l markers themselves, via the generic CSI regex), turns certain cursor-position codes (`[n;2H`, `;3H`, `;4H`) into newlines, and removes backspace-space pairs. Screen parsing downstream depends on exactly these rules, so changing them changes what every parser sees.

**`uao.go` plus `b2u.go` / `u2b.go` — encoding.** PTT speaks Big5 with the UAO extension, not standard Big5 or UTF-8. `UaoDecoder` implements `transform.Transformer` for the inbound direction using the `B2U` table; `Utf8ToUaoBig5` handles outbound using `U2B`. The two table files are large generated maps — do not hand-edit or read them in full.

**`pttClient.go` — session state machine.** `PttClient` holds the last decoded screen in `Screen` and drives PTT by matching Chinese substrings against it. `Login` is a loop that reacts to whichever prompt is on screen (account, password, duplicate-login, unfinished article, full mailbox, overload) and exits on `主功能表`. Navigation sends the account, board name, and article id one byte at a time with a read after each byte, because PTT echoes and redraws per keystroke. `PullMessages` loops forever: enter board, enter article, jump to the last page, parse, sleep one second. `parsePageMessages` reads the screen bottom-up and stops at the article footer or at the previously seen last message, using `Message.Equal` plus a timestamp comparison to avoid re-emitting. Push message timestamps only carry `MM/DD HH:MM`, so an unparsable time inherits the following message's time. A `sync.Mutex` serializes screen access between pulling and pushing, since both mutate the same terminal.

**Platform split via Go build constraints.** Two things differ between a normal build and `GOOS=js GOARCH=wasm`, and each lives in a `_native.go`/`_js.go` file pair gated by a `//go:build` tag rather than in a separate branch: `connect_native.go` dials with the `Origin: https://term.ptt.cc` header PTT requires, while `connect_js.go` dials without it (a browser's WebSocket API forbids setting that header). Everything else — `pttClient.go`, `pttConnection.go`'s `Read`/`cleanData`, the encoding tables — is ordinary shared code with no build tag; bugfixes there apply to both targets automatically.

**`polling.go` — shared driver core.** `PollingMessages` opens a client, logs in, and streams push messages through an `onMessages func([]Message)` callback, reporting failures through `onError(string)` with the Chinese user-facing text (an optional `onConnect func(*PttClient)` hands back the connected client for callers that need it after login). It has no build tag; both entrypoints below call the same function.

**`main_native.go`** (`//go:build !js`) — the CLI driver. Loads `.env` via `godotenv` in `init()`, and `main` calls `PollingMessages` with callbacks that print to stdout. Also holds `PushMessage` and `TryPushAndPull`, alternate scenarios for manual testing; pick one by editing the call in `main`. Every scenario wraps the client in a one-minute `context.WithTimeout`, so long runs stop on their own.

**`main_js.go`** (`//go:build js`) — the wasm entrypoint. `main` registers `pollingMessages` and `pushMessage` on `js.Global()`; `pollingMessagesJs` calls the shared `PollingMessages`, JSON-marshals each message batch, and invokes the JS callback, while `pushMessageJs` reuses the package-level `ptt` client (set via `onConnect`) to post. `js.Value` only appears in this file — nothing else in the tree imports `syscall/js`.

## Working in this codebase

Error signalling uses sentinel errors declared at the top of `pttClient.go` (`AuthError`, `WrongArticleIdError`, `NotFinishArticleError`, `PttOverloadError`, `MsgEncodeError`), compared with `errors.Is` in `polling.go`/`main_native.go`/`main_js.go` and mapped there to Chinese user-facing text. Add new failure modes the same way rather than returning ad-hoc errors.

A platform-only difference (something that can't compile or behave the same under `GOOS=js`) belongs in a `_native.go`/`_js.go` pair, not a fork or a runtime `runtime.GOOS` check — `syscall/js` itself only compiles under `GOOS=js`, so anything referencing it needs a real build constraint anyway. Keep everything else, including new bugfixes, in the shared files so both targets get them for free.

Screen detection strings are Chinese literals copied from the live PTT UI. When PTT changes wording, these are what break. Set `PttClient.Debug = true` to print each decoded screen between markers, which is the fastest way to see what the client actually received.

Timeouts are per-client fields: `timeout` (2s) for ordinary reads, `loginTimeout` (30s) during login. Reads that time out return an error rather than an empty screen.
