---
title: ビルドと署名の workflow を権限の分かれた共有リポに置くかを検討する
status: open
category: design
created: 2026-12-24
origin: DR-0044 の検討から
---

# ビルドと署名の workflow を権限の分かれた共有リポに置くかを検討する

`build.yml` は release.yml と同じ権限で書き換えられるので、守れるのは SLSA Build Level 2 まで ([DR-0044](../decisions/DR-0044-release-attestation.md))。Level 3 にするなら、`build.yml` をリポごとの変更権限では書き換えられない場所に置く必要がある。本リポだけでなく `kawaz/*` のリリース全体の話になる。

## 案

1. 共有リポにビルドと署名の workflow を置き、各リポの release.yml から呼ぶ
2. 共有リポの main に ruleset の「Restrict updates」を bypass 無しで付ける。SSH 鍵を持っていても push できない。public リポでも使える
3. 普段使う `gh` の token を、Administration 権限の無い fine-grained token に替える。token では ruleset を外せなくなる
4. 共有リポを更新する時は、ブラウザで ruleset を一時的に外す。ruleset の変更には sudo mode の再認証が要る

3 は、共有リポを作らなくても単独で効く (全リポの設定が token の漏洩や誤操作から守られる)。

## 得るもの

- 1 つのリポの書き込み権限が漏れても、ビルドの手順を変えた成果物は、共有側の workflow を `--signer-workflow` に指定した検証で落ちる
- リポごとに重複しているビルドと署名の記述をまとめられる

## 代償

- 共有側の不具合や侵害が、呼んでいる全リポに波及する。SHA で固定すると、更新のたびに各リポの変更が要る
- 言語ごとのビルドの違いを入力で吸収する必要がある
- fine-grained token では、メンバーでない public リポに PR を出せない。リポの設定の変更も手作業になる
- sudo mode は一度認証するとしばらく再認証を求められず、その間は同じブラウザを操作できるエージェントも ruleset を変えられる
- 利用側で検証しなければ、書き換えに気づけない (Homebrew の formula は attestation を検証していない)

## 採らないと決めたこと

- 承認用の別の GitHub アカウントは作らない (2026-12-24 kawaz)
- リポの Actions の中に、workflow の変更を止めるゲートを置く形は効かない。push で動くのは push された commit の workflow なので、ゲートも同じ commit で消せる
- パスを制限する push ruleset は private / internal のリポでしか使えない

以上は公式文書で確認した範囲で、実機では試していない。
