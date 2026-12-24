# bump-semver 設計書

> [English](./DESIGN.md) | 日本語

## 背景

kawaz/* 各リポジトリのリリースワークフローで、Cargo.toml / package.json / VERSION / .claude-plugin/{plugin,marketplace}.json のバージョン取得・bump・比較を行う必要がある。既存の汎用 `bump` ツール (`kawaz/go/bin/bump`) は `-f <file> -p <regex>` を毎回指定する必要があり、justfile が冗長になる。

例 (Claude プラグインの 3 ファイルの version を揃える justfile):

```bash
bump {{level}} -w -f .claude-plugin/plugin.json      -p '"version":\s*"([^"]+)"'
bump {{level}} -w -f .claude-plugin/marketplace.json -p '"version":\s*"([^"]+)"'
bump {{level}} -w -f package.json                    -p '"version":\s*"([^"]+)"'
```

3 ファイルに同じ regex を 3 回書くこの形を、ファイル名だけで形式判定する CLI に置き換える。また `compare` サブコマンドを備え、リリース前のバージョンのずれの確認もこの CLI 単体で行える (DR-0006)。

## 解決策

ファイル形式判定をツール内部に閉じ込め、CLI 表面は **action + 入力 + 任意フラグ** だけのフラットな構造にする。さらに入力は **FILE / VER / `-` / `vcs:` / `cmd:` / `glob:`** を位置引数で統一して受け付け、シェルパイプとの合成性を上げる。

## アーキテクチャ

### CLI 構造

コマンドツリーは [spf13/cobra](https://github.com/spf13/cobra) で構築している。bump/read 系は top-level で flat に並べ、`compare` / `vcs` / `completion` をネストした名前空間とする。help の入口は 3 つ (`--help` 短縮 / `--help-full` 完全リファレンス / `<command> --help` 各コマンド別) で、シェル補完は cobra が生成する (`completion <shell>` で bash/zsh/fish/powershell)。各サブコマンドの help の Options セクションは cobra の `FlagSet` からレンダリングされるので、フラグ一覧が実装からずれない。例外は 2 つで、root の `--help` / `--help-full` は手書きの文面 (`help.go`)、トークンを自前で解析する `vcs outdated` は自分のフラグを help の本文に手書きしている。

```
bump-semver [-C|--cwd PATH] <command> ...
├── major | minor | patch          bump (FILE / VER 入力、pre / build は default drop)
├── pre                            pre-release counter advance / set (--pre) / remove (--no-pre)
├── get                            現バージョン読み取り (read-only, multi-input 整合チェック)
├── compare <OP> BASE OTHER...     exit-code 駆動の比較 (20 OP = 5 base × 4 precision)
├── vcs                            git/jj 抽象 helper (DR-0020)
│   ├── bookmark
│   │   └── set                    NAME [-r|--rev REV] [--allow-backwards]
│   ├── commit                     -m MSG PATH.. | --staged | --amend  [--allow-nonexistent-path]
│   │                              (-a/--all は reject)
│   ├── diff                       [-s|--name-status] [-q] REV [PATH..] [--excludes ...]
│   ├── fetch                      [REMOTE] | --remote NAME  (default origin)
│   ├── get                        root | backend | current-branch | commit-id |
│   │                              latest-tag | latest-release | worktree-name |
│   │                              default-branch | default-branch-path |
│   │                              repository | repository-url
│   ├── is                         clean | dirty | git | jj | worktree |
│   │                              on-default-branch   (答えは exit code)
│   ├── outdated                   FROM TO[..] | -- 区切り複数ペア  [--explain --strict --glob-*]
│   ├── promote                    default branch を現在のコミットへ進める (push しない)
│   ├── push                       --branch/--bookmark NAME [--remote] [--jj-bookmark-auto-advance]
│   ├── sync                       --onto REF   (現在の worktree を REF に rebase)
│   └── tag
│       ├── push                   --rev REV NAME [--remote] [--allow-move]
│       └── delete                 NAME [--remote]   (idempotent rm -f semantics)
└── completion                     <bash|zsh|fish|powershell>   (cobra 自動生成)

OP    = (eq|lt|le|gt|ge)[-major|-minor|-patch]
INPUT = FILE | VER | - | vcs:… | cmd:… | glob:…
```

bump/read 系 (`major` / `minor` / `patch` / `pre` / `get`) は flat。比較・VCS helper・シェル補完はそれぞれ独立したネスト名前空間に閉じ込め、よく使う操作を 1 トークンの深さに保つ (DR-0006, DR-0020)。

グローバルオプション `-C` / `--cwd PATH` は argv のどこに置いてもよく、cobra が argv を解析する前に取り出して `os.Chdir` する (DR-0043)。指定は 1 回だけで、2 回目はエラー。同じ解析前の段階で `-qq` を `--quiet-all` に書き換える。

`compare` は単一の BASE と 1 つ以上の OTHER を取り、各 OTHER を BASE に対して独立に評価する (失敗した OTHER を全部報告、short-circuit しない)。

bump/read アクションへの複数 INPUT は単一の単位として扱う (DR-0004)。検出された全 version は事前に一致している必要があり、name (取れた範囲) も整合性検証される。

`vcs` 名前空間は git/jj の事実取得と変更操作を 1 つの安定した surface で提供する。backend は自動判定 (`.jj` と `.git` 並存時は jj 優先) か `--vcs jj|git|auto` で強制。rev を受け取る箇所はすべて backend 間の rev 表記を翻訳する (`origin/main` ↔ `main@origin`、backend 固有の構文はそのまま通す。DR-0031)。`vcs tag` に `list` verb はない (`git tag --list` / `jj tag list` を使う)。`vcs get commit-id` は `--rev` (default: 最新の固定コミット — git は `HEAD`、jj は `heads((::@-) & (~empty() | merges()))`; DR-0040) 時点の 40-char SHA を返す。worktree (git の linked worktree / jj の secondary workspace) の判定と default branch の扱い (`vcs is worktree` / `on-default-branch`、`vcs get worktree-name` / `default-branch` / `default-branch-path`、`vcs sync`、`vcs promote`) は DR-0038、remote URL からの `owner/repo` 取得 (`vcs get repository` / `repository-url`) は DR-0041。

### 入力モード (FILE | VER | `-` | `vcs:` | `cmd:` | `glob:`)

**version INPUT** (bump/read/compare アクションの位置引数) は以下の手順で解決される (DR-0006、`vcs:` は DR-0008、`glob:` は DR-0024):

0. `glob:<pattern>` は先に、マッチしたファイルのパスへ位置を保ったまま展開する (0 件なら消える。消えた結果 verb に必要な数の INPUT が残らなければエラー)
1. `-` → stdin から VER を 1 行読み込み (1 引数につき stdin 消費は 1 回まで)
2. `vcs:` で始まる → VCS 経由で解決 (DR-0008、後述)
3. `cmd:` で始まる → shell コマンドを実行して stdout から VER を取得 (後述)
4. ファイルとして存在する → FILE 扱い
5. semver としてパース可能 → VER 扱い
6. それ以外 → エラー

`1.2.3` のようにファイル名と VER 文字列が衝突するケースは `./1.2.3` で明示する (Unix 慣習)。

`glob:<pattern>` と `file:<path>` はファイル集合を選ぶ selector で、受け付ける場所が違う:

- `glob:<pattern>` (doublestar, DR-0024) は version INPUT、`--define-rule` の PATTERN、`vcs diff` / `vcs commit` の PATH、`vcs outdated` の FROM / TO、`--excludes` で使える。glob 挙動は `--glob-dotfile` / `--glob-gitignored` / `--glob-ignorecase` で調整可能。
- `file:<path>` (DR-0033) は newline 区切り path list を読む (各行は literal path か `glob:`)。`#` コメント・空行はスキップ、nested `file:` は reject。`vcs diff` / `vcs commit` の PATH と `--excludes` で使える。version INPUT と `vcs outdated` では使えない。

#### `vcs:` 入力 (DR-0008)

`vcs:REV[:FILE]` は jj/git の `<REV>` 時点の `<FILE>` 内容を取得する。VCS は以下の優先順で自動判定: `--vcs jj|git` フラグ (`auto` / 未指定は次へ) → `.jj` ディレクトリ存在 → `.git` ディレクトリ存在。`.jj` と `.git` が並存する (jj colocate モード、kawaz の git-bare + jj-workspace 構成) 場合は **jj が優先** (DR-0016)。

> **latest-tag / latest-release の取得** は `vcs:` の入力構文とサブコマンドの両方で提供する (DR-0032):
>
> - 入力構文 (`vcs:latest-tag([REPO])` / `vcs:latest-release([REPO])`): バージョン文字列だけを返す簡易記法。prerelease は常に除外 (stable only)。`compare gt VERSION 'vcs:latest-tag()'` のような 1 行の比較に向く。
> - サブコマンド (`vcs get latest-tag` / `vcs get latest-release`): オプションが多い (`--include-prerelease`、`--json` で構造化 version schema、`--repository REPO`)。CI / release workflow のシェルパイプライン向け。`latest-release` は `gh` 経由で GitHub Releases を読むため PATH に `gh` が必要。
>
> 取得元 (tag 一覧か GitHub Release か) は `--source` のようなフラグにせずサブコマンド名で分け、各サブコマンドの責務を 1 つにしている (DR-0032)。monorepo-style tag (`pkf-tasks@0.0.12`) の `@`-peel fallback と第三者書き込み可能 remote の信頼境界 (DR-0019) は両経路に引き継がれている。

FILE 省略時は、同じ呼び出しの他の引数のうち FILE を持つもの (実ファイル、または FILE を明示した `vcs:REV:FILE`) からパスを借りる。借り方は verb で違う (DR-0023):

- `compare`: 位置順で最初に FILE を持つ引数 (BASE 側) のパスを借りる
- `get` / bump 系: 重複を除いた全 FILE のパスに展開する。`get a b vcs:main` は `a`, `b`, `vcs:main:a`, `vcs:main:b` の 4 つを読む

借りる先がない場合はエラー。

`bump-semver` は `git fetch` / `jj git fetch` を自動実行しない。古い remote の場合は VCS のエラーがそのまま伝わる。`vcs:` 入力が混ざる invocation での `--write` はエラー (vcs: は read-only)。

#### `cmd:` 入力

`cmd:<shell-command>` は `<shell-command>` を `bash -c` で実行し、stdout の最初の非空行を VER として取得する。leading `v` は strip され、SemVer 2.0.0 として parse される。`vcs:` と同じく **read-only** で、`cmd:` 入力を含む呼び出しに `--write` を付けると、FILE 入力の有無にかかわらずエラーになる。child は専用 process group で実行され、30 秒の hard timeout で group 全体を kill、stdout / stderr は cap (64 KiB / 4 KiB) されて暴走コマンドを防ぐ。

主な用途は「ビルド済みバイナリの `--version` 出力」と「version files」を 1 つの `bump-semver` 呼び出しで横断比較するケース。例えば `bump-semver compare eq VERSION 'cmd:./bin/mytool --version'` で「VERSION の値とバイナリに焼かれた version 文字列が一致しているか」を release gate にできる (= `bump-version` 後の `go build` 忘れを検出)。

エラー伝播: コマンドの exit code 非 0 → child の stderr を含めてエラー、stdout 空 → `command produced no output` エラー、stdout の最初の行が SemVer として parse 不可 → `cmd:<command>: "<line>" is not a valid version` エラー。command 文字列の責任分担は [信頼境界](#信頼境界) を参照。

### カスタムルール (`--define-rule`, DR-0029)

形式判定器は built-in ルールテーブル (後述) を持つが、1 回の invocation で `--define-rule <PATTERN>` により独自ルールを宣言できる。PATTERN は絶対/相対 path、basename、`glob:<pattern>` のいずれかで、ルールブロックを開く。後続の rule-body フラグは次の `--define-rule` までそのブロックに属する:

- `--format` `text|json|yaml|toml|xml` — そのブロックの抽出方式
- `--version-path DOTPATH` / `--version-regex REGEX` — version の所在
- `--name-path DOTPATH` / `--name-regex REGEX` — optional な package-name field

最初の `--define-rule` より前に置いた rule-body フラグは global default block (named block 非カバーの全 SOURCE をカバー) になる。CLI 定義ルールは built-in テーブルを常に override し、CLI ルールの抽出失敗は **hard error** — built-in への silent fall-through はない。

### 引数排他ルール

| 組み合わせ | 動作 |
|---|---|
| `--pre` + `--no-pre` | エラー (排他) |
| `--build-metadata` + `--no-build-metadata` | エラー (排他) |
| `--write` + `get` / `compare` | エラー (read-only / 比較に書き戻しは無意味) |
| `--pre` / `--build-metadata` + `get` / `compare` | エラー (`get` で外すなら `--no-pre` / `--no-build-metadata`) |
| `--json` + `compare` | エラー (`compare` の結果は exit code だけ) |
| `--write` + `vcs:` / `cmd:` 入力 | エラー (これらは read-only 入力) |
| `--write` 指定時に FILE 入力 0 個 | エラー (`--write requires at least one FILE`) |
| `--write` + 中身の入った stdin パイプ (単一 FILE INPUT) | エラー (パイプの内容に書き戻し先はない) |
| `-C` / `--cwd` を 2 回 | エラー |
| `vcs commit -a` / `--all` | エラー (DR-0020 safety: 明示 stage せよ) |
| `vcs commit --staged` + `PATH..` | エラー (排他) |
| `vcs fetch` で位置引数 REMOTE と `--remote` 併用 | エラー (排他) |
| `vcs push` で `--branch` と `--bookmark` 併用 | エラー (同義語、片方だけ渡す) |

### モジュール構成

Go ソースは `src/` 配下に隔離し、リポジトリ直下にはメタ情報 (README / docs / justfile / VERSION / go.mod 等) のみを置く。`go.mod` 自体はリポジトリ直下のままで、module path は `github.com/kawaz/bump-semver` から変わらない。ビルドは `go build ./src`。

```
.
├── go.mod / go.sum
├── justfile                 build / lint / test / bump-version / push レシピ
├── VERSION
├── README{,-ja}.md
├── CHANGELOG.md
├── docs/
├── tests/
└── src/
```

`src/` は単一の `package main` で、ファイルは責務でグループ化される (`*_test.go` は同じディレクトリに置く):

| グループ | ファイル | 責務 |
|---|---|---|
| エントリ | `main.go`, `exit.go` | プロセスの入口、exit code 定数と exit code を運ぶ `exitErr` |
| CLI / cobra | `cobra_*.go`, `cli_types.go`, `help.go` | cobra コマンドツリー、フラグ定義と独自 `pflag.Value`、`-C` / `--cwd` と `-qq` の解析前処理、help (root の `--help` / `--help-full` は `help.go`)、フラグエラーの整形、解析結果のデータモデル (`cliArgs`) |
| bump / get の実行 | `cli_dispatch.go` | bump 系と `get` の実行、全 INPUT の整合性検証、`--write` の二相書き込み (DR-0035)、hint 出力 |
| カスタムルール | `cli_define_rule.go`, `rule_resolver.go`, `rule_apply.go` | `--define-rule` ブロックのデータモデル、PATTERN のマッチ強度による選択、CLI ルールを built-in の抽出処理に橋渡し (DR-0029) |
| 入力解決 / 形式判定 | `resolve.go`, `rules.go`, `suffix.go`, `handler.go` | 入力解決 (FILE/VER/`-`/`vcs:`/`cmd:`/`glob:`)、confidence-ranked ルールテーブル (DR-0005)、backup-suffix fallback (DR-0013)、`Handler` interface |
| 形式ハンドラ | `format_*.go`, `jsonpath.go` | format 別 Inspect / Replace (`format_xml_dotpath.go` は `--define-rule` の `--format xml` 用) |
| SemVer コア | `semver.go`, `compare.go`, `json.go` | SemVer 2.0.0 parse / Bump / Compare、`compare` の実行と exit code、`--json` 出力スキーマ (DR-0007) |
| VCS レイヤ | `vcs.go`, `vcs_backend.go`, `vcs_backend_git.go`, `vcs_backend_jj.go`, `vcs_repository.go`, `vcs_cmd.go`, `cmd_vcs_outdated.go`, `cmd_vcs_get_latest*.go` | `vcs:` 入力と VCS 判定、rev 翻訳 (DR-0031)、git/jj backend (同一パッケージ内のファイル分割、DR-0036)、remote URL の正規化 (DR-0041)、`vcs` サブコマンドと入力バリデータ (DR-0034)、`outdated` / `latest-tag` / `latest-release` (DR-0027/0028/0032) |
| Glob / path list | `glob.go`, `glob_backref.go`, `file_input.go` | `glob:` マッチ + backref (DR-0024 / DR-0028)、`file:` path list (DR-0033) |
| `cmd:` 入力 | `cmd_source.go`, `cmd_source_unix.go`, `cmd_source_other.go` | process-group kill / timeout / 出力 cap 付き shell コマンド入力 |

`spec_table_test.go` が DR-0006 の SemVer 仕様テーブルを駆動する。

### 形式判定 — path-aware, confidence-ranked (DR-0005)

判定は `CandidateRule` の **テーブル** で行う。各行が「path-pattern, format, version-paths, name-paths」のタプルで、確度降順に並ぶ。入力 FILE に対する手順:

1. ルールを確度降順 (3 → 2 → 1) に巡回
2. ルールの path-pattern にマッチしたら抽出 (Inspect) を試行
3. 抽出成功 (version の値が空でない文字列で取れた) なら、そのルールが採用される。`VersionPaths` の評価は format で違い、JSON は全 path が揃う必要があり (`package-lock.json` の自己整合チェック)、TOML は候補を順に試して最初に取れた 1 つを使う (DR-0014 / DR-0021)。SemVer としての構文検証はルール採用の後に行うので、採用されたルールの値が SemVer でなければ下位ルールに降りずにエラーになる
4. 抽出失敗 (path 不在・空値・パースエラー) → 次にマッチするルールに降りる
5. 全てのマッチルールが失敗したら、最後のエラーを `<path>: <ruleName>: <reason>` で返す

確度レベル (全ルールの一覧は `bump-semver --help-full` の「Supported file formats」):

- **3 — path-pinned**: 相対パス suffix (`.claude-plugin/marketplace.json`) や一意な basename (`Cargo.toml`, `pyproject.toml`, `VERSION`, `package.json`, `package-lock.json`, `pom.xml`, `project.pbxproj`, `Info.plist` 等)
- **2 — basename only**: 任意ディレクトリの `marketplace.json` / `plugin.json` (Claude plugin の慣習だが `.claude-plugin/` 配下とは限らない)、および basename で決まる text 系 manifest (`build.gradle`, `build.sbt`, `mix.exs`, `v.mod`, `build.zig.zon` 等)
- **1 — 拡張子 fallback**: `*.json` / `*.yaml` / `*.yml` / `*.toml` の top-level `.version`、`*.csproj` / `*.fsproj` / `*.vbproj`、`*.cabal` / `*.spec` / `*.gemspec` / `*.podspec` / `*.nimble` / `*.xcconfig`。確度 1 でマッチすると hint を出す (DR-0010)

これにより `.claude-plugin/` 外の `marketplace.json` も Claude plugin としてまず試行され (確度 2)、`.metadata.version` を持たなければ素直に top-level `.version` の汎用 JSON に降格する (確度 1)。どのルールの path-pattern にもマッチしない時は、basename 末尾の backup 系 suffix (`.bak` / `.orig` / `.YYYYMMDD` / `~` 等) を 1 段だけ剥がして判定し直す (DR-0013)。新ファイル形式の追加 = **テーブル 1 行追加** (新 format なら新 format-specific Inspect/Replace ペアを 1 つ追加) で済む。CLI 表面には `--pattern` フラグは出さない。

built-in ルールが使う format は `json`, `toml`, `yaml`, `text` (`format_text.go`: `VERSION` のような全文プレーン内容に加え、`*.cabal` / `*.spec` / `build.gradle` / `*.xcconfig` 等 1 行 manifest 向けの正規表現による行単位の書き換え。DR-0012 / DR-0018 / DR-0030), `pbxproj` (DR-0015、Xcode の multi-match 同期), `xml` (DR-0015、Apple plist の `<key>/<string>` ペア専用), `xml-element` (DR-0018、slash-rooted XML path lookup。`pom.xml` / `*.csproj` 等で使用) の 7 つ。`xml` と `xml-element` は意図的に別 format として並列に dispatch する: plist の flat key-value と Maven/.NET の入れ子 element では評価規則が違うため、責務を分離している。`--define-rule` の `--format xml` はこのどちらとも別で、json / yaml / toml と同じ dot-path で要素と属性を引く (`format_xml_dotpath.go`, DR-0029)。

stdin がパイプ **かつ INPUT が FILE 1 個** のときは、FILE を上記判定のための名前としてだけ使い、内容は stdin から読む (`jj file show <rev> Cargo.toml | bump-semver get Cargo.toml` のような使い方)。この形で `--write` を付けるとエラー。パイプが空 (例: CI step の stdin に配線された writer 不在の FIFO) ならディスク上の FILE 読みにフォールバックし、`--write` も通常通り効く。複数 INPUT のときは stdin パイプを無視してファイルから読む (cat / sed と同じく明示 INPUT が優先)。`-` を INPUT に書くと stdin から VER を 1 行読む (入力モードの 1)。

### Handler interface と整合性検証 (DR-0004)

各 handler はファイル中の version-like / name-like 値を全部記録した `Inspection` を返す:

```go
type Field struct {
    Value string
    Path  string  // エラー表示用: "$.version", "[package].version", "(file content)" 等
}

type Inspection struct {
    Versions []Field  // 1+
    Names    []Field  // 0+ (optional)
}

type Handler interface {
    Inspect(content []byte) (Inspection, error)
    Replace(content []byte, current, newVersion string) ([]byte, error)
}
```

bump 系と `get` は全 INPUT 横断で `Versions` と `Names` を集約し、以下を要求する (`compare` は INPUT ごとに内部で整合を確かめ、INPUT 同士の name は比べない):

- 全 version field が一致 (不一致なら `version mismatch:` でカラム整列の縦列挙、起源ラベル付き)
- 取れた範囲で全 name field が一致 (不一致なら `name mismatch:` ...)。name を持たないファイルはスキップされるので `Cargo.toml` + `VERSION` 混在は問題なく通る

`Replace` は version field のみ書き換え、name は触らない。`package-lock.json` handler は `json.Decoder` で構造を辿るので、依存エントリ (`$.packages["node_modules/..."]`) の version は仮に root version と同値でも書き換わらないことが保証される。

`--write` は 2 段階で書き込む (DR-0035)。まず全 FILE の `Replace` を計算し、1 つでも失敗したら何も書かずにエラー終了する。全件成功した後で、各 FILE を同じディレクトリの一時ファイルに書いて rename で置き換える。symlink はリンク先の実体を書き換えて symlink 自体は残し、ファイルの mode も保つ。書き込み段の途中で失敗した時の巻き戻しはしない。

### bump セマンティクス

バージョン文字列は SemVer 2.0.0 構文に kawaz 拡張 prefix/sep を加えた以下を受理する (DR-0003 + DR-0006):

```
本体: ((v|ver|version)[._-]?)?\d+[._]\d+[._]\d+      (sep1 == sep2 を強制)
pre:  -<id>(.<id>)*                                  (SemVer 2.0.0 仕様)
meta: +<id>(.<id>)*                                  (SemVer 2.0.0 仕様)
```

- prefix (`v` / `ver` / `version`) の直後には区切りを 1 つ置ける (`.` / `_` / `-`、例 `v_1.2.3` / `ver-1.2.3`)。区切りは prefix がある時だけ
- 本体セパレータは `.` または `_` のみ。`-` は pre-release の `-` と衝突するため **不可** (DR-0006)
- 数値のみの識別子 (本体・pre 共通) は leading zero 禁止 (SemVer 仕様)
- build metadata は leading zero 許容 (仕様)

prefix と separator は `Bump` / `String` を通して保持される。`pre` と `build metadata` は default では bump 時に **drop** される (DR-0006、npm 流 strip-don't-bump とは異なる単一規則)。

| 入力 | アクション | 出力 |
|---|---|---|
| `1.2.3` | `patch` | `1.2.4` |
| `v1.2.3` | `patch` | `v1.2.4` |
| `version_1_2_3` | `minor` | `version_1_3_0` |
| `1.2.3-rc.0` | `patch` | `1.2.4` (drop) |
| `1.2.3-rc.0` | `pre` | `1.2.3-rc.1` (counter advance) |
| `1.2.3-rc1` | `pre` | error (英数字混在は incremental ではない) |
| `1.2.3` | `pre --pre rc.0` | `1.2.3-rc.0` (上書き) |
| `1.2.3-rc.0` | `pre --no-pre` | `1.2.3` (削除) |
| `1.2.3-rc.0` | `patch --pre rc.0` | `1.2.4-rc.0` (bump + 再付与) |
| `1.2.3-rc.0+build` | `patch` | `1.2.4` (両 drop) |

separator 不一致 (`1.2_3`) はエラー。

`pre` アクションの 3 モード:

- 引数なし: 末尾識別子が pure numeric なら `+1` (`rc.0 → rc.1`)、それ以外エラー
- `--pre PRE`: PRE 値で完全上書き (元 pre 有無問わず、巻き戻りも許容)
- `--no-pre`: pre 削除 (元 pre 不在でも nop)

### 比較セマンティクス (compare サブコマンド)

`compare <OP> <BASE> <OTHER...>` は SemVer 2.0.0 § 11 順序仕様準拠で、各 OTHER を BASE に対して独立に比較する:

1. MAJOR/MINOR/PATCH 数値比較
2. pre-release あり < 同 base の確定版 (`1.0.0-rc.1 < 1.0.0`)
3. pre-release 同士は識別子比較 (数値 vs 数値は数値順、英数字 vs 英数字は ASCII 順、数値 < 英数字)
4. build metadata は順序比較から完全に除外 (`1.0.0+a == 1.0.0+b`)
5. prefix / sep の違いは正規化 (`v1.2.3` == `1.2.3` == `version_1_2_3`)

各 INPUT は bump 系と同じ FILE/VER/`-`/`vcs:`/`cmd:`/`glob:` 解決ロジックで解決され、複数 version field を持つ INPUT (例: `package-lock.json`) は内部で整合性検証 → 1 値に集約してから比較に渡す。

終了コード:
- `0` = 真 (全 OTHER について)
- `1` = 偽 (失敗した OTHER を全部 stderr に列挙、short-circuit しない)
- `2` = エラー (パース失敗、整合性 NG、未対応ファイル等)

これは `test` / `dpkg --compare-versions` 慣習に揃えた (DR-0006)。エラーは exit `2` なので、偽とエラーをまとめて失敗として扱うスクリプトは `$? -eq 1` でなく `$? -ne 0` で分岐する。

#### precision suffix (DR-0017)

OP には `-major` / `-minor` / `-patch` のいずれかを suffix で付けられる。比較対象の component を切り詰めて評価する:

- `-major`: X のみで比較 (`eq-major 1.2.3 1.9.7` → true)
- `-minor`: X.Y で比較 (`eq-minor 1.2.3 1.2.9` → true)
- `-patch`: X.Y.Z で比較し pre-release は無視 (`eq-patch 1.2.3 1.2.3-rc.1` → true)
- suffix なし: SemVer 2.0.0 § 11 完全比較 (pre-release を含む)

5 base × 4 precision = 20 OP。build metadata は常に無視 (SemVer § 10)。CI で「メジャー upgrade を検知したい」「pre-release 違いは無視して同じ release version か知りたい」用途を 1 行で表現できる。

### 出力

bump 系は成功時に新しいバージョンを stdout に 1 行出力する (`--write` の有無で変わらない)。`get` は現バージョンを 1 行出力する。`--json` を付けると bump 系と `get` は構造化 JSON を出す (DR-0007)。`compare` は predicate true でも stdout 出力なし (パイプライン汚染回避、結果は exit code で取得)。

出力の抑止は 3 段: `--no-hint` は hint だけ、`-q` / `--quiet` は stdout と hint、`-qq` / `--quiet-all` はさらにエラー出力も抑止する。`get` は値そのものが成果物なので、`-q` / `-qq` でも値は出す (`ref=$(bump-semver get FILE -qq 2>/dev/null)` が空文字にならない)。

エラー時は stderr に `bump-semver: <reason>` を1行 + non-zero exit。エラーメッセージは入力起源 (VER / FILE) で wrap 形式が変わる (DR-0006):

- VER 起源: 素のエラーをそのまま (例 `rc1 is not incremental, use --pre PRE`)
- FILE 起源: `<file>:<path>=<value>: <semver-error>` で wrap

複数 INPUT 不一致時はカラム整列の縦列挙 (DR-0006):

```
bump-semver: version mismatch:
  Cargo.toml:[package].version = 1.2.3
  package.json:$.version       = 1.2.4
  <argv>                       = 1.2.3-rc.1
```

起源ラベル: `<file>:<path>` (FILE) / `<argv>` または `<argv:N>` (位置引数の VER。VER が複数の時に番号が付く) / `<stdin>` (`-`) / `vcs:<REV>:<file>:<path>` (`vcs:`) / `cmd:<command>` (`cmd:`)。

#### 終了コード

| code | 意味 |
|---|---|
| `0` | 成功 / predicate が真 |
| `1` | predicate が偽: `compare` の偽、`vcs is` の偽、`get` の version / name 不一致、`vcs diff -q` で差分あり、`vcs outdated` で古い・欠けている派生ファイル |
| `2` | 使い方の誤り、パース失敗、bump 時の version / name 不一致、未対応ファイル、`vcs:` / `cmd:` 入力の解決失敗 |
| `3` | VCS のサブプロセス失敗 (リポジトリでない、コマンド失敗)。`vcs` サブコマンドのみ |
| `4` | 答えが 1 つに決まらない (detached HEAD、bookmark が複数、`vcs get default-branch-path` で該当 worktree なし等)、`vcs tag push` で既存 tag が別 rev を指す。`vcs` サブコマンドのみ |
| `5` | non-fast-forward (`vcs push` / `vcs promote` / `vcs bookmark set`)、`vcs get default-branch-path` で候補が複数。`vcs` サブコマンドのみ |

## 信頼境界

`bump-semver` は 2 通りの方法で外部プログラムを実行し、責任分担も 2 通り異なる:

- **`cmd:` 入力** は任意 shell コマンドを `bash -c` で実行する。command 文字列は呼び出し側の責任 — 自動化は信頼できない入力を連結してはならない。child は専用 process group で動き timeout で group 全体を kill、出力も cap されるが、コマンドの *内容* は設計上信頼される。
- **`vcs` サブコマンドと `vcs:` 入力** はユーザ由来の rev / tag・branch 名 / remote / repository 値を `git` / `jj` / `gh` の argv に渡す。これらは `exec.Command` (no `sh -c`) を経由するためシェルメタ文字は無害だが、`-` 始まりの値はフラグとして解釈されうる。以下の値は dispatch の入口と `vcs:` の解決部で検証してから backend に渡す (DR-0034):

  | 対象 | バリデータ | 拒否 |
  |---|---|---|
  | rev (`vcs diff REV` / `vcs tag push --rev` / `vcs get commit-id --rev` / `vcs bookmark set --rev` / `vcs sync --onto` / `vcs:REV`) | `validateUserRev` | `-` 始まり |
  | remote 名 (`vcs fetch` / `vcs push` / `vcs tag push` / `vcs tag delete` / `vcs get repository` / `repository-url` の `--remote`) | `validateRemote` | 空 / `-` 始まり / 空白含み |
  | tag 名 (`vcs tag push` / `vcs tag delete`)、branch / bookmark 名 (`vcs bookmark set`) | `validTagName` / `validBookmarkName` | 空 / 空白含み / `refs/` 始まり / `-` 始まり |
  | `gh -R` に渡す repo (`vcs get latest-release --repository` / `vcs:latest-release(REPO)`) | `validateGhRepo` | `owner/repo` 形式でない、`-` 始まり、空白含み |
  | `git ls-remote` に渡す repo (`vcs get latest-tag --repository` / `vcs:latest-tag(REPO)`) | `expandRepoArg` | `-` 始まり |

  guard は意図的に最小限 (`-` 始まりのフラグ注入だけ block)。URL スキーム allowlist の全面導入は **採用しない** — remote URL の正当性は呼び出し側責任、`git ls-remote` のパースエラーがより正確、という DR-0019 / DR-0032 の設計判断を維持するため (allowlist は正当な非 GitHub remote を誤拒否しうる)。

## 配布

### リリースフロー

```
just bump-version [patch|minor|major]
  ↓ ensure-clean、VERSION 書き換え (bump-semver --write)、vcs commit
just push
  ↓ check-on-default-branch + ci + check-outdated-translations + check-version-bumped ゲート
  ↓ vcs push --branch <default branch> --jj-bookmark-auto-advance
GitHub Actions (.github/workflows/release.yml) が main の VERSION 変更で起動 (on: push, paths: [VERSION]。workflow_dispatch でも起動可)
  ↓ ci.yml を workflow_call で実行
  ↓ check-version: main に限り、VERSION が latest-release と latest-tag の両方より大きく、同じ version の Release がまだ無いことを確認 (DR-0039)
Linux / macOS / Windows × amd64 / arm64 の 6 ターゲットでビルド (CGO_ENABLED=0)
  ↓
build.yml で各バイナリの .sha256 を作り、actions/attest で全部に attestation を付けてから (DR-0044)、release.yml で gh release create v<VERSION> --target <sha> --generate-notes でタグ + Releases ノートを作成
  ↓
update-homebrew job が kawaz/homebrew-tap の Formula を更新
```

このパターンは kawaz/port-peeker / kawaz/jj-worktree / kawaz/authsock-warden で確立済 (詳細は kawaz/jj-worktree の `docs/decisions/DR-0003-release-flow.md`)。`bump-semver` 自身が VERSION ファイルを bump できるので、ドッグフーディングが成立する。

### Windows サポート

CGO を使わない Go のみの構成 (`CGO_ENABLED=0`) なので、Linux ランナーから全ターゲットをクロスビルドできる。OS で処理が分かれるのは `cmd:` の子プロセスの終了だけで、build tag (`unix` / `!unix`) で分けている: Unix では process group ごと kill し、Windows では直下の子プロセスだけを kill する (孫プロセスは残りうる)。`cmd:` は `bash -c` で実行するので、Windows でも `bash` が要る。Homebrew は対象外で、GitHub Releases にバイナリのみ配布。

## 関連リポジトリ

- kawaz/jj-worktree (Rust): リリースワークフロー / DR / docs ペア整備の参考実装
- kawaz/port-peeker (Go): VERSION ファイル駆動リリースの最小骨格
- kawaz/claude-ccmsg: bump-semver の主要ユースケース (Claude プラグインの3ファイル version 同期)
