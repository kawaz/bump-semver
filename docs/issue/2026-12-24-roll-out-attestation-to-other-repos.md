---
title: 成果物の attestation と build.yml の構成を他のリポへ広げる
status: open
category: task
created: 2026-12-24
origin: 自リポ TODO (kawaz 2026-12-24 「ここでうまく行くようなら reference を更新して、他でも順次適用を広げる」)
---

# 成果物の attestation と build.yml の構成を他のリポへ広げる

bump-semver では v0.49.1 で `build.yml` の構成が動き、成果物 12 個と Homebrew で入れたバイナリの検証が通った。決まりと手順は claude-rules-personal の reference `justfile/release-pipeline` の「成果物の attestation」にある。

リリースの予定を待たずに入れ、動作は各リポの次のリリースで確かめる。検証が通ったら表の「未」を「済」にする。`build.yml` は version を上げた push でしか動かないので、入れた時点では actionlint を通しただけになる。壊れていても tag を作る前に止まる (LaserGuide だけは tag を先に push するが、`build.yml` はその前に走る)。

## 対象 (最新の GitHub Release に成果物があるリポ、2026-12-24 に確認)

署名と notarize をしているリポも、どれも Actions の上で行っている。attestation は、署名と notarize と圧縮が終わった後のファイルに付ける。

| リポ | 状態 (2026-12-24) | 次のリリースで検証 |
|---|---|---|
| port-peeker | 入れた | 未 |
| stable-which | 入れた | 未 |
| die | 入れた | 未 |
| sockat-rs | 入れた (`attest-build-provenance@v2` から置き換え)。検証待ちの issue は置いていない (`docs/issue/` が無いリポ) | 未 |
| llm-gateway | 担当セッションが入れた (`attest-build-provenance@v2` から置き換え) | 未 |
| authsock-warden | 入れた | 未 |
| LaserGuide | 入れた。release が CI を待つ形は、CI の構成が違うので入れていない | 未 |
| jj-worktree | commit だけして push していない。今の jj でテストが無限に再帰し、`just push` を走らせられない (jj-worktree の `docs/issue/2026-12-24-ci-fails-with-current-jj-blocks-release.md`) | 未 |
| ccmsg | 担当セッションが入れた。`build.yml` には分けず、publish.yml の publish の前に `actions/attest` を足した形 | 済 (v1.9.5) |
| ccmsg-protocol | 担当セッションが入れた。ccmsg と同じ形 | 未 |

port-peeker、stable-which、die、authsock-warden、jj-worktree には、release が ci.yml を待つ形 ([release-waits-for-ci](./2026-11-18-release-waits-for-ci.md)) も一緒に入れた。

成果物を添付していないリポ (npm や mooncakes などのレジストリだけに出す物) は対象にしない。
