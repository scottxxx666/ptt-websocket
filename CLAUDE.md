# CLAUDE.md

This file provides guidance to Claude Code (claude.ai/code) when working with code in this repository.

## Overview

A Go client that drives the PTT BBS terminal over its WebSocket gateway (`wss://ws.ptt.cc/bbs`). It logs in, navigates to a board and article, polls the push (推文) messages at the bottom of the article, and can post new pushes. There is no HTTP server or public API — `main.go` is a driver that runs one scenario.

## Commands

```sh
go run .            # build and run all package files (single main package)
go build ./...      # compile check
go vet ./...        # static checks
gofmt -l .          # list unformatted files
```

New tests go in `*_test.go` in the same package; run a single one with `go test -run TestName ./...`.

Runtime config comes from a `.env` file loaded by `godotenv` in `init()`, and a missing file panics. Required keys: `account`, `password`, `board`, `article`. The file is gitignored and holds real credentials, so never print or commit its values.

## Architecture

Everything is `package main` in the repo root, layered as connection → client → driver.

**`pttConnection.go` — transport.** Dials the WebSocket with the `Origin: https://term.ptt.cc` header PTT requires. `Read` loops on frames until one arrives shorter than 1024 bytes, treating that as the end of a terminal screen — except while inside a DEC 2026 synchronized-output block (`ESC[?2026h` ... `ESC[?2026l`, which PTT wraps in-progress redraws in); `inSyncOutput` keeps the loop reading past a short frame until the block closes, so a mid-redraw pause never gets parsed as a finished screen. Once complete, `cleanData` strips terminal control output and the result is decoded from Big5-UAO to UTF-8. `cleanData` is the fragile part: it drops escape bytes and SGR codes (this also consumes the 2026h/2026l markers themselves, via the generic CSI regex), turns certain cursor-position codes (`[n;2H`, `;3H`, `;4H`) into newlines, and removes backspace-space pairs. Screen parsing downstream depends on exactly these rules, so changing them changes what every parser sees.

**`uao.go` plus `b2u.go` / `u2b.go` — encoding.** PTT speaks Big5 with the UAO extension, not standard Big5 or UTF-8. `UaoDecoder` implements `transform.Transformer` for the inbound direction using the `B2U` table; `Utf8ToUaoBig5` handles outbound using `U2B`. The two table files are large generated maps — do not hand-edit or read them in full.

**`pttClient.go` — session state machine.** `PttClient` holds the last decoded screen in `Screen` and drives PTT by matching Chinese substrings against it. `Login` is a loop that reacts to whichever prompt is on screen (account, password, duplicate-login, unfinished article, full mailbox, overload) and exits on `主功能表`. Navigation sends the account, board name, and article id one byte at a time with a read after each byte, because PTT echoes and redraws per keystroke. `PullMessages` loops forever: enter board, enter article, jump to the last page, parse, sleep one second. `parsePageMessages` reads the screen bottom-up and stops at the article footer or at the previously seen last message, using `Message.Equal` plus a timestamp comparison to avoid re-emitting. Push message timestamps only carry `MM/DD HH:MM`, so an unparsable time inherits the following message's time. A `sync.Mutex` serializes screen access between pulling and pushing, since both mutate the same terminal.

**`main.go` — scenarios.** `PollingMessages`, `PushMessage`, and `TryPushAndPull` each open a client, log in, and run one flow. Pick one by editing the call in `main`. Note every scenario wraps the client in a one-minute `context.WithTimeout`, so long runs stop on their own.

## Working in this codebase

Error signalling uses sentinel errors declared at the top of `pttClient.go` (`AuthError`, `WrongArticleIdError`, `NotFinishArticleError`, `PttOverloadError`, `MsgEncodeError`), compared with `errors.Is` in `main.go` and mapped there to Chinese user-facing text. Add new failure modes the same way rather than returning ad-hoc errors.

Screen detection strings are Chinese literals copied from the live PTT UI. When PTT changes wording, these are what break. Set `PttClient.Debug = true` to print each decoded screen between markers, which is the fastest way to see what the client actually received.

Timeouts are per-client fields: `timeout` (2s) for ordinary reads, `loginTimeout` (30s) during login. Reads that time out return an error rather than an empty screen.
