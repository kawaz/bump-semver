---
title: just watch recipe が watch-workflow.sh を PATH 前提で呼んでいる
status: open
category: bug
created: 2026-09-19T18:36:31+09:00
origin: sandbox-jev
---

# just watch recipe が watch-workflow.sh を PATH 前提で呼んでいる

## 概要

`just watch` recipe が `watch-workflow.sh` を PATH 前提で呼んでいるため、PATH に無い環境 (Claude Code の Monitor tool から起動した shell) では `command not found` で exit 127 になる (2026-09-19 実測、sandbox-jev セッション)。

## 背景

gh-monitor plugin の実体 `~/.claude-personal/plugins/cache/gh-monitor/gh-monitor/<ver>/scripts/watch-workflow.sh` をフルパスで呼べば動いた。

提案 (フラグ止まり、裏取りしてから採否を決めてほしい): recipe 内で `command -v watch-workflow.sh` が無ければ plugin cache の最新版を探すフォールバックを持つ、または push 後の hint と同様に絶対パスを出す。

## 2026-12-05 の確認

- Claude Code の Bash でも `command -v watch-workflow.sh` は通らない。Claude Code は plugin の `bin/` を PATH に足すが (ccmsg-v1 の `bin/` は PATH に入っている)、gh-monitor は `scripts/` しか持たないので載らない
- 責務は PATH に載せる側 (gh-monitor plugin) にあると判断し、上流に起票した: kawaz/claude-gh-monitor の `docs/issue/2026-12-05-watch-workflow-not-on-path.md`。justfile で plugin cache を探す回避は、写した全リポに同じ boilerplate が増えるので canonical には入れない
- gh-monitor 側が直ったら、本リポで `just watch` が通ることを確かめて close する

## 受け入れ条件

- [ ] `just watch` が PATH に `watch-workflow.sh` が無い環境でも動くか、動かない場合は分かりやすいエラー・代替手段を提示する

## TODO

<!-- wip 時のみ -->
