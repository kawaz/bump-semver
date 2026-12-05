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

## 追記: 無視されたディレクトリの中を歩き、その中の symlink を辿ってリポの外 (ファイルシステム全体) まで歩いて終わらない (2026-11-19、kawaz/sockat-go のセッションから)

### 現象

kawaz/sockat-go (jj colocate、`.gitignore` に `tmp.local/` あり) で `just push` の `check-outdated-translations` (`bump-semver vcs outdated 'glob:**/*-ja.md' '$1/$2.md'`) が 84 分たっても終わらなかった (CPU 時間 40 分、system 時間が大半)。`.gitignore` で外しているので結果には出ないはずの `tmp.local/` の下を歩いており、その中の symlink を辿ってリポの外に出ている。

- `tmp.local/<セッション id>` はセッションの一時置き場への symlink (`→ ~/.local/share/TMPDIR-diskdrift/tmproot/tmp.XXXX`)。その中に、試験の残骸として別のディレクトリを指す symlink が多数ある
- `find -L tmp.local -maxdepth 8` は filesystem loop を 1879 件報告する
- 走っている bump-semver を `lsof -p` で 400 回覗くと、開いているディレクトリは `/Applications/Xcode.app/.../MacOSX.sdk/usr/share/man/man3`、`/Applications/Microsoft PowerPoint.app/...`、`Outlook.app/...` 等 (リポと無関係なファイルシステム全体)

### 再現 (bump-semver v0.48.2)

```bash
d=$(mktemp -d) && cd $d && git init -q && echo a > README-ja.md && echo a > README.md && echo '/ign/' > .gitignore && git add . && git commit -qm init
mkdir ign && ln -s / ign/root                     # 無視されたディレクトリの中に / を指す symlink
timeout 30 bump-semver vcs outdated 'glob:**/*-ja.md' '$1/$2.md' --vcs git; echo rc=$?
# 期待: すぐ終わる。sockat-go での観測からは、/ の下を歩いて timeout (rc=124) になる見込み (この最小再現自体は未実行)
```

### ワークアラウンド

無視されたディレクトリから外へ向かう symlink を消す (sockat-go では一時置き場の試験の残骸)。リポの `.gitignore` に書くだけでは効かない。

### 所感 (採否と実装は裏取りしてから)

glob の歩行で symlink のディレクトリを辿らない (`**` は物理的な木だけ)、または VCS が無視しているディレクトリにはそもそも降りない、のどちらかで防げそうに見える。上の本文の「無視したファイルを拾う」と同じ根 (歩いてから外すのでなく、歩く前に外す) かもしれない。

## 対応の状況 (2026-12-05)

- symlink の件: `vcs outdated` の歩行 (FROM 側と TO 側の `glob:`) は symlink のディレクトリに降りなくなった。spec §15.6 と DR-0028 は `followSymlinks=false` と決めていたのに、実装が doublestar に `WithNoFollow` を渡していなかった。直した後、`/` を指す symlink を無視されたディレクトリに置いた再現は git / jj とも即座に rc=0 で終わる
- 他の verb (`get` / bump / `compare` / `vcs diff` の `glob:`) も同じ fixture で終わらない。DR-0024 が symlink の扱いを決めていないので未対応。👺IS-Q6 で裁定待ち
- 無視されたファイルを拾う件: 未対応。DR-0024 は glob base の `.gitignore` 1 つだけを読むと決め、nested `.gitignore` / `info/exclude` / global excludes を「未対応」と明記している。直すと全 verb で source になるファイルが変わるので、👺IS-Q5 で裁定待ち。jj (`jj file list`) は git と同じ 3 種の ignore の元を見ていることを確かめた

