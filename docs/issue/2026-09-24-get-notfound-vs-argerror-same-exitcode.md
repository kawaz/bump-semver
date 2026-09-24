---
title: bump-semver get が「ファイル無し」と「引数エラー」を同じ exit code 2 で返す
status: open
category: request
created: 2026-09-24T14:25:57+09:00
last_read:
open_entered: 2026-09-24T14:25:57+09:00
wip_entered:
blocked_entered:
pending_entered:
discarded_entered:
resolved_entered:
discard_reason:
pending_reason:
close_reason:
blocked_by:
origin: kawaz/passkey (利用側プロジェクト)
---

# bump-semver get が「ファイル無し」と「引数エラー」を同じ exit code 2 で返す

## 概要

`bump-semver get` は「対象が file でも valid version でもない (= ファイル未検出/vcs: 解決失敗)」と「引数の誤り (入力なし)」を同じ exit code 2 で返すため、呼び出し側がこの 2 状況を区別できない。

## 実機確認 (2026-09-24、bump-semver v0.?? 手元バイナリで確認)

```
$ bump-semver get /nonexistent.json --no-hint
bump-semver: "/nonexistent.json" is neither a file nor a valid version
exit=2
$ bump-semver get
bump-semver: at least one input (FILE | VER | -) is required
exit=2
```

## 該当コード (裏取り済み)

- `src/resolve.go:156` — `resolvedInput{}, fmt.Errorf("%q is neither a file nor a valid version", arg)` (ファイル未検出/解決失敗)
- `src/cobra_bump.go:126` — `fmt.Errorf("at least one input (FILE | VER | -) is required")` (引数なしの usage error)
- どちらも最終的に `src/cli_dispatch.go:34-42` の `emitErr()` に合流し、`return &exitErr{code: 2, msg: err.Error()}` で無条件に exit code 2 に丸められる (`cli_dispatch.go:42`)。usage error 経路と実行時解決失敗経路が同じ関数で同じコードに収束している。

## 利用側の困りごと

kawaz/passkey の `justfile` (`~/.local/share/repos/github.com/kawaz/passkey/main/justfile:117-129` の `check-version-bumped` recipe) は、L128 `bump-semver get "vcs:main@origin:$dir/package.json" --no-hint` の失敗を「main@origin にまだ無い初版パッケージ」と解釈して `continue` している。しかしこの判定は exit code のみを見ているため、引数の誤りや `vcs:` 形式の解釈失敗も「初版」として通してしまう (= gate の誤通過)。現状のワークアラウンドは「失敗を全部初版扱いにする」という粗い扱いになっている。

## 関連 issue (同じテーマ、別コマンド)

- [[2026-07-15-vcs-latest-noresult-vs-error-exitcode]] — `vcs get latest-release` / `latest-tag` 側で「該当なしと subprocess エラーが exit code 3 で区別できない」という同種の issue が既に起票済み。今回のものは `get` (FILE/VER 解決) 側の別コマンドパスで、根本の関数 (`emitErr`) も別。重複ではないが同じ「exit code 区別」テーマとして関連
- [[2026-09-10-check-version-bumped-fails-when-origin-lacks-version-file]] — 同じ `check-version-bumped` recipe の別問題 (`jj file show` の No such path 扱い)。本 issue とは異なる箇所 (`vcs diff` 側 vs `get` 側) の話だが同じ recipe に起因するので関連として記録

## 注記

- 本 issue は kawaz/passkey での利用時に気づいた点の上流還元 ([[dogfooding-feedback-upstream]] 運用)。部外者からの起票のため、具体的な実装方針 (exit code 番号の割当・後方互換の扱い等) はここでは決めない。裏取りしてから採否を決めてほしい

## 受け入れ条件

- [ ] 上記の裏取り結果を踏まえ、exit code の区別可否を採否決定

## TODO
