---
title: vcs outdated で、正本を直して翻訳先は直す所が無いと確かめた時に、それを記録する手段が無い
status: open
category: request
created: 2026-11-22T22:00:00+09:00
origin: kawaz/sockat-py のセッションから
---

# vcs outdated で、正本を直して翻訳先は直す所が無いと確かめた時に、それを記録する手段が無い

## 現象

正本 (`*-ja.md`) だけを直し、翻訳先 (`*.md`) は読み比べて直す所が無いと確かめた場合でも、`bump-semver vcs outdated 'glob:**/*-ja.md' '$1/$2.md'` は stale で落ちる (翻訳先の committer timestamp が古いまま)。翻訳先に何か変更を入れないと push の gate を越えられない。

## 再現

1. `README-ja.md` の見出し「## 入れ方」を「## インストール」に直す。`README.md` の見出しは既に `## Install` で、訳としては直さなくても成り立つ
2. `README-ja.md` だけを commit する
3. `bump-semver vcs outdated 'glob:**/*-ja.md' '$1/$2.md'`

実測 (2026-11-22、sockat-py):

```
vcs outdated: README-ja.md → README.md [stale: derived 1 commit behind source]
rc=1
```

## 利用側で取ったワークアラウンド

英語版の見出しを `## Install` から `## Installation` に変えて同じ commit に入れ、gate を越えた。変えなくてもよい所を変えた形で、翻訳先を確かめたことの記録としては間接的。

## 改善の案 (採否は裏取りしてから決めてほしい)

- 「翻訳先を確かめた、直す所は無い」を記録する口 (commit の trailer、翻訳先側の印、`--accept <derived>` のような明示の操作 等) があれば、意味の無い変更を入れずに済む
- 少なくとも、stale のヒントに「直す所が無い時はどうするか」の案内があると迷わない

いずれも、正本と翻訳先のずれを見落とさないという gate の目的を弱めない形にする必要がある。
