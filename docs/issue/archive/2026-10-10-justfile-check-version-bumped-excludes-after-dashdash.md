---
title: justfile の _check-version-bumped で --excludes が -- の後ろにあり効いていない疑い
status: resolved
category: bug
created: 2026-10-10T01:13:53+09:00
origin: 自リポ TODO
close_reason: implemented
---

# justfile の _check-version-bumped で --excludes が -- の後ろにあり効いていない疑い

## 概要

justfile の `_check-version-bumped` (91 行目付近) が次の形で呼んでいる。

```
bump-semver vcs diff -q "${bn}@origin" -- "$@" --excludes 'glob:src/**/*_test.go'
```

`--` より後ろは PATH フィルタ扱いなので `--excludes` はフラグとして解釈されず、DR-0033 の「テスト専用変更を bump 対象から外す」除外が効いていない可能性がある。`just push` 実行時に次の警告が出る (2026-10-10 観測、docs のみの push で実害なし)。

```
bump-semver: warning: PATH "--excludes" looks like a flag; everything after '--' is treated as a PATH filter, not a flag — move flags before '--'
```

## 背景

- 修正案: `--excludes 'glob:src/**/*_test.go'` を `--` の前へ移す
- timespec.mbt の退避先にも同種の未 push fix (`fix(justfile): move vcs diff --excludes before --`) があった。他リポの justfile にも同じ誤りが複製されている可能性がある
- 採否の前に、テストファイルだけの変更で実際に bump が要求されるか (除外が効いていないか) を実機で裏取りする

## 受け入れ条件

- [ ] テストファイルのみの変更で除外が効くことを実機確認 (修正前後の比較)
- [ ] justfile の `--excludes` を `--` の前へ移し、警告が出ないことを確認
- [ ] 他リポの justfile に同じ誤りの複製がないか確認し、あれば各リポへ起票または修正

## 対応 (2026-12-05)

除外は効いていなかった (src/foo_test.go だけの変更で、修正前は警告付き rc=1、修正後は rc=0。非テストも変えると修正後も rc=1)。`--excludes` を `--` の前へ移した。他リポでは timespec.mbt に同じ誤りがあり、同リポの docs/issue/2026-12-05-justfile-excludes-after-dashdash.md に起票した
