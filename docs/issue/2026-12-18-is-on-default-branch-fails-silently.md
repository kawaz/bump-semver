---
title: vcs is on-default-branch が失敗の理由を出力せず、残った worktree のブランチで止まった時に原因が分からない
status: open
category: bug
created: 2026-12-18
origin: kawaz/procline-dev のセッションから
---

# vcs is on-default-branch が失敗の理由を出力せず、残った worktree のブランチで止まった時に原因が分からない

## 現象

`bump-semver vcs is on-default-branch` は、失敗する時に stdout にも stderr にも何も出力せず rc=1 で終わる。`just push` の依存タスクとして実行すると、ログには `error: recipe check-on-default-branch failed on line 55 with exit code 1` だけが残り、既定のブランチに居ないのか、現在のブランチを 1 つに決められないのかが分からない。

kawaz/procline-dev (jj の colocate リポジトリ) では、サブエージェントが作った使い捨ての git worktree 3 つのブランチ (`worktree-agent-<id>`) が、`main` より 1 つ先の commit に残っていた。colocate なので git のブランチが jj の bookmark として見え、`heads(::@ & bookmarks())` がその 3 つを返すため、`main` の先に commit を積んだだけの状態で `just push` が最初の検査で止まった。原因は `bump-semver vcs get current-branch` を別に実行して分かった。

## 再現 (bump-semver v0.48.2、2026-12-18 に実機で確認)

```bash
d=$(mktemp -d) && cd $d && git init -q -b main && git commit -q --allow-empty -m init && jj git init
echo a > a.txt && jj commit -m a a.txt && jj bookmark set main -r @-
echo b > b.txt && jj commit -m b b.txt        # main の 1 つ先に commit を積む
bump-semver vcs is on-default-branch; echo rc=$?   # → rc=0

c=$(jj log -r @- --no-graph -T commit_id)
git branch wt-1 $c && git branch wt-2 $c && jj git import   # 残った worktree のブランチに相当
bump-semver vcs is on-default-branch; echo rc=$?   # → 出力なし、rc=1
bump-semver vcs get current-branch; echo rc=$?     # → bump-semver: current-branch: ambiguous (multiple bookmarks at head: wt-1, wt-2)、rc=4

git branch -D wt-2 && jj git import               # ブランチが 1 つだけの場合
bump-semver vcs is on-default-branch; echo rc=$?   # → 出力なし、rc=1
bump-semver vcs get current-branch                 # → wt-1
```

## 利用側で取ったワークアラウンド

残っていた worktree に変更が無いことを確認して `git worktree remove` で外し、`jj bookmark delete` で対応する bookmark を削除した。その後は `bump-semver vcs get current-branch` が `main` を返し、検査は rc=0 になった。

## 所感 (採否と実装は裏取りしてから決めてほしい)

- `vcs is on-default-branch` が失敗する時に、現在のブランチとして判定した名前 (または ambiguous の理由) と既定のブランチの名前を stderr に出すと、`just push` のログだけで原因が分かる。`vcs is` の他の述語が失敗時に無言なのが仕様かどうかは確認していない
- 複数の bookmark を ambiguous にするのは `src/vcs_backend_jj.go` の `CurrentBranch` のコメントにある決定どおりの振る舞いに見える。worktree のブランチを残す側 (worktree を作る hook や、サブエージェントの後始末) で防ぐ話かもしれず、どちらの責務かはこちらでは判断していない
