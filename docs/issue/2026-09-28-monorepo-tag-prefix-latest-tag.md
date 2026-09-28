---
title: monorepo の prefix 付き tag 経由で vcs get latest-tag / latest-release が絞り込めない
status: open
category: bug
created: 2026-09-28T15:30:33+09:00
last_read:
open_entered: 2026-09-28T15:30:33+09:00
wip_entered:
blocked_entered:
pending_entered:
discarded_entered:
resolved_entered:
discard_reason:
pending_reason:
close_reason:
blocked_by:
origin: kawaz/passkey
---

# monorepo の prefix 付き tag 経由で vcs get latest-tag / latest-release が絞り込めない

## 概要

monorepo (kawaz/passkey、`packages/client` と `packages/server` が独立 version) で、tag をパッケージ prefix 付き (`client-v0.1.0` / `server-v0.1.0`) にしたところ、`bump-semver vcs get latest-tag` / `latest-release` が tag 全体を SemVer として読めるものしか扱えず、prefix で絞る option も `--help` に見当たらないため使えなかった。

## 背景

- 確認した一次資料:
  - `--help` 実出力 (`go run ./src vcs get latest-tag --help`) に repo 外部指定用の `--repository REPO` はあるが、prefix フィルタ用のオプションは無い。
  - 該当コード: `src/vcs.go:478-512` (`pickLatestSemverTag`)。`ParseVersion(t)` が失敗した tag について `src/vcs.go:486-497` の fallback が `<name>@<version>` 形式 (`pkf-tasks@0.0.11` のような `@` 区切り monorepo tag) だけを想定して最後の `@` 以降を再パースしている。`client-v0.1.0` / `server-v0.1.0` のようなハイフン prefix 形式はこの fallback にヒットせず、単に無視される (= 候補から除外される)。
  - 該当コード: `src/cmd_vcs_get_latest_tag.go` / `src/cmd_vcs_get_latest_release.go` を通しても prefix 指定オプションは実装されていない。
- 利用側のワークアラウンド: kawaz/passkey の `.github/scripts/check-version.sh` で、`git tag -l` と `gh release list` から prefix を自前で剥がし、`bump-semver compare` で最大 version を求める形に回避済み。
- 相互参照: kawaz/passkey の `.github/scripts/check-version.sh`、kawaz/passkey の `docs/runbooks/release.md`
- 重複確認: `docs/issue/` および `docs/issue/archive/` を grep 済み、monorepo / tag prefix に関する既存 issue は見つからなかった (直近の `2026-09-10-ecosystem-review-2026-09.md` にも記載なし)。

裏取りしてから採否を決めてください。上記は現象の報告とコード上の根拠提示に留めており、実装方針は決めていません。

## 受け入れ条件

- [ ] `client-v0.1.0` / `server-v0.1.0` のようなハイフン prefix 形式の monorepo tag を `vcs get latest-tag` / `latest-release` が扱えるか (or 扱わない設計が妥当か) を裏取りの上で判断する
