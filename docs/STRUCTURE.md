# bump-semver リポジトリ物理構造

```
.
├── README.md / README-ja.md      ユーザ向け入口 (CLI の使い方。README-ja.md が原文、README.md が英訳)
├── CHANGELOG.md                  リリースごとの変更履歴
├── CONTRIBUTING.md               コントリビュートの範囲と手順
├── LICENSE                       MIT (kawaz)
├── VERSION                       現バージョン文字列 (release.yml がこれの変更で起動する)
├── go.mod / go.sum               Go module 定義 (リポルートに置く)
├── justfile                      task runner (lint / test / build / ci / bump-version / push / push-wip / sync / promote / watch 等)
├── .gitignore
├── bin/                          ローカルビルド成果物 (gitignore)
├── tests/
│   ├── ci-jj-runs.sh             jj があれば jj backend のテストが実走し、無ければ skip することを確かめる
│   ├── go-mod-tidy-clean.sh      go.mod / go.sum が `go mod tidy` 済みであることを確かめる
│   └── fixtures/                 Go テストが読む固定ファイル
├── docs/
│   ├── DESIGN.md / DESIGN-ja.md  アーキテクチャ + module layout (DESIGN-ja.md が原文、DESIGN.md が英訳)
│   ├── STRUCTURE.md              本ファイル: 物理構造の説明
│   ├── ROADMAP.md                将来検討項目
│   ├── QUESTIONS.md              ユーザの裁定・確認を待つ項目
│   ├── decisions/                設計判断記録 (DR)
│   │   ├── INDEX.md
│   │   └── DR-NNNN-*.md
│   ├── specs/                    言語非依存仕様 (glob-backref) と open question 集
│   ├── testing/                  テスト網羅性 matrix doc (verb の decision table とテスト関数の対応)
│   ├── runbooks/                 定期作業の手順
│   ├── findings/                 調査・不具合の検証記録
│   ├── issue/                    課題・依頼の起票
│   └── journal/                  日々の生記録 (ハマり所→解決策のペア)
├── src/                          Go ソース全部 (単一の package main。テストも同じディレクトリ)
└── .github/
    ├── ISSUE_TEMPLATE/
    │   └── format-request.yml    built-in 形式判定テーブルへの追加依頼
    └── workflows/
        ├── build.yml             release.yml から呼ばれる。6 ターゲットのビルド → .sha256 → attestation
        ├── ci.yml                main への push / PR で `just ci`。release.yml からも workflow_call で呼ばれる
        └── release.yml           main の VERSION 変更 → ci → version 検証 → build.yml → tag + Release → homebrew-tap 更新
```

## `src/` のファイル

ファイル名の prefix で役割が揃っている。テスト (`*_test.go`) は対象の機能ごとに同じディレクトリに置く。

| ファイル | 責務 |
|---|---|
| `main.go` | プロセスの入口 |
| `exit.go` | exit code 定数と、exit code を運ぶ `exitErr` |
| `cobra_*.go` | cobra のコマンドツリー (root / bump / compare / vcs)、`-C` / `--cwd` の解析前処理、独自 `pflag.Value`、フラグエラーの整形、サブコマンドの help |
| `help.go` | root の `--help` / `--help-full` の文面 |
| `cli_types.go` | 解析結果の CLI 引数のデータモデル (`cliArgs`) |
| `cli_dispatch.go` | bump 系と `get` の実行、全 INPUT の整合性検証、`--write` の二相書き込み |
| `cli_define_rule.go` / `rule_resolver.go` / `rule_apply.go` | `--define-rule` のブロック、PATTERN による選択、built-in の抽出処理への橋渡し |
| `resolve.go` | 位置引数の入力解決 (FILE / VER / `-` / `vcs:` / `cmd:` / `glob:`) と不一致の表示 |
| `rules.go` | path-aware confidence ranked ルールテーブル (DR-0005) と format の dispatch |
| `suffix.go` | backup 系 suffix を剥がして判定し直す fallback (DR-0013) |
| `handler.go` | `Handler` interface と `Inspection` |
| `format_*.go` | format 別の Inspect / Replace (json / toml / yaml / text / pbxproj / xml / xml-element、`--define-rule` の xml 用の dot-path) |
| `jsonpath.go` | JSON / TOML / YAML 共通の dot-path 解決 |
| `semver.go` | SemVer 2.0.0 parser + Bump + Compare |
| `compare.go` | `compare` の実行 (結果は exit code) |
| `json.go` | `--json` 出力スキーマ (DR-0007) |
| `vcs.go` | `vcs:` 入力、VCS の自動判定、rev 翻訳、rev / remote / repository のバリデータ |
| `vcs_backend*.go` | git / jj backend の interface と実装 (`_git` / `_jj` に分割) |
| `vcs_repository.go` | remote URL から `owner/repo` と https URL への正規化 (DR-0041) |
| `vcs_cmd.go` | `vcs` サブコマンド群の実行 (tag / bookmark 名のバリデータを含む) |
| `cmd_vcs_*.go` | `vcs outdated` と `vcs get latest-tag` / `latest-release` |
| `glob.go` / `glob_backref.go` / `file_input.go` | `glob:` の展開、glob-backref (`vcs outdated` の FROM→TO)、`file:` の path list |
| `cmd_source*.go` | `cmd:` 入力 (`_unix` / `_other` で子プロセスの終了処理を分ける) |

## 設計上のポイント

### `src/` 配下に Go ソースを隔離

リポジトリ直下にはメタ情報 (README / docs / justfile / VERSION / go.mod 等) のみを置き、Go ソースは `src/` に集約する。`go.mod` 自体はリポルートに残しているため module path は `github.com/kawaz/bump-semver` のまま。`src/` は `package main` なので他のモジュールから import するものではなく、ビルド対象の指定 (`./src`) として使う。

ビルドターゲット指定:
- `go build ./src` (justfile `build` recipe / release.yml ともに `./src`)
- `go test ./...` は go.mod 起点でリポ全体を巡るので `src/` 配下のテストも自動で実行される

### `go.mod` をリポルートに置く理由

`src/go.mod` のように切り出すと module path が `github.com/kawaz/bump-semver/src` となり、リポ名と import 名がずれて気持ち悪い。リポルートに `go.mod` を置きつつビルド対象だけ `./src` に閉じる構成が、`port-peeker` 等の他 kawaz/* リポと統一が取れる方針。

### `bin/` はローカル成果物のみ

`just build` は `bin/bump-semver` を生成するが、CI はリポジトリの `bin/` を使わずに直接 `go build` する。`bin/` は `.gitignore` 対象。

### release.yml は `VERSION` の変更で起動する

`paths: ["VERSION"]` により、main への push のうち VERSION を変えたものでだけ release workflow が起動する。`just bump-version [level]` がこのファイルを書き換えて release commit を作る (push は `just push`)。

### `spec_table_test.go` の役割

DR-0006 のテーブル (Bump 挙動の表 / Compare の順序例) を Go の table-driven テストとして転記したもの。仕様変更時はまずこのファイルを更新 → 実装が追従する形で TDD を回す。
