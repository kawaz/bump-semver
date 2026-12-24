---
title: 成果物の attestation と build.yml の構成を他のリポへ広げる
status: open
category: task
created: 2026-12-24
origin: 自リポ TODO (kawaz 2026-12-24 「ここでうまく行くようなら reference を更新して、他でも順次適用を広げる」)
---

# 成果物の attestation と build.yml の構成を他のリポへ広げる

bump-semver では v0.49.1 で `build.yml` の構成が動き、成果物 12 個と Homebrew で入れたバイナリの検証が通った。決まりと手順は claude-rules-personal の reference `justfile/release-pipeline` の「成果物の attestation」にある。

各リポの次のリリースに合わせて入れ、そのリリースの成果物を検証してからチェックを付ける。

## 対象 (最新の GitHub Release に成果物があるリポ、2026-12-24 に確認)

署名と notarize をしているリポも、どれも Actions の上で行っている。署名と notarize が終わった後のファイルに attestation を付ける。

- [ ] port-peeker (Go。bump-semver に最も近い)
- [ ] stable-which (Rust、署名なし)
- [ ] die
- [ ] sockat-rs (`attest-build-provenance@v2` からの置き換え)
- [ ] llm-gateway (`attest-build-provenance@v2` からの置き換え)
- [ ] authsock-warden (macOS の署名と notarize あり)
- [ ] jj-worktree (macOS の署名と notarize あり)
- [ ] LaserGuide (macOS の署名と notarize あり)
- [ ] ccmsg
- [ ] ccmsg-protocol

port-peeker、stable-which、die、authsock-warden、jj-worktree、LaserGuide の release.yml は `ci.yml` を呼んでいない。[release-waits-for-ci](./2026-11-18-release-waits-for-ci.md) の追従も同じ変更で済ませられる。

成果物を添付していないリポ (npm や mooncakes などのレジストリだけに出す物) は対象にしない。
