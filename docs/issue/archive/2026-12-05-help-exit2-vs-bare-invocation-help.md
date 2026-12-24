---
title: vcs の verb の help が「必須の指定が無ければ exit 2」と書くが、何も付けない実行は help を出して exit 0
status: resolved
category: bug
created: 2026-12-05T23:30:00+09:00
origin: 自リポ TODO
close_reason: implemented
---

# vcs の verb の help が「必須の指定が無ければ exit 2」と書くが、何も付けない実行は help を出して exit 0

## 現象 (2026-12-05 実測)

- `vcs sync` (何も付けない) は help を出して exit 0。`vcs sync -q` は `--onto REF is required` で exit 2
- `vcs push` / `commit` / `tag push` / `tag delete` / `get` / `is` / `diff` / `bookmark set` / `fetch` も同じ
- src/cobra_vcs.go 冒頭の "Help routing rule" が「引数なしなら help で exit 0、何か付いていれば dispatcher が exit 2」と決めていて、`TestRun_VcsPush_NoArgs` が固定している。挙動は意図どおり
- 食い違っているのは help の文言: sync / push / commit / tag push の Exit codes は「2 (--onto missing)」等とだけ書く。`vcs diff` だけが「REV missing — currently surfaces as the help text」と書いている
- `vcs fetch --help` の Examples は `bump-semver vcs fetch  # fetch origin` と書くが、実際は help を出して fetch しない

## 直し方

挙動は変えず、各 verb の help の Exit codes を `vcs diff` と同じ書き方 (何も付けなければ help) に揃える。`vcs fetch` の Examples を実際に fetch する形 (`--remote origin`) に直す。

## 受け入れ条件

- [x] 必須の指定がある vcs の verb の help が、何も付けない時に help を出すことを書いている
- [x] `vcs fetch --help` の例が、書いてあるとおりに fetch する

## 対応 (2026-12-24)

- 必須の指定がある verb の help の Exit codes に、何も付けなければ help を出して exit 0 になることを書いた
- `vcs fetch` は help の例ではなく実装を直した。DR-0020 は REMOTE の省略時を `origin` と決めていて、README のリリース前の確認の例も引数なしの `vcs fetch` に頼っている。必須の指定が無い verb なので、`vcs promote` と同じく引数なしでも実行する
- 既存の `TestRun_VcsFetch_DefaultOrigin` は終了コードしか見ておらず、help が出ても通っていた。remote-tracking ref が実際に作られることを確かめる形に強めた
