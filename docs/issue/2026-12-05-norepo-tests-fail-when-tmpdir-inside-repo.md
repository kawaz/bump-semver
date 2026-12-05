---
title: TMPDIR がリポの中を向いていると「リポの外」を前提にしたテスト 5 件が落ちる
status: resolved
close_reason: implemented
category: bug
created: 2026-12-05T22:30:00+09:00
origin: 自リポ TODO
---

# TMPDIR がリポの中を向いていると「リポの外」を前提にしたテスト 5 件が落ちる

## 現象

Claude Code のセッションでは `TMPDIR` が `<リポ>/tmp.local/<セッション id>/` を向く。この状態で `go test ./src/...` を走らせると、`t.TempDir()` が bump-semver リポの中にできるので、「VCS の外」を作るつもりのテストが bump-semver 自身のリポを見つけて落ちる。`just ci` / `just push` もこのセッションからは通らない。

落ちるテスト (2026-12-05 実測、`go test ./src -run 'NoRepo|NotARepo'`):

- TestDetectVcs_NoRepo
- TestRun_VcsIs_NoRepo_Git
- TestNewVcsBackend_NoRepo
- TestRun_VcsGet_NoRepo
- TestRun_VcsCommit_NotARepo

`TMPDIR` をリポの外 (`/private/tmp/...`) にすると全件 ok。

## 直し方の方向

テストが「リポの外」を自分で保証する。例: git は `GIT_CEILING_DIRECTORIES` で上の探索を止められる。jj にも同じ止め方があるかを確かめ、無ければ「リポの外」と確かめられる場所を選ぶ helper を作る。テストを skip して通す形にはしない。

## 受け入れ条件

- [x] `TMPDIR` がリポの中を向いたまま `go test ./src/...` が通る

## 対応 (2026-12-05)

bump-semver は git / jj のコマンドに聞かず、`detectVcs` が cwd から親へ `.jj` / `.git` を探すので、`GIT_CEILING_DIRECTORIES` では止まらない。テスト側に `nonVcsTempDir(t)` (src/testhelper_test.go) を足し、`os.TempDir()`、次に `/tmp` の順に、親に `.jj` / `.git` が無いと確かめた場所に一時ディレクトリを作る。どこも条件を満たさなければ理由を付けて t.Fatal する。5 件の `t.TempDir()` をこれに置き換えた。TMPDIR がリポの中のまま `go test ./src/...` が全件通る。

