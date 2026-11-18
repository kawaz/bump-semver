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

- `on: workflow_run: { workflows: [CI], types: [completed], branches: [main] }` で CI の完了を待ち、最初の job に `if: github.event.workflow_run.conclusion == 'success' && github.event.workflow_run.event == 'push'` を付ける
- checkout は `ref: ${{ github.event.workflow_run.head_sha }}` (CI が試した commit)。`gh release create --target` も同じ sha
- `paths` の絞り込みは workflow_run に無いので、毎回の CI 成功で起動し、既存の check-version (最新 tag より新しいか) が何もしないで終わる
- 手で起動する口 (`workflow_dispatch`) も残した
- 実物: https://github.com/kawaz/sockat/blob/main/.github/workflows/release.yml

検討してほしい点:
- workflow_run は default branch にある release.yml が使われる。trusted publishing (crates.io) の OIDC はこの形でも通るか (sockat では次の release で確かめる)
- 別案: ci.yml を `workflow_call` で release.yml から呼び、`needs:` でつなぐ (CI が 2 回走る代わりに 1 つの run で完結する)

## 同じ形の release.yml を持つリポ (2026-11-18 時点、手元の clone で確認)

authsock-warden、cache-warden、hyoui、claude-gh-monitor、claude-pr-monitor、die、jj-worktree、kuu、kuu.mbt、port-peeker、stable-which、llm-gateway、timespec.mbt

canonical を直した後、各リポを追従させる。
