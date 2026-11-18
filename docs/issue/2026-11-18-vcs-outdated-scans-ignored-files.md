---
title: vcs outdated が git に無視されたファイル (global の excludes) も拾って翻訳の検査が落ちる
status: open
category: bug
created: 2026-11-18T13:00:00+09:00
origin: kawaz/sockat のセッションから
---

# vcs outdated が git に無視されたファイル (global の excludes) も拾って翻訳の検査が落ちる

## 現象

`bump-semver vcs outdated 'glob:**/*-ja.md' '$1/$2.md'` が、git が無視しているファイル (global の excludes `~/.config/git/ignore` で外しているもの) の下の `*-ja.md` も対象にする。kawaz/sockat (ハブ) で、`tmp.local/<セッション id>/` の下に置かれた一時ファイルの `README-ja.md` 等を拾い、`just check-outdated-translations` が rc=1 で落ちた。リポの `.gitignore` に `/tmp.local` を書くと通る。

## 再現 (bump-semver v0.48.2、2026-11-18 に統括が実機で確認)

```bash
d=$(mktemp -d) && cd $d && git init -q && echo a > README-ja.md && echo a > README.md && git add . && git commit -qm init
mkdir x.local && echo b > x.local/M-ja.md        # *.local は ~/.config/git/ignore で無視される
git status --short --ignored                      # → !! x.local/
bump-semver vcs outdated 'glob:**/*-ja.md' '$1/$2.md' --vcs git
# → vcs outdated: x.local/M-ja.md → x.local/M.md [missing, will fail]   rc=1
```

## ワークアラウンド

リポの `.gitignore` に同じパターン (`/tmp.local` 等) を書く。

## 所感 (採否と実装は裏取りしてから)

VCS が追跡している (または無視していない) ファイルだけを対象にするのが自然に見える。jj でも同じか、`--vcs jj` での振る舞いは未確認。
