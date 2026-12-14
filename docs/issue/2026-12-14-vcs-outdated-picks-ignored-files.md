---
title: "vcs outdated の glob が、VCS の ignore 対象のディレクトリにあるファイルも拾って untracked で落ちる"
status: open
category: bug
created: 2026-12-14
origin: hyoui-dev のセッション (just push の翻訳ペアの鮮度検査、2026-12-14)
---

# vcs outdated の glob が、VCS の ignore 対象のディレクトリにあるファイルも拾って untracked で落ちる

利用側からの報告。裏を取ってから採否を決めてほしい。

## 現象

リポの `justfile` の push の gate が次を実行している。

```sh
bump-semver vcs outdated 'glob:**/*-ja.md' '$1/$2.md'
```

リポ直下の `tmp.local/` (VCS の ignore 対象。セッションの `$TMPDIR` がこの下を指す運用) に、作業中のエージェントがリポのツリーの写しを置いていた。その写しの中の `README-ja.md` などが glob に当たり、次の出力で exit 1 になって push が止まった (bump-semver v0.48.2、jj のリポ)。

```text
vcs outdated: tmp.local/<session id>/tmp.XXXX/README-ja.md → tmp.local/<session id>/tmp.XXXX/README.md [untracked: derived has no commit ts]
vcs outdated: tmp.local/<session id>/tmp.XXXX/docs/DESIGN-ja.md → tmp.local/<session id>/tmp.XXXX/docs/DESIGN.md [untracked: derived has no commit ts]
```

追跡しているファイルの翻訳ペアは全部 fresh だった。写しのディレクトリを消して同じコマンドを実行すると exit 0 になった。

## 再現の見込み

1. `.gitignore` に `/ignored/` を書いたリポで、`ignored/a/README-ja.md` と `ignored/a/README.md` を作る (どちらも追跡されない)
2. `bump-semver vcs outdated 'glob:**/*-ja.md' '$1/$2.md'` を実行する

上の現象からは exit 1 になるはずだが、この最小の形では試していない。

## 困る点

- 一時置き場をリポの中の ignore 対象のディレクトリに置く運用だと、そこにリポの写しや翻訳ペアを含む展開物を置いただけで、関係のない push が止まる
- 出力は当たったパスを示すので原因には辿り着けるが、「ignore 対象のファイルが検査の対象になった」ことは出力からは読み取れない

## 提案

- FROM の glob で集める source を、VCS が追跡しているファイルに限る (ignore 対象と未追跡の source は対象にしない)。鮮度を commit の時刻で比べる検査なので、commit されていない source は比べようが無い
- それが既定として不適切なら、ignore 対象を除く指定か、除外のパターンを受ける口があると、利用側の justfile で避けられる

## 利用側の回避

写しのディレクトリを消した。
