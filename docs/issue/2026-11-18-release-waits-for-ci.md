---
title: release.yml が CI の結果を待たずに release / publish する
status: open
category: bug
created: 2026-11-18T10:30:00+09:00
origin: kawaz/sockat のセッションから (kawaz 指示 2026-11-18)
---

# release.yml が CI の結果を待たずに release / publish する

## 現象

bump-semver の `.github/workflows/release.yml` (justfile の canonical に揃えた他リポも同じ形) は `on: push: branches: [main], paths: [VERSION]` (Rust のリポは `Cargo.toml`) で起動する。CI (ci.yml) と同じ push で並行に走り、CI の結果を見ない。そのため CI が落ちる commit でも tag・GitHub release・パッケージの publish まで進む。

kawaz/sockat で観測した: 0.2.2 の push で Release (run 44211177889) が CI (run 44211177892) より先に終わり、FreeBSD / NetBSD の VM の試験が終わる前に crates.io へ publish された (今回は CI も通ったので実害なし)。

kawaz の判断 (2026-11-18): CI が通った commit だけを release するのが正しい。並行で走る今の形を直すべき。

## sockat で取った形 (参考。採否と実装は当事者で裏取りしてから決めてほしい)

- **`workflow_run` (CI の完了を待つ) は使えない**: crates.io の trusted publishing が `Trusted Publishing does not support the workflow_run event trigger due to security concerns` で断る (sockat の 0.2.3 で観測、run 44213441446)。crates.io に publish するリポではこの手は取れない
- 取った形: release.yml は今と同じく push (`paths: Cargo.toml`) と `workflow_dispatch` で起動し、最初の job で `uses: ./.github/workflows/ci.yml` (ci.yml に `on: workflow_call` を足す) を呼ぶ。check-version 以降は `needs: ci`。version を上げた push では CI が 2 回走る
- あわせて、tag と GitHub release の job を publish の job の後 (`needs: [check-version, publish-crate]`) にした。publish が失敗した時に tag だけ残ると、check-version が「tag 済み」で再実行を断るため (sockat の 0.2.3 で踏んだ)
- 実物: https://github.com/kawaz/sockat/blob/main/.github/workflows/release.yml

## 同じ形の release.yml を持つリポ (2026-11-18 時点、手元の clone で確認)

authsock-warden、cache-warden、hyoui、claude-gh-monitor、claude-pr-monitor、die、jj-worktree、kuu、kuu.mbt、port-peeker、stable-which、llm-gateway、timespec.mbt

canonical を直した後、各リポを追従させる。
