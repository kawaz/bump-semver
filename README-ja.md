# bump-semver

> [English](./README.md) | 日本語

バージョンを記録したファイル (`Cargo.toml`、`package.json`、`VERSION` など) の SemVer 文字列を取得・bump・比較する CLI。ファイル形式は basename から自動判定するので、regex を指定する必要はない (`--pattern` のようなフラグは持たない)。あわせて、justfile や Taskfile などのタスクランナーで git と jj の違いを意識せずに定型処理 (commit、push、tag の push、branch の移動など) を書ける `vcs` サブコマンド群と、翻訳などの派生ファイルが正本より古くなっていないかを commit の時刻で調べる `vcs outdated` を持つ。アクションは `major` / `minor` / `patch` / `pre` / `get` の 5 つで、ほかに `compare` / `vcs` / `completion` のサブコマンドがある。新しいバージョンは常に stdout に出力するので、シェルのパイプラインに組み込みやすい。

## なぜ作ったか

既存のバージョン bump CLI は「汎用すぎて毎回 regex を指定する必要がある」か「特定のファイル形式しか扱えない」のどちらかに偏っている。`bump-semver` は逆の立場を取り、作者が実際に使うファイル形式だけを正確に扱い、新しい形式は具体的な必要が出た時に足す。その結果、小さく、方針がはっきりしていて、挙動を予測しやすいツールになっている。

## インストール

```bash
brew install kawaz/tap/bump-semver
```

`kawaz/tap` は [`kawaz/homebrew-tap`](https://github.com/kawaz/homebrew-tap) のこと。tap を先に追加する 2 段階の書き方でもよい: `brew tap kawaz/tap && brew install bump-semver`。

Linux / macOS / Windows (amd64, arm64) のビルド済みバイナリも GitHub Releases に公開している。

### ビルド元の検証

v0.49.0 以降のバイナリには、このリポジトリの release workflow がどの commit からビルドしたかを示す [artifact attestation](https://docs.github.com/en/actions/concepts/security/artifact-attestations) が付いている。[GitHub CLI](https://cli.github.com/) で検証できる:

```bash
# ダウンロードしたバイナリ
gh attestation verify bump-semver-linux-amd64 --repo kawaz/bump-semver \
  --signer-workflow kawaz/bump-semver/.github/workflows/release.yml

# Homebrew で入れたバイナリ
gh attestation verify "$(command -v bump-semver)" --repo kawaz/bump-semver \
  --signer-workflow kawaz/bump-semver/.github/workflows/release.yml
```

検証に通ると exit 0、改変されたファイルや attestation の無いファイルでは 0 以外を返す。証明するのはビルド元だけで、コードが安全かどうかは保証しない。

## 使い方

```
bump-semver get <INPUT...>
bump-semver <major|minor|patch|pre> <INPUT...> [--write]
bump-semver compare <eq|lt|le|gt|ge|...> <BASE> <OTHER...>
bump-semver vcs get <root|backend|current-branch|worktree-name|default-branch|default-branch-path>
bump-semver vcs get commit-id [--rev REV]
bump-semver vcs get latest-tag [--include-prerelease] [--repository REPO] [--json]
bump-semver vcs get latest-release [--include-prerelease] [--repository REPO] [--json]
bump-semver vcs get <repository|repository-url> [--remote NAME]
bump-semver vcs is <clean|dirty|git|jj|worktree|on-default-branch>
bump-semver vcs diff [-s|--name-status] [-q|--quiet] REV [PATH..] [--excludes PATTERN]...
bump-semver vcs commit -m MSG <PATH..|--staged>
bump-semver vcs commit --amend [-m MSG] [PATH..|--staged]
bump-semver vcs fetch [REMOTE]
bump-semver vcs push --branch NAME [--remote REMOTE] [--jj-bookmark-auto-advance]
bump-semver vcs bookmark set NAME [-r REV] [--allow-backwards]
bump-semver vcs promote
bump-semver vcs sync --onto REF
bump-semver vcs tag push --rev REV NAME [--remote REMOTE] [--allow-move]
bump-semver vcs tag delete NAME [--remote REMOTE]
bump-semver vcs outdated FROM TO[..]
bump-semver completion <bash|zsh|fish|powershell>
bump-semver --version [--json]
bump-semver --help | --help-full
```

`<INPUT>` は **FILE パス** / **生の VER 文字列** / **`-` (stdin から VER を 1 行読む)** / **`vcs:REV[:FILE]` または `vcs:<関数>(...)`** (VCS から読む、[vcs: 入力](#vcs-入力) 参照) / **`cmd:<shell-command>`** (shell コマンドの出力から読む、[cmd: 入力](#cmd-入力) 参照) のいずれかで、複数指定する時は混在してよい。

上記のどのコマンドも global な `-C PATH` / `--cwd PATH` (git の `-C` 相当) を受け付ける。argv のどこに置いてもよく、他の処理より先に `PATH` へ移動する。`(cd PATH && bump-semver ...)` の短縮形として使える。

ヘルプは 3 段構成:

- `bump-semver --help` / `-h`: 1 画面に収まる短い概要 (アクション一覧と主な使い方)
- `bump-semver --help-full`: 完全なリファレンス (対応ファイル形式の表、全 Examples、終了コードなど)
- `bump-semver <コマンド> --help`: コマンドごとの詳細。`bump-semver patch --help` で bump 共通の help (major / minor / patch)、`bump-semver pre --help` で pre の 3 モード、`bump-semver compare --help` で精度 suffix を含む全 20 OP。`bump-semver vcs get --help` のように `vcs` の各サブコマンドにもある

### アクション

| アクション | 効果 |
|---|---|
| `major` | major を bump (`X.0.0`)。pre-release / build metadata はデフォルトで落とす |
| `minor` | minor を bump (`x.Y.0`)。同上 |
| `patch` | patch を bump (`x.y.Z`)。同上 |
| `pre`   | pre-release の counter を進める / 上書きする / 削除する (3 モード、後述) |
| `get`   | 現在のバージョンを出力する (複数 INPUT の整合性チェックも兼ねる) |

### compare サブコマンド

```
bump-semver compare <OP> <BASE> <OTHER...>
```

`<OP>` は `eq` / `lt` / `le` / `gt` / `ge` のいずれか。SemVer 2.0.0 の順序規則で比較する (build metadata は順序比較から除外し、prefix と区切り文字の違いは正規化する)。`<BASE>` を基準に、各 `<OTHER>` を個別に「BASE OP OTHER」として評価する ([DR-0023](./docs/decisions/DR-0023-n-arg-extension.md))。

| OP | 真となる条件 |
|---|---|
| `eq` | BASE が全 OTHER と等しい |
| `lt` | BASE が全 OTHER より小さい |
| `le` | BASE が全 OTHER 以下 |
| `gt` | BASE が全 OTHER より大きい |
| `ge` | BASE が全 OTHER 以上 |

終了コード: `0` = 真 / `1` = 偽 / `2` = エラー (`test` や `dpkg --compare-versions` と同じ規約)。`1` の時は、全 OTHER を評価し終えてから、失敗したペアごとに stderr へ 1 行ずつ詳細を出す (`compare gt: VERSION (0.26.3) is not greater than O1=vcs:main@origin (0.27.0)` の形式)。`-qq` で消せる。

OP に `-major` / `-minor` / `-patch` の suffix を付けると、比較する精度をそこまでに切り詰められる ([DR-0017](./docs/decisions/DR-0017-compare-precision-suffix.md))。5 種 × 4 精度 = 20 OP。

OTHER 側の `vcs:REV` で FILE を省略すると BASE の path を使う: `compare gt VERSION vcs:main vcs:v1.0.0` は `vcs:main:VERSION` と `vcs:v1.0.0:VERSION` を読む。

```bash
bump-semver compare eq Cargo.toml v1.2.3 && echo same
bump-semver compare lt 1.2.3-rc.1 1.2.3                       # exit 0 (rc < 確定版)
bump-semver compare eq-major 1.2.3 1.9.7                      # exit 0 (同じ major)
bump-semver compare eq-patch 1.2.3 1.2.3-rc.1                 # exit 0 (pre-release を無視)
bump-semver compare lt-minor Cargo.toml vcs:origin/main       # minor 以下の差しかないか
bump-semver compare gt VERSION 'vcs:main@origin' 'vcs:v1.0.0' # main と v1.0.0 のどちらよりも上か
```

### vcs サブコマンド

```
bump-semver vcs get <key>                              # key は下の表を参照
bump-semver vcs is <clean|dirty|git|jj|worktree|on-default-branch>
bump-semver vcs diff [-s|--name-status] [-q|--quiet] REV [PATH..] [--excludes PATTERN]...
bump-semver vcs commit -m MSG PATH..
bump-semver vcs commit -m MSG --staged
bump-semver vcs commit --amend [-m MSG] [PATH.. | --staged]
bump-semver vcs fetch [REMOTE]
bump-semver vcs push --branch NAME [--remote REMOTE]   # jj の利用者は --bookmark でも書ける
bump-semver vcs bookmark set NAME [-r REV] [--allow-backwards]
bump-semver vcs promote                                # default branch を今の commit まで進める
bump-semver vcs sync --onto REF                        # 今の branch / workspace を REF に rebase
bump-semver vcs tag push --rev REV NAME [--remote REMOTE] [--allow-move]
bump-semver vcs tag delete NAME [--remote REMOTE]      # 冪等 (rm -f と同じ)
bump-semver vcs get latest-tag [--include-prerelease] [--repository REPO] [--json]
bump-semver vcs get latest-release [--include-prerelease] [--repository REPO] [--json]
bump-semver vcs get <repository|repository-url> [--remote NAME]   # remote の既定値は origin
bump-semver vcs outdated FROM TO[..]                   # 派生ファイルの鮮度チェック (1 ペア)
bump-semver vcs outdated -- FROM TO[..] -- FROM TO[..] [-- ...]   # 複数ペア
bump-semver vcs outdated [--explain] FROM TO[..]       # 診断表示 (常に exit 0)
bump-semver vcs outdated [--strict] FROM TO[..]        # リテラルの FROM が 0 件なら exit 1
```

git と jj の違いを吸収する小さなヘルパー群 ([DR-0020](./docs/decisions/DR-0020-vcs-subcommands.md))。justfile / Taskfile などで、git と jj の分岐を毎回手で書かずに済ませるためにある。`bump-semver` は `vcs:` 入力で既に VCS からの読み出しを扱っているので、その延長として同じバイナリに置いている。

- `vcs get`: 読み取り専用で VCS の値を 1 つ出力する
- `vcs is`: 述語。終了コードが答え
- `vcs diff`: patch を出力する。`-s` / `--name-status` で M/A/D の一覧、`-q` / `--quiet` で差分の有無を終了コードで返す (`git diff --quiet` 相当)
- `vcs commit`: path の指定を基本にした安全側の commit。`--staged` / `--amend` も持つ
- `vcs fetch` / `vcs push`: remote とのやり取り。`--force` は持たず、non-fast-forward は exit 5 で返す
- `vcs bookmark set` / `vcs promote` / `vcs sync`: branch (jj では bookmark) の作成・移動と、default branch への取り込み
- `vcs tag push` / `vcs tag delete`: tag の作成と push を 1 操作で行う / 冪等に削除する。既存 tag の移動は `--allow-move` で明示し、別 rev を指す既存 tag は exit 4 で知らせる
- `vcs get latest-tag` / `vcs get latest-release`: 最新の version を tag 一覧 / GitHub Release から取る。入力の `vcs:latest-tag([REPO])` / `vcs:latest-release([REPO])` でも同じ値を 1 行で取れる
- `vcs outdated`: 派生ファイル (翻訳、生成物など) が正本より古くなっていないかを調べる

**`vcs get <key>`** — 値を stdout に出力する:

| key | 出力 |
|---|---|
| `root` | リポジトリルートの絶対パス |
| `backend` | `git` または `jj` (colocated 構成では jj) |
| `current-branch` | 一意に決まる現在の branch (git) / bookmark (jj)。DETACHED HEAD、head に bookmark が無い、または同じ head に bookmark が複数ある場合は exit 4 |
| `commit-id` | `--rev REV` の 40 桁の git commit SHA。`--rev` を省略すると最新の確定した commit (git は `HEAD`、jj は `@` の祖先のうち working copy でない最も近いもの)。bookmark / tag / change id / SHA / `HEAD~3` など backend の rev 表記を受け付け、`origin/main` と `main@origin` は相互に読み替える |
| `worktree-name` | linked worktree (git) / 2 つ目以降の workspace (jj) の名前。main worktree / default workspace では空行 |
| `default-branch` | default branch の名前 (`main` / `master` / `trunk` など)。`refs/remotes/origin/HEAD` があればそこから、無ければ local を調べて決める |
| `default-branch-path` | default branch を checkout している worktree (git) / workspace (jj) の絶対パス。該当が無ければ exit 4。複数あり、default branch と同じ名前の workspace で決められない場合は exit 5 |

`latest-tag` / `latest-release` / `repository` / `repository-url` は後述する。

**`vcs is <pred>`** — 終了コードが答え (0 = 真、1 = 偽、stderr には何も出さない):

| 述語 | 意味 |
|---|---|
| `clean` | commit が必要な変更が無い。**git**: `git diff --quiet` かつ `git diff --cached --quiet` (untracked は無視)。**jj**: `@` が空 (template の `empty`)。jj は読み取り時に snapshot を取るので、新規ファイルも dirty になる。git との違いは意図したもの |
| `dirty` | `clean` の否定 |
| `git` / `jj` | 自動判定 (または `--vcs` で強制) した backend が一致する |
| `worktree` | cwd が linked worktree (git) / 2 つ目以降の workspace (jj)。main worktree / default workspace では偽 |
| `on-default-branch` | 現在の branch / bookmark が default branch と一致する。現在の branch が決まらない (DETACHED HEAD、bookmark が無い) 場合は偽 |

**`vcs diff REV [PATH..]`** — `REV` と working copy の patch を stdout に出力する。git は `git diff REV [-- PATH..]`、jj は `jj diff --from REV --to @ [-- PATH..]` を実行する。どちらも REV と working copy (commit していない変更を含む) を比べる。

`-s` / `--name-status` を付けると、1 ファイル 1 行の `<CODE>\t<path>` 形式 (M/A/D = 変更 / 追加 / 削除) を出力する。git はそのままの出力、jj は `--summary` の出力 (空白区切り) をタブ区切りに揃え、backend によらず同じ形式にする。

`vcs diff` の `-q` / `--quiet` は、global な「stdout を出さない」に加えて `git diff --quiet` と同じく差分の有無を終了コードで返す: **exit 0 = 差分なし、exit 1 = 差分あり**。stdout は空で、stderr は `-qq` でない限り出る。`-s -q` を併用すると `-q` が優先される (stdout は空、終了コードは差分の有無)。「REV から何か変わったか」をスクリプトで判定するのに使える。他の vcs サブコマンドの `-q` は stdout を出さないだけで、差分の有無の意味は持たない。

PATH の扱い: 存在しない `PATH` は黙って無視する。指定した `PATH` が全部無視された場合は stdout が空で exit 0 になり、`git diff REV --` のように全ファイルの差分へ広げることはしない (`-q` の時も exit 0 = 差分なし)。`REV` にはあるが working copy で削除したファイルを `PATH` に明示した場合、その削除は表示されない (`PATH` を指定しない全体の差分では表示される)。`PATH` にはリテラルの path のほか `glob:<pattern>` と `file:<path>` (後述) を書ける。

`--excludes PATTERN` で差分から除外する path を指定できる (複数回指定可。リテラル / `glob:` / `file:` を受け付ける)。`--excludes` を使う時は `PATH` を 1 つ以上指定する (`PATH` 無しで全体から除外する形は受け付けず、exit 2)。フラグは `--` より前に置く。`--` より後ろはフラグに見える語も含めてすべて `PATH` として扱われ、`-` で始まる `PATH` には stderr に警告が出る。

終了コード (全体は後述): `0` 成功 / 述語が真 (`vcs diff -q` の差分なしを含む); `1` 述語が偽 (`vcs is`、`vcs diff -q` の差分あり、`vcs outdated` の stale など); `2` usage エラー; `3` VCS の実行エラー (リポではない、REV を解決できない、を含む); `4` 曖昧または整合性違反; `5` non-fast-forward (`vcs push` / `vcs promote` / `vcs bookmark set`) と `vcs get default-branch-path` の候補が決められない場合。

```bash
bump-semver vcs get backend                  # git
bump-semver vcs get root                     # /path/to/repo
bump-semver vcs get current-branch           # main
bump-semver vcs get default-branch           # main
ROOT=$(bump-semver vcs get root) || exit

bump-semver vcs is clean && bump-semver patch VERSION --write
if bump-semver vcs is git; then ... fi
bump-semver vcs is dirty || echo "コミットすべき変更なし"
bump-semver vcs is on-default-branch && bump-semver vcs push --branch main

bump-semver vcs diff HEAD~1                   # 直前の commit からの全差分
bump-semver vcs diff main@origin VERSION      # remote の main と比べた VERSION の差分
bump-semver vcs diff HEAD~1 src lib           # ディレクトリを絞った差分
bump-semver vcs diff -s HEAD~1                # M/A/D のファイル一覧 (git --name-status 形式)
# exit 0 なら VERSION に差分なし
bump-semver vcs diff -q HEAD~1 -- VERSION && echo "VERSION 変更なし"
bump-semver vcs diff -q HEAD~1 src/ --excludes 'glob:src/**/*_test.go'
```

**`vcs commit`** — 安全側に倒した 3 モードの commit:

| モード | 動作 |
|---|---|
| `-m MSG PATH..` | 指定した path を stage して commit する。削除した tracked file は削除として commit される。どこにも存在しない path は VCS エラー (exit 3)。変更が何も無ければ commit せず exit 0 (冪等)。`--allow-nonexistent-path` を付けると、存在しない path を黙って外す (tracked file を削除した path も外すので、削除を commit したい時は付けない) |
| `-m MSG --staged` | stage 済み / dirty な変更をまとめて commit する。**git**: index を commit。**jj**: `@` 全体を commit (jj は自動で stage する)。内容が無ければ exit 0 (冪等) |
| `--amend [-m MSG] [PATH.. \| --staged]` | 新しい commit を作らず、直前の commit に取り込む。上の 2 モードと同じく `PATH..` / `--staged` を受け付ける (詳細は表の下) |

`--amend` の詳細:

- 素の `--amend` は `--staged` と同じ範囲を取り込む。**git**: stage 済みの index を `HEAD` に取り込む (stage していない変更は含まない)。**jj**: `@` の snapshot 全体を `@-` に取り込む (jj は自動で stage するので全変更が対象)
- `--amend --staged` は素の `--amend` と同じ
- `--amend PATH..` は指定した path だけを取り込む。path モードと同じく、変更が無ければ何もしない
- 素の `--amend` は変更が無くてもメッセージだけの amend として実行できる
- `-m` があれば直前のメッセージを書き換え、無ければそのまま残す
- 相当するコマンド: git は `git add -A -- PATHS; git commit --amend [-m\|--no-edit] -- PATHS`、jj は `jj squash --from @ --into @- [-m MSG \| -u] [-- PATHS]`

**`-a` / `--all` は意図して持たない**。jj は working copy の変更をすべて自動で stage するので、stage していない変更まで巻き込む `-a` は事故を招きやすい。`--staged` (全変更を commit) か `PATH..` を明示する。`-a` を渡すと exit 2 で、`--staged` / `PATH..` を案内するメッセージを返す。

複数の version file の候補を並べて「存在するものだけ commit し、無いものは飛ばす」には `--allow-nonexistent-path` を使う:

```bash
# version 関連のファイルを、あれば commit し、無ければ飛ばす (プロジェクトに依存しない書き方)
bump-semver vcs commit --allow-nonexistent-path -m "bump version" VERSION Cargo.toml package.json pyproject.toml
```

`vcs commit` の終了コード: `0` 成功、または変更が無く何もしなかった; `2` usage エラー (`-m` が無い、`-a` の拒否、`--staged` と `PATH` の併用、モードの指定が無い); `3` VCS の実行エラー (リポではない、存在しない path、commit の失敗)。

```bash
bump-semver vcs commit -m "bump 1.2.3" VERSION         # VERSION だけを commit (無ければエラー)
bump-semver vcs commit --staged -m "release: 1.2.3"     # stage 済みの変更をまとめて commit
bump-semver vcs commit --amend                          # 直前の commit に取り込む (git: index、jj: @)、メッセージは維持
bump-semver vcs commit --amend -m "release: 1.2.3 (final)"  # 直前の commit のメッセージを書き換える
bump-semver vcs commit --amend VERSION                  # VERSION だけを直前の commit に取り込む
bump-semver vcs commit --amend --staged -m "fixup"      # stage 済みの変更をまとめて直前の commit に取り込む
```

**`vcs fetch [REMOTE]`** — 指定した remote (省略時は `origin`) から refs を取得する。

- **git**: `git fetch <remote>`
- **jj**: `jj git fetch --remote <remote>`

`REMOTE` は位置引数か `--remote NAME` のどちらかで渡す。両方を同時に指定すると、どちらが優先されるかで迷わないよう usage エラーにする。refspec の指定 / prune / tag の制御は意図してラップしていない (必要なら素の `git fetch ...` / `jj git fetch ...` を直接使う。`--prune` などを渡すと未知のフラグとして exit 2)。

**`vcs push --branch NAME [--remote REMOTE] [--jj-bookmark-auto-advance]`** — `NAME` を `REMOTE` (省略時は `origin`) に push する。正式なフラグは `--branch` で、jj の利用者は jj の用語どおり `--bookmark` とも書ける。2 つは同じ指定なので、両方を同時に渡すと usage エラー。

| 観点 | 動作 |
|---|---|
| 実行 | **git**: `git push <remote> <name>:<name>` (refspec を明示し、`push.default` の設定に左右されない)。**jj**: `jj git push --bookmark <name> --remote <remote>` の後に `jj git export` を実行し、colocated 構成の `.git` の ref を揃える |
| `jj git export` の失敗 | 1 回だけ再試行する (一時的な packed-refs の lock や HEAD の競合はこれで解消する)。再試行でも失敗したら exit 3 で、該当する [jj-vcs/jj の issue](https://github.com/jj-vcs/jj/issues) (`#493` ref 階層の衝突、`#6098` HEAD の競合、`#6203` packed-refs) を示して復旧方法を案内する |
| NAME は必須 | 現在の branch / bookmark から推測しない。どの ref を push したのか分からなくなる事故を防ぐ |
| 冪等 | remote が既に最新なら exit 0。git / jj が出す `Everything up-to-date` / `Nothing changed` の行はそのまま stderr に流すので、何も起きなかったことを確認できる |
| non-fast-forward | remote が拒否したら **exit 5**。git / jj の stderr をそのまま流し、独自の補足は付けない。復旧は利用者が行う (`fetch` して統合する。remote の履歴を本当に書き換えるなら素の `git push --force-with-lease` を直接使う) |
| `--force` / `--tags` | 持たない (`--force` を渡すと exit 2)。force push は remote の履歴の書き換えで、SemVer のヘルパーが受け持つ範囲の外。tag の push は `vcs tag push` を使う |
| `--jj-bookmark-auto-advance` | **jj 専用の opt-in**。push の前に bookmark を公開すべき commit まで進める (詳細は表の下)。git リポで指定しても何もしない |

`--jj-bookmark-auto-advance` の詳細 (jj 0.39 以上が必要):

- 移動先は、`@` が clean (空の working copy) なら `@-`、dirty (空でない。通常は describe 済み) なら `@`。clean で bookmark が既に `@` にある場合は動かさず、そのまま push する
- 移動先の commit に description が無い場合は exit 3 で止まる (jj がその commit の push を拒否するため)。`jj describe` してから再実行する
- 移動自体は `jj bookmark advance` に任せ、前に進める方向にだけ動かす。bookmark が `ancestors(@)` に無い (横や後ろへの移動になる) 場合は exit 3 で止まり、bookmark は動かさない
- bookmark が存在しない場合は移動せず、通常の push に進む
- jj では bookmark を確定した commit (`@-`) に置き、`@` は作業中の working copy として扱うのが慣習。bump のたびに `jj bookmark move` を手で打つ手間を省くためのフラグ

```bash
bump-semver vcs fetch                      # origin を fetch
bump-semver vcs fetch upstream             # 特定の remote を fetch

bump-semver vcs push --branch main         # main を origin へ
bump-semver vcs push --branch main --remote upstream

# よく使うリリース前の確認 (Taskfile での例):
bump-semver vcs is clean \
  && bump-semver vcs fetch \
  && bump-semver vcs push --branch main

# jj: bookmark を自動で進めてから push (手で `jj bookmark move` しなくてよい)
bump-semver vcs push --branch main --jj-bookmark-auto-advance
```

`vcs push` の終了コード: `0` 成功 / 何もしなかった; `2` usage エラー (`--branch` / `--bookmark` が無い、または両方指定、`--force` の指定、位置引数、未知のフラグ、`-` で始まる・空白を含む・`refs/` で始まる branch 名); `3` VCS の実行エラー (unknown remote、ネットワーク、再試行しても解消しない `jj git export` の失敗、`--jj-bookmark-auto-advance` が移動を拒否した); `5` non-fast-forward (復旧方法は git / jj の stderr を参照)。

**`vcs bookmark set NAME [-r/--rev REV] [--allow-backwards]`** — branch (git) / bookmark (jj) を作成または移動する。`REV` を省略すると git は `HEAD`、jj は `@`。

- `NAME` が無ければ `REV` に作成する。既に `REV` にあれば何もしない (冪等)
- `NAME` が `REV` の祖先にあれば fast-forward で進める。それ以外 (後ろや横への移動) は exit 5 で、`--allow-backwards` を付けた時だけ無条件に移動する
- **git**: `git merge-base --is-ancestor` で確認してから `git update-ref refs/heads/<NAME> <SHA>` を実行する。別の worktree で `NAME` を checkout していても動く (その worktree では pull / reset するまで "branch is ahead" と表示される)
- **jj**: `jj bookmark set <NAME> -r <REV>` を実行する (`--allow-backwards` は同名のフラグとして渡す)
- `origin/main` と `main@origin` は backend に合わせて読み替える

終了コード: `0` 成功 (既に `REV` にある場合を含む); `2` usage エラー (`NAME` が無い・形式が不正、`--rev` の値が空); `3` VCS の実行エラー (REV を解決できない、ref の書き込みの競合、リポではない); `5` non-fast-forward。

**`vcs promote`** — default branch (jj では bookmark) を、今作業している commit まで進める。push はしないので、共有するには続けて `vcs push --branch <default>` を実行する。

- 前に進める方向にだけ動かす。default branch に今の commit が含まない commit がある場合は exit 5。先に `vcs sync --onto <default>` で取り込む
- **git**: 祖先かを確認してから `git update-ref refs/heads/<default> <今の commit の SHA>` を実行する。main worktree で default branch を checkout していても動く (main worktree では pull / reset するまで "branch is ahead" と表示される)
- **jj**: `jj bookmark set <default> -r @-` を実行する

終了コード: `0` 成功 (既に今の commit にある場合を含む); `2` usage エラー (位置引数); `3` VCS の実行エラー、またはリポではない; `5` non-fast-forward。

**`vcs sync --onto REF`** — 現在の branch / workspace を `REF` の上に rebase する。副作用を予測しやすくするため、`--onto` は必須で、default branch を自動では選ばない。

- **git**: 現在の branch で `git rebase <REF>`
- **jj**: workspace 全体に対して `jj rebase -d <REF>`
- conflict は exit 3 で返す。解消は git / jj の通常の手順で行う

終了コード: `0` 成功; `2` usage エラー (`--onto` の値が空、位置引数); `3` VCS の実行エラー (conflict、未知の ref、リポではない)。

```bash
bump-semver vcs bookmark set my-feature                # 今の commit (git: HEAD、jj: @) に作成・移動
bump-semver vcs bookmark set my-feature -r HEAD~1 --allow-backwards

# linked worktree での作業を default branch に反映して push する
bump-semver vcs sync --onto origin/main \
  && bump-semver vcs promote \
  && bump-semver vcs push --branch main
```

**`vcs tag push --rev REV NAME [--remote REMOTE] [--allow-move]`** — tag `NAME` を `REV` に作成 (または移動) し、`REMOTE` (省略時は `origin`) に push するまでを 1 つの操作として行う。成功して戻った時点で、remote 上の tag が `REV` を指していることを保証する。local の tag は手段であって目的ではないので、remote に push されない local tag を残さない。

| 観点 | 動作 |
|---|---|
| 実行 | **git**: `git tag NAME REV` (`--allow-move` の時は `git tag -f`) の後に `git push origin refs/tags/NAME` (`--allow-move` の時だけ `--force`)。**jj**: `jj tag set NAME -r REV` (移動する時は `--allow-move`) → `jj git export` → git で push する。jj (0.41 時点) には tag を個別に push する手段が無いため |
| 同じ rev への再 push | local の tag が既に `REV` を指していれば、local の作成は飛ばして push だけ行う。前回、local の作成後に push が失敗した状態から回復できる。remote も同じなら何も起きない |
| 別の rev (フラグなし) | **exit 4** で、副作用なし (local の移動も push もしない)。一般の VCS エラー (`3`) と分けてあるので、呼び出し側で整合性違反を区別できる |
| 別の rev (`--allow-move`) | local を移動し、remote に force-push する。tag の ref には remote-tracking ref が無く、`--force-with-lease` にしても安全性は変わらないので `--force` を使う。`--allow-move` の明示と、事前の別 rev の検出で守っている |
| 不正な REV | 解決に失敗した時点で **exit 3** (副作用の前)。tag のずれ (4) とも、git / jj の失敗 (3、git / jj の stderr 付き) とも区別できる |
| `--force` / `--tags` / `--all` | 持たない。`--force` では同じ rev の再 push と別 rev への書き換えを区別できないので、移動は `--allow-move` で明示する。一括操作は扱わない |

**`vcs tag delete NAME [--remote REMOTE]`** — local と remote の両方から tag を削除する。`rm -f` と同じく冪等で、どちらか一方または両方に tag が無くても exit 0。

- **git**: `git rev-parse -q --verify refs/tags/NAME` で local に tag があるかを確かめてから削除する (素の `git tag -d NAME` は tag が無いと失敗するため)。続けて `git push origin :refs/tags/NAME` を実行する (remote に無い tag の削除も git は exit 0 を返す)
- **jj**: `jj tag delete NAME` (tag が無くても exit 0) → `jj git export` → 同じく `git push origin :refs/tags/NAME`
- remote 側の本当の失敗 (unknown remote、ネットワーク断) は exit 3。この時、local の tag は既に消えていることがある。「remote は正常で、古い local の tag を片付けたい」という典型的な使い方を優先し、remote の成功を確かめてから local を消す方式は取っていない
- `--allow-missing` は持たない (もともと冪等なので不要)

```bash
# HEAD を v1.2.3 として tag し、origin に push
bump-semver vcs tag push --rev HEAD v1.2.3
# v1.2.3 を 1 commit 前に移動する (force-push)
bump-semver vcs tag push --rev HEAD~1 v1.2.3 --allow-move
# main を tag し、origin 以外の remote に push
bump-semver vcs tag push --rev main v1.2.3 --remote upstream
# local と origin から削除 (冪等)
bump-semver vcs tag delete v0.9.0
```

`vcs tag push` の終了コード: `0` 成功 (同じ rev への再 push を含む); `2` usage エラー (`NAME` / `--rev` が無い、`NAME` の形式が不正、`--force` の指定、余分な位置引数); `3` VCS の実行エラー (不正な REV、unknown remote、ネットワーク); `4` 整合性違反 (`--allow-move` 無しで、既存の tag が別の rev を指している)。`vcs tag delete` は `0` 成功、または既に無い; `2` usage エラー; `3` VCS の実行エラー。

**`vcs get latest-tag [--include-prerelease] [--repository REPO] [--json]`** および **`vcs get latest-release [--include-prerelease] [--repository REPO] [--json]`** ([DR-0032](./docs/decisions/DR-0032-vcs-get-latest-by-source-verb.md)) — SemVer として最大の tag / GitHub Release を出力する。tag の一覧から探すか、GitHub Release から探すかを key の名前で分けている。同じ値は入力の `vcs:latest-tag([REPO])` / `vcs:latest-release([REPO])` でも取れる (オプションを持たない簡易形、[vcs: 入力](#vcs-入力) 参照)。

| フラグ | 既定 | 意味 |
|---|---|---|
| `--repository REPO` | cwd のリポ | 対象とする外部のリポ: `owner/repo` (GitHub の短縮形、`https://github.com/...` に展開する)、または HTTPS / SSH の URL。`latest-tag` は `git ls-remote --tags` (gh は不要)、`latest-release` は `gh release list -R` (gh が必要) を使う |
| `--include-prerelease` | 除外 | pre-release の tag (`v1.2.3-rc.1` など) も対象にする |
| `--json` | SemVer のみ | `get --json` と同じ 12 フィールドの JSON (`{"name":..., "version":..., "semver":..., "major":..., ...}`)。`.version` は tag の文字列そのまま、`.semver` は prefix を除いた SemVer、`.name` は `pkf-tasks@0.0.13` のような monorepo 形式の tag から取り出した prefix |

```bash
bump-semver vcs get latest-tag                       # cwd: 1.2.3 (SemVer のみ)
bump-semver vcs get latest-tag --json | jq -r .version  # tag の文字列そのまま (例 v1.2.3)
bump-semver vcs get latest-tag --include-prerelease  # v1.2.3-rc.1 も対象
# 外部のリポ (git ls-remote --tags)
bump-semver vcs get latest-tag --repository kawaz/pkf-tasks
bump-semver vcs get latest-release                   # cwd のリポ: 最大の GitHub Release (gh が必要)
# 外部のリポの GitHub Release を JSON で
bump-semver vcs get latest-release --repository kawaz/bump-semver --json

# 入力として使う 1 行の形:
bump-semver compare gt VERSION 'vcs:latest-tag()'    # 最新の tag より上がっているか
bump-semver get 'vcs:latest-release(kawaz/pkf-tasks)' # 外部のリポの最新 Release
```

終了コード: `0` 成功; `2` usage エラー (余分な位置引数); `3` VCS / gh の実行エラー、`latest-release` で `gh` が無い、または SemVer として読める tag / Release が 1 つも無い。

`--vcs jj|git|auto` もここで使える。colocated 構成で git 側を見たい場合は `bump-semver vcs get backend --vcs git` (または `vcs is git --vcs git`) のように強制できる。

**`vcs get repository [--remote NAME]`** および **`vcs get repository-url [--remote NAME]`** ([DR-0041](./docs/decisions/DR-0041-vcs-get-repository.md)) — remote から導いたリポジトリの識別子。`basename $(git remote get-url origin) .git` のような処理 (と jj / linked worktree / named workspace ごとの分岐) を自前で書かずに済む。`repository` は `owner/repo` 形式 (GitHub の標準的な形。GitLab の subgroup はすべての階層を残す: `group/sub/repo`)、`repository-url` は同じ remote を `https://host/owner/repo` に正規化したもので、ブラウザで開く時やリリースノートに埋め込む時に使える。`vcs get repository` の出力は `vcs get latest-tag --repository <R>` がそのまま受け取れる形なので、整形せずに組み合わせられる。

| 観点 | 動作 |
|---|---|
| remote の選択 | `--remote NAME` で明示する。指定が無い時: `origin` があればそれを使う。`origin` が無く remote が 1 つだけならそれを使う。`origin` が無く remote が 0 個または 2 個以上なら曖昧 (exit 4) |
| URL の正規化 | scp 形式 (`git@host:path`)、`ssh://`、`git://`、`http(s)://` を受け付ける。user info を除き、scheme を `https` にし、host の port は残し (標準でない port の self-hosted forge でも壊れない)、末尾の `.git` / `/` を除く |
| local の remote | local の filesystem の path (`/path/to/repo`、`file://...`) を指す remote には owner/repo を導ける forge の host が無いので exit 3。生の値が欲しい場合は `git remote get-url <name>` を使うよう案内する |

```bash
bump-semver vcs get repository                        # kawaz/bump-semver
bump-semver vcs get repository-url                    # https://github.com/kawaz/bump-semver
bump-semver vcs get repository --remote upstream      # origin 以外の remote の owner/repo
# latest-tag の外部リポ指定と組み合わせる
bump-semver vcs get latest-tag --repository "$(bump-semver vcs get repository --remote upstream)"
```

終了コード: `0` 成功; `2` usage エラー (`--remote` を他の key と併用、`--remote` の値が空); `3` VCS の実行エラー、明示した `--remote` を解決できない、または local の filesystem を指す remote URL; `4` remote を選べない (`origin` が無く、候補が 0 個または 2 個以上)。

**`vcs outdated FROM TO[..]`** (仕様 [glob-backref v0.1.0](./docs/specs/glob-backref-v0.1.0.md)) — 述語: 派生ファイル `TO` が正本 `FROM` と同じかそれより新しいかを、committer の時刻で比べる。古ければ (stale) exit 1。`glob:` を拡張したパターンを使える: FROM 側の可変部分 (`*` / `**` / `{a,b,c}` / `[abc]`) を登場順にキャプチャし、TO 側で `$N` / `${N}` として参照できる。`?` は使えず、pattern syntax error (exit 2) になる。`--explain` で `(source → derived)` の全展開と鮮度を表示する (診断用で、stale でも exit 0)。`--strict` を付けると、リテラルの FROM が 1 つもマッチしない時に exit 1 になる (付けなければ警告だけで exit 0)。

| 観点 | 動作 |
|---|---|
| FROM の形 | リテラルの path (`README.md`) または `glob:<pattern>` (複数の正本)。キャプチャは正本ごと |
| TO の形 | 1 ペアに複数書ける。`$N` / `{}` を含むリテラルの path、または `glob:` で始まるパターン。FROM 自身は、自分の派生ファイルの集合から自動で除く |
| TO の展開 | `{a,b,c}` はすべて展開し、どれかが無ければ missing。`glob:` で始まる TO では `*` / `**` / `[]` でファイルを探し、見つからなければ無視する。`glob:` で始まらない TO は、キャプチャを埋めた後のリテラルの path として扱う |
| ペアの区切り | ペアの間は `--`。1 ペアなら `--` は省略できる。2 ペア以上では各ペアの前に `--` が必要 |
| backref の番号 | `*` / `**` / `{}` / `[]` がそれぞれ登場順に `$N` の番号を 1 つ使う。`$0` / `${0}` はマッチした path 全体。10 以上は `${N}` と書く (`$10` は曖昧なのでエラー)。範囲外の N は空文字 |
| 鮮度の判定 | `derived_ts < source_ts` なら stale。commit されていない派生ファイルは untracked (stale と同じく exit 1) |
| `**` の 0 階層 | `**` は 0 階層にもマッチし、その時の `$N` は `.`。`${1}/foo` は `foo` として扱われ、`/foo` (絶対 path) にはならない |
| `glob:` の TO とキャプチャ | `glob:` で始まる TO では、キャプチャした値に含まれる glob のメタ文字を文字クラスで囲み (`a*b` → `a[*]b`)、リテラルとして扱う。テンプレート自身の `*` / `**` / `{}` / `[]` は glob として働く |
| `--explain` | `source → derived [status]` の行を出力する。status は `fresh: derived ts >= source ts` / `stale: derived N commit(s) behind source` / `missing, will fail` / `untracked: derived has no commit ts` |
| `--strict` | リテラルの FROM が 0 件なら exit 1 (リリース前の確認で typo を検出する用途)。付けなければ警告を出して exit 0 |
| シェルのエスケープ | `$N` / `{}` はシェルの特殊文字なので、FROM / TO は **必ず single quote で囲む** (bump-semver 側ではエスケープを解釈しない) |

```bash
# TypeScript の src/ → コンパイル先の lib/ ($1 = ** の部分、$2 = * の部分)
bump-semver vcs outdated 'glob:src/**/*.ts' 'lib/$1/$2.js'

# 翻訳 (1 つの正本に対し、必須の派生ファイルが複数)
bump-semver vcs outdated README.md 'README-{ja,en}.md'

# コード生成 (proto/ → generated/、深い path をそのまま保つ)
bump-semver vcs outdated 'glob:proto/**/*.proto' 'generated/$1/$2.pb.go'

# 3 ペアを 1 コマンドで
bump-semver vcs outdated \
  -- 'glob:src/**/*.ts'       'lib/$1/$2.js' \
  -- README.md                 'README-{ja,en}.md' \
  -- 'glob:proto/**/*.proto'   'generated/$1/$2.pb.go'

# 診断: 全展開と派生ファイルごとの鮮度
bump-semver vcs outdated --explain 'glob:src/**/*.ts' 'lib/$1/$2.js'
# →
# src/foo.ts      →  lib/foo.js      [fresh: derived ts >= source ts]
# src/sub/bar.ts  →  lib/sub/bar.js  [missing, will fail]

# リリース前の確認: リテラルの FROM の typo (例 `README-ja.MD`) を exit 1 で検出
bump-semver vcs outdated --strict README.md 'README-{ja,en}.md'
```

`vcs outdated` の終了コード: `0` すべての派生ファイルが fresh (`--explain` では status によらず 0。引数なしの `vcs outdated` は help を表示して 0); `1` stale / missing / untracked の派生ファイルが 1 つ以上ある、または `--strict` でリテラルの FROM が 0 件; `2` usage エラー (ペアの形式が不正、`$10` (曖昧)、backref の形式が不正、使えないパターン構文 `?` / `{}` の入れ子 / `[^...]`); `3` VCS の実行エラー (リポの外など)。`*` / `{` / `}` / `,` / `[` / `]` / `?` / `~` を文字として含むファイル名は対象外で、正しく扱えないことがある。

### フラグ

| フラグ | 説明 |
|---|---|
| `-C`, `--cwd PATH`     | 実行前に `PATH` へ移動する (global。サブコマンドやアクションの前後どこに置いてもよい) |
| `--pre PRE`            | pre-release の識別子を設定する (例 `--pre rc.0`) |
| `--no-pre`             | pre-release を削除する |
| `--build-metadata META`| build metadata を設定する (例 `--build-metadata sha.abc`) |
| `--no-build-metadata`  | build metadata を削除する |
| `--write`              | bump の結果を各 FILE 入力に書き戻す (`major` / `minor` / `patch` / `pre` のみ) |
| `--vcs jj\|git\|auto`  | `vcs:` 入力と `vcs` サブコマンドの backend を強制する (既定 `auto`) |
| `--define-rule PATTERN` | `PATTERN` (絶対 / 相対 path、basename、`glob:<pattern>`) にマッチする入力ファイル用の独自の抽出ルールを始める。[カスタムルール](#カスタムルール---define-rule) 参照 |
| `--format FMT`         | ルールの本体: 入力ファイルの形式 `text\|json\|yaml\|toml\|xml` |
| `--version-path DOTPATH` | ルールの本体: `json\|yaml\|toml\|xml` での version の位置 (例 `$.version`) |
| `--version-regex REGEX` | ルールの本体: version を取り出す regex (第 1 capture group を使う。ファイル中でちょうど 1 回マッチする必要がある) |
| `--name-path DOTPATH`  | ルールの本体: パッケージ名の位置 (任意) |
| `--name-regex REGEX`   | ルールの本体: パッケージ名を取り出す regex (任意) |
| `--glob-dotfile`       | `glob:` で dotfile を含める (`=true` / `=false` の指定が必須) |
| `--glob-gitignored`    | `glob:` で `.gitignore` に従う (`=true` / `=false` の指定が必須、既定 true) |
| `--glob-ignorecase`    | `glob:` で大文字小文字を区別しない (値なしで true) |
| `--no-hint`            | `hint:` 行をすべて出さない |
| `-q`, `--quiet`        | stdout と `hint:` 行を出さない。`get` の値は出す。`vcs diff` では差分の有無を終了コードで返す |
| `--quiet-all`          | stdout / hint / エラー出力をすべて出さない (`-qq` と同じ)。`get` の値は出す。デバッグ時は注意 |
| `--json`               | `get` / `major` / `minor` / `patch` / `pre` / `--version` / `vcs get latest-tag` / `vcs get latest-release` の出力を JSON にする (`compare` では使えない) |
| `--version`, `-V`      | バイナリのバージョン |
| `--help`, `-h`         | 短いヘルプ (1 画面) |
| `--help-full`          | 完全なリファレンス (対応ファイル形式、全 Examples、終了コードなど) |
| `<コマンド> --help`    | コマンドごとの詳細 (`bump-semver patch --help` / `compare --help` / `vcs get --help` など) |

同時に指定できない組み合わせ: `--pre` と `--no-pre`、`--build-metadata` と `--no-build-metadata`。`get` と `compare` は `--write` / `--pre` / `--build-metadata` を受け付けない (`get` で pre-release / build metadata を取り除いて出力するには `--no-pre` / `--no-build-metadata` を使う)。

`-q` / `-qq` / `--no-hint` は同時に指定してもエラーにならない: `-qq` は `-q` を、`-q` は `--no-hint` を含む。`compare` はもともと stdout に何も出さないので、`-q` の stdout を消す部分は効果が無い。`get` は値そのものが成果物なので、`-q` / `-qq` でも値を出す (`ref=$(bump-semver get FILE -qq 2>/dev/null)` で空文字を受け取らないため)。`-q` は hint を、`-qq` はさらにエラー出力を消す。

`bump-semver` は通常の stdout に加えて、状況に応じて stderr に `hint:` 行を出す。すべての hint は `hint:` で始まり、`--no-hint` / `-q` / `-qq` でまとめて消える。hint の一覧:

| Hint | 出る条件 | 出る場面 |
|---|---|---|
| `hint: <path> matched as <glob> fallback. Open issue if explicit support is needed.` | FILE 入力が確度 1 の fallback ルール (`*.json` / `*.yaml` / `*.toml` / `*.nimble` / `*.csproj` など) で解決された。該当ファイルごとに 1 行 | FILE を解決するすべての場面 (`get` / bump 系 / `compare`) |
| `hint: <path> matched as <basename> rule (suffix <suffix> stripped); use --no-hint to suppress` | basename の末尾のバックアップ系の suffix を外して解決した (後述) | 上に同じ |
| `hint: Open issue at https://github.com/kawaz/bump-semver/issues if support is needed.` | FILE が `unsupported file:` のエラーになった時、そのエラー行の直後 | 上に同じ |
| `hint: for a Rust workspace, put [workspace.package] version in the root Cargo.toml and let members inherit via version.workspace = true, then bump only the root file` | `Cargo.toml` を含む入力で `name mismatch:` になった | `get` / bump 系 |
| `hint: <N> file(s) not modified; use --write to update or --no-hint to suppress` | bump 系 (`major` / `minor` / `patch` / `pre`) で FILE 入力があり、`--write` が無い | bump 系のみ。VER だけの bump や `get` / `compare` では出ない |

### 入力 (INPUT)

| 形式 | 解釈 |
|---|---|
| FILE | 対応形式のファイルの path (basename で自動判定) |
| VER  | semver 文字列をそのまま (`1.2.3` / `v1.2.3` / `1.2.3-rc.1+build.42` など) |
| `-`  | stdin から VER を 1 行読む (1 回だけ使える) |
| `vcs:REV[:FILE]` | jj / git の `<REV>` 時点のファイルの内容から読む (backend は自動判定、[vcs: 入力](#vcs-入力) 参照) |
| `cmd:<shell-command>` | shell コマンドを `bash -c` で実行し、stdout の最初の空でない行を VER として読む (読み取り専用、[cmd: 入力](#cmd-入力) 参照) |
| `glob:<pattern>` | doublestar の glob でマッチした path の群に展開する ([DR-0024](./docs/decisions/DR-0024-glob-prefix.md))。`get` / bump 系 / `compare` / `vcs diff` / `vcs commit` / `vcs outdated` の path と、`--define-rule` の `PATTERN` で使える |
| `file:<path>` | `<path>` から改行区切りの path の一覧を読む。`#` のコメントと空行は飛ばし、各行はリテラルの path か `glob:` の形 ([DR-0033](./docs/decisions/DR-0033-vcs-excludes-and-file-prefix.md))。`vcs diff` (`PATH` と `--excludes`) と `vcs commit` で使える |

> **最新の tag / Release の取得**: 入力とサブコマンドの両方で取れる。入力の `vcs:latest-tag([REPO])` / `vcs:latest-release([REPO])` は 1 行で書ける簡易形で、stable なものだけを対象にする (`compare gt VERSION 'vcs:latest-tag()'`)。サブコマンドの [`vcs get latest-tag`](#vcs-サブコマンド) / [`vcs get latest-release`](#vcs-サブコマンド) は `--include-prerelease`、`--json` (12 フィールドの JSON)、`--repository REPO` を持つ。

`1.2.3` という名前のローカルファイルを指定したい時は、`./1.2.3` と書けば VER と区別できる (Unix の慣習)。

### サポートする version 形式

```
本体: ((v|ver|version)[._-]?)?\d+[._]\d+[._]\d+   (本体の 2 つの区切りは同じ文字)
pre:  -<id>(.<id>)*                               (SemVer 2.0.0 に準拠)
meta: +<id>(.<id>)*                               (SemVer 2.0.0 に準拠)
```

- prefix の `v` / `ver` / `version` は省略できる。prefix の直後に区切り `.` / `_` / `-` を 1 つ置ける (例 `v1.2.3`、`v-1.2.3`、`version_1_2_3`)。prefix が無い時は先頭に区切りを置けない (`.1.2.3` はエラー)
- 本体の区切りは `.` または `_` のいずれかで、2 か所で同じ文字にする (`1.2_3` はエラー)
- 本体の区切りに `-` は **使えない** (pre-release の `-` と衝突するため)
- pre-release: `rc.0`、`alpha`、`beta.1` など。数字だけの識別子は先頭の 0 を禁止
- build metadata: `build.42`、`sha.5114f85` など。先頭の 0 を許す (SemVer の仕様)

入力にあった prefix と区切り文字は出力でも**保たれる**。

### bump の挙動 (既定で落とす)

bump する時、`--pre` / `--build-metadata` を明示しない限り、既存の pre-release / build metadata は**落とす**。

| 入力 | `patch` | `pre` | `pre --pre alpha` | `pre --no-pre` |
|---|---|---|---|---|
| `1.2.3`            | `1.2.4` | error: pre-release が無い | `1.2.3-alpha` | `1.2.3` (no-op) |
| `1.2.3-rc.0`       | `1.2.4` (落とす) | `1.2.3-rc.1` | `1.2.3-alpha` | `1.2.3` |
| `1.2.3-rc1`        | `1.2.4` | error: not incremental | `1.2.3-alpha` | `1.2.3` |
| `1.2.3+build`      | `1.2.4` (落とす) | error: pre-release が無い | `1.2.3-alpha` | `1.2.3` (no-op) |
| `1.2.3-rc.0+build` | `1.2.4` (両方落とす) | `1.2.3-rc.1` | `1.2.3-alpha` | `1.2.3` |

これは **npm の挙動 (`patch 1.2.3-rc.0` → `1.2.3`、pre-release を外すだけで patch を上げない) とは異なる**。「`patch` は常に patch を上げ、`--pre` / `--build-metadata` を明示しなければ落とす」という 1 つの規則で、挙動の一貫性を優先している。

### `pre` アクションの 3 モード

- **フラグなし (`pre INPUT`)**: 既存の pre-release の末尾の識別子が数字だけ (`rc.N` など) の時だけ counter を進める。それ以外 (`rc1` のように英数字が混ざる、`alpha` など) はエラー
- **`--pre PRE`**: pre-release を PRE で丸ごと上書きする (元の pre-release の有無を問わず、巻き戻りも許す)
- **`--no-pre`**: pre-release を削除する (元から無ければ no-op)

### サポートするファイル形式

判定は path と確度に基づく。各 FILE について確度の高い順にルールを試し、確度の高いルールの path パターンにマッチしても version を取り出せなければ (例: `.metadata.version` を持たない `marketplace.json`) 次のルールへ進む。確度 1 の fallback ルールは `*.json` / `*.yaml` / `*.toml` などの汎用の拡張子を受ける。

| 確度 | パターン | 形式 | version の位置 | name の位置 |
|---|---|---|---|---|
| **3** (path を固定) | `.claude-plugin/marketplace.json` | JSON | `$.metadata.version` | `$.name` |
| **3** | `.claude-plugin/plugin.json` | JSON | `$.version` | `$.name` |
| **3** | `package.json` | JSON | `$.version` | `$.name` |
| **3** | `package-lock.json` (npm 7 以降) | JSON | `$.version`, `$.packages[""].version` | `$.name`, `$.packages[""].name` |
| **3** | `Cargo.toml` | TOML | `[package].version` (試行) → `[workspace.package].version` | `[package].name` (試行) → `[workspace.package].name` |
| **3** | `pyproject.toml` | TOML | `[project].version` (試行) → `[tool.poetry].version` | `[project].name` (試行) → `[tool.poetry].name` |
| **3** | `mojoproject.toml` | TOML | `[workspace].version` | `[workspace].name` |
| **3** | `project.pbxproj` (Xcode) | pbxproj | すべての `MARKETING_VERSION = ...;` (揃えて更新) | — |
| **3** | `Info.plist` (Apple plist) | xml | `<key>CFBundleShortVersionString</key>` | — |
| **3** | `pom.xml` (Maven) | xml-element | `/project/version` | `/project/artifactId` |
| **3** | `moon.mod` (MoonBit) | text + regex | `version = "..."` | `name = "..."` |
| **3** | `moon.mod.json` (MoonBit) | JSON | `$.version` | `$.name` |
| **3** | `VERSION` | text (regex なし) | (ファイルの内容) | — |
| **2** (basename) | 任意のディレクトリの `marketplace.json` | JSON | `$.metadata.version` (試行) | `$.name` |
| **2** | 任意のディレクトリの `plugin.json` | JSON | `$.version` (試行) | `$.name` |
| **2** | `v.mod` (V) | text + regex | `version: '...'` | `name: '...'` |
| **2** | `build.zig.zon` (Zig) | text + regex | `.version = "..."` | — |
| **2** | `mix.exs` (Elixir) | text + regex | `version: "..."` | — |
| **2** | `build.sbt` (Scala) | text + regex | `version := "..."` | — |
| **2** | `build.gradle` (Gradle Groovy) | text + regex | `version = '...'` / `version "..."` | — |
| **2** | `build.gradle.kts` (Gradle Kotlin DSL) | text + regex | `version = "..."` | — |
| **1** (fallback) | `*.json` | JSON | `$.version` | `$.name` |
| **1** (fallback) | `*.yaml` | YAML | `.version` (トップレベル) | `.name` |
| **1** (fallback) | `*.yml` | YAML | `.version` (トップレベル) | `.name` |
| **1** (fallback) | `*.toml` | TOML | `version` (トップレベル) | `name` |
| **1** (fallback) | `*.xcconfig` (Xcode) | text + regex | `MARKETING_VERSION = ...` | — |
| **1** (fallback) | `*.podspec` (CocoaPods) | text + regex | `s.version = '...'` / `spec.version = "..."` | `s.name` / `spec.name` |
| **1** (fallback) | `*.nimble` (Nim) | text + regex | `version = "..."` | — |
| **1** (fallback) | `*.gemspec` (Ruby) | text + regex | `s.version = '...'` / `spec.version = "..."` | `s.name` / `spec.name` |
| **1** (fallback) | `*.cabal` (Haskell) | text + regex | `version: ...` (行頭) | `name: ...` |
| **1** (fallback) | `*.spec` (RPM) | text + regex | `Version: ...` (大文字の V) | `Name: ...` |
| **1** (fallback) | `*.csproj` / `*.fsproj` / `*.vbproj` (.NET MSBuild) | xml-element | `/Project/PropertyGroup/Version` | — |

対応していないファイル (例: `README.md`、`Cargo.lock`) は `unsupported file: <path>` のエラーになる。形式の追加はルール表に 1 行足す (必要なら形式ごとの関数を 1 つ足す) だけで済む構造で、`--pattern` のような regex フラグは持たない。

YAML / TOML の fallback は**トップレベルのキーだけ**を見る。section や入れ子の mapping の中の `version` は意図して対象にしない。`Cargo.toml` / `pyproject.toml` / `mojoproject.toml` には確度 3 のルールが優先して使われ、それぞれの section を見る。複数 document の YAML (`---` 区切り) は最初の document だけを読む。これらの fallback でも fallback の hint が出る (`--no-hint` で消せる)。

`pyproject.toml` のルールは PEP 621 の `[project].version` を先に試し、無ければ Poetry の `[tool.poetry].version` を試す。両方を持つファイルでは、最初にマッチした `[project].version` だけを書き換える。`mojoproject.toml` のルールは `[workspace].version` を直接読み書きする。どちらも TOML の section の中だけを書き換えるので、引用符の種類、前後の section、コメントは保たれる。

`Cargo.toml` のルールも同じく順に試す。単一 crate の `[package].version` を先に試し、`[package]` を持たない workspace のルートでは `[workspace.package].version` (メンバーの crate が `version.workspace = true` で継承する値) を使う。両方を持つメンバー crate では、その crate 自身の `[package].version` が優先される。どちらにマッチしたか (`[package].version` か `[workspace.package].version`) は、不一致やパースエラーの時の診断のラベル (`<file>:<path>`) に表示される。

`text + VersionRegex` のルール ([DR-0030](./docs/decisions/DR-0030-format-regex-to-text-unification.md)) は、version がソースコードの 1 行で書かれる各種のマニフェスト (moon.mod / v.mod / build.zig.zon / mix.exs / build.sbt / build.gradle / build.gradle.kts / xcconfig / podspec / nimble / gemspec / cabal / spec) を扱う。**最初のマッチ 1 つ**だけを読み書きし、引用符の種類と version の行の末尾のコメントは保たれる。

Xcode 用の 2 つのルールは、1 つのファイルの中にある複数の version を揃えて扱う。`project.pbxproj` (Xcode の OpenStep plist 形式) は**すべての `MARKETING_VERSION = ...;` 行**をまとめて読み書きし、値が揃っていなければ `<file>:line:N` のラベル付きで、列を揃えた `version mismatch:` として報告する。`Info.plist` (XML plist) は `<key>CFBundleShortVersionString</key><string>...</string>` の組を読み書きし、DOCTYPE、インデント、属性の順序、他のキーをバイト単位で保つ。Xcode 11 以降の既定の `<string>$(MARKETING_VERSION)</string>` は SemVer として読めないので `invalid version "$(MARKETING_VERSION)"` のエラー (exit 2) になる。実際の値は `project.pbxproj` にあるので、そちらも一緒に渡す。`CFBundleVersion` (build number) は SemVer ではないので扱わない (CI で埋めるのが一般的)。

#### バックアップ系の suffix の fallback

どのルールにも直接マッチしない path は、basename の末尾の**バックアップ系の suffix を 1 段だけ外して**ルール表で再試行する。使ったルールの確度は 1 段下げて扱い (3→2、2→1、1→1)、stderr に `hint:` 行を出すので、どう解決したかが分かる。多段の suffix (`Cargo.toml.bak.20260510`) は**末尾の 1 段だけ**外す (繰り返さない)。

| Suffix | 例 | 解決先 |
|---|---|---|
| `.bak` / `.backup` / `.orig` / `.tmp` / `.old` | `Cargo.toml.bak` | `Cargo.toml` のルール (確度 2) |
| `.YYYYMMDD` (8 桁の数字) | `package.json.20260510` | `package.json` のルール (確度 2) |
| `.YYYYMMDD_HHMMSS` (8 桁 + `_` + 6 桁の数字) | `Chart.yaml.20260510_120000` | `*.yaml` の fallback (確度 1) |
| 末尾の `~` (Emacs / vi など) | `Cargo.toml~` | `Cargo.toml` のルール (確度 2) |

```bash
$ bump-semver get Cargo.toml.bak
hint: Cargo.toml.bak matched as Cargo.toml rule (suffix .bak stripped); use --no-hint to suppress
1.2.3
```

テンプレート系の suffix (`.template` / `.example` / `.sample` / `.dist`) は**意図して外さない**。中身が placeholder であることが多く、本物のマニフェストとして黙って扱うと、`unsupported file:` のエラーより危険なため。テンプレートから読みたい場合は、バックアップ系の suffix を付けてコピーする (`cp Cargo.toml.template Cargo.toml.tmp`)。

suffix の hint も `hint:` で始まり、fallback の hint と同じく `--no-hint` / `-q` / `-qq` で消える。両方が出る場合 (`unknown.json.bak` → `.bak` を外す → `*.json` の fallback) は suffix の hint が先に出る。

`package-lock.json` のルールは npm 7 以降の lockfile (v2 / v3) 用で、`$.version` と `$.packages[""].version` を揃えて読み書きする。依存のエントリ (`$.packages["node_modules/..."]`) は、値がたまたま同じでも書き換えない。`$.packages[""]` を持たない lockfile v1 (npm 5 / 6) はこのルールに合わず、`*.json` の fallback としてトップレベルの `$.version` だけを扱う (fallback の hint が出る)。

### カスタムルール (`--define-rule`)

組み込みの表に無い入力ファイルは、コマンドラインで抽出ルールを定義できる ([DR-0029](./docs/decisions/DR-0029-cli-user-defined-rule-phase1.md))。`--define-rule <PATTERN>` でルールのブロックを始め、続くルール本体のフラグは次の `--define-rule` までそのブロックに属する:

| フラグ | 意味 |
|---|---|
| `--format <FMT>` | `text` / `json` / `yaml` / `toml` / `xml`。`xml` は path の最後の要素を子要素と属性の両方で探す (値が同じなら ok、違えば曖昧) |
| `--version-path <DOTPATH>` | `json` / `yaml` / `toml` / `xml` で必須: version の位置 (例 `$.version`、`.plugin.version`、`.packages[""].version`。xml はルート要素から書く: `project.version`) |
| `--version-regex <PATTERN>` | `text` で必須: version を取り出す regex。第 1 capture group を version として使い (capture group が無いとエラー)、ファイル中でちょうど 1 回マッチする必要がある (0 回、2 回以上はエラー)。`json` / `yaml` / `toml` / `xml` では、`--version-path` で取った値からさらに切り出すために併用できる |
| `--name-path` / `--name-regex` | パッケージ名の抽出 (任意。version 用と同じ形) |

`PATTERN` は絶対 path / 相対 path / basename / `glob:<pattern>`。マッチの強さを点数にし (絶対 5 / 相対 3 / basename 2 / glob 1)、最も具体的なルールを使う。最初の `--define-rule` より**前**に置いたルール本体のフラグは、名前付きのブロックに当たらないすべての入力ファイルへの既定になる。CLI のルールは常に組み込みのルールより優先され、CLI のルールで取り出せなければエラーになる (組み込みのルールに黙って切り替えない)。`get` / `compare` / bump 系 (`--write` を含む) で使える。

```bash
# ツール固有の JSON のフィールドから version を読む
bump-semver get plugin.json --define-rule plugin.json --format json --version-path '$.meta.version'

# 独自の prefix の後ろに version がある text ファイル
bump-semver patch app.conf --write --define-rule app.conf --format text --version-regex 'VERSION=([0-9.]+)'
```

### 複数 INPUT: 整合性検証

複数の INPUT を渡すと、1 つの単位として扱う。すべての INPUT の version は、あらかじめ一致している必要がある。不一致の時の挙動はアクションで異なる ([DR-0023](./docs/decisions/DR-0023-n-arg-extension.md)):

- `get`: exit 1 で、stderr に列を揃えた `version mismatch:` (パッケージ名が違う場合は `name mismatch:`) の一覧を出す (述語が偽という扱いで、すべての入力を対等に扱う)。先頭に `bump-semver: ` は付かない
- bump 系 (`major` / `minor` / `patch` / `pre`): exit 2 で、stderr に `bump-semver: version mismatch:` / `bump-semver: name mismatch:` の一覧を出す (入力が食い違っているので動作を拒否する)

検出したパッケージ名も version と同じく一致を確かめるので、別のプロジェクトのファイルを誤ってまとめて bump する事故を防げる。名前は書き戻さない。

```bash
bump-semver patch package.json package-lock.json --write
bump-semver get   .claude-plugin/plugin.json .claude-plugin/marketplace.json package.json
bump-semver patch 1.2.3 a.json b.json --write   # VER で「今の値」を指定して一致を確かめ、結果を a と b に書き戻す
```

複数 INPUT の `get` は、CI での整合性チェックとして使える (`--write` は要らず、すべての version が一致するかだけを確かめる)。FILE を省略した `vcs:REV` は、他のすべての FILE 引数それぞれについて展開されるので、`get a b vcs:main@origin` は (`a`、`b`、`vcs:main@origin:a`、`vcs:main@origin:b`) の 4 つを比べる。

`--write` で書き戻すのは **FILE 入力だけ**。VER / stdin の入力は、一致の確認に使う参照値。`--write` を指定して FILE 入力が 1 つも無い場合はエラー (`--write requires at least one FILE`)。

### stdin パイプ

stdin がパイプで、**かつ INPUT が FILE 1 つだけの時**、その FILE は名前のヒントとして使い、内容は stdin から読む。パイプが空の場合 (例: CI のランナーが step の stdin に書き手のいない FIFO をつなぐ場合) はディスク上の FILE を読み、`--write` も通常どおり効く。INPUT が複数の時は stdin のパイプを無視する。ファイルを checkout せずに、別のリビジョンの version を読む時に使える:

```bash
jj file show -r v0.1.0 Cargo.toml | bump-semver get Cargo.toml
```

`-` を INPUT に書くと、stdin から VER を 1 行読む (FILE 入力と混ぜられる):

```bash
echo 1.2.3 | bump-semver compare eq Cargo.toml -
```

### 使用例

```bash
bump-semver patch Cargo.toml --write              # bump して書き戻し、新しいバージョンを出力
bump-semver minor package.json                    # メモリ上で bump し、新しいバージョンを出力 (ファイルは変えない)
bump-semver get .claude-plugin/plugin.json        # 現在のバージョン
bump-semver patch 1.2.3                           # 1.2.4 (VER を直接指定)
bump-semver patch v1.2.3                          # v1.2.4 (prefix を保つ)
bump-semver minor version_1_2_3                   # version_1_3_0 (prefix と区切り文字を保つ)
bump-semver pre 1.2.3-rc.0                        # 1.2.3-rc.1 (counter を進める)
bump-semver pre 1.2.3 --pre rc.0                  # 1.2.3-rc.0 (上書き)
bump-semver patch 1.2.3-rc.0 --pre rc.0           # 1.2.4-rc.0 (bump して pre-release を付け直す)
bump-semver patch 1.2.3-rc.0 --no-pre             # 1.2.4 (pre-release を落として bump)
bump-semver compare lt 1.2.3-rc.1 1.2.3           # exit 0 (rc < 確定版)
bump-semver compare eq .claude-plugin/plugin.json .claude-plugin/marketplace.json package.json   # 3 ファイルの整合性チェック
bump-semver get   Cargo.toml --json               # jq に渡す JSON
bump-semver patch Cargo.toml --json               # bump 後のバージョンを要素に分解
bump-semver compare gt Cargo.toml 'vcs:latest-tag()'  # 最新の tag より上がっているか (入力で 1 行)
LATEST=$(bump-semver vcs get latest-tag); bump-semver compare gt Cargo.toml "$LATEST"  # 同じことを変数に取ってから比較
bump-semver compare lt Cargo.toml vcs:origin/main      # remote の main より古いか (pull が必要か)
```

### JSON 出力 (`--json`)

`get` と bump 系 (`major` / `minor` / `patch` / `pre`) は `--json` を受け付ける。`bump-semver --version --json` と `vcs get latest-tag` / `vcs get latest-release` の `--json` も同じ形式。出力は末尾に改行の付いた 1 行の JSON で、そのまま `jq` に渡せる。`compare` は終了コードが答えなので `--json` を受け付けない。

```bash
bump-semver get Cargo.toml --json
# {"name":"my-pkg","version":"1.2.3","semver":"1.2.3","major":1,"minor":2,"patch":3,"pre":null,"pre_id":null,"pre_rest":null,"build_metadata":null,"build_id":null,"build_rest":null}

bump-semver patch v_1.2.3-rc.1+build.42 --json
# {"name":null,"version":"v_1.2.4","semver":"1.2.4","major":1,"minor":2,"patch":4,"pre":null,...}
```

| フィールド | 型 | 内容 |
|---|---|---|
| `name` | string \| null | FILE から取り出したパッケージ名 (例 `package.json` の `$.name`)。VER / stdin の入力では null |
| `version` | string | 入力の形式のまま (prefix と本体の区切り文字を保つ) |
| `semver` | string | 厳密な SemVer 2.0.0 の形式 (prefix を除き、本体の区切り文字を `.` に揃える) |
| `major` / `minor` / `patch` | int | 数値の要素 |
| `pre` | string \| null | pre-release の識別子を `.` で連結した文字列 (例 `"rc.1"`)。無ければ null |
| `pre_id` / `pre_rest` | string \| null | `pre` を最初の `.` で分けたもの。`.` が無ければ `pre_rest` は null |
| `build_metadata` | string \| null | build metadata の識別子を連結した文字列 (例 `"build.42"`)。無ければ null |
| `build_id` / `build_rest` | string \| null | `pre` と同じく最初の `.` で分けたもの |

CLI が出すのは**構造の分解だけ**。「counter を進められるか」のような意味の判定はしない (必要なら `bump-semver pre VER` を実行して終了コードを見る)。

### vcs: 入力

`vcs:` で始まる位置引数は VCS (jj または git) から読む。リリース前のずれのチェックや「最新の tag より上げたか」の比較を、`jj file show | bump-semver compare lt - ...` のようなパイプを書かずに 1 行で書ける。

```bash
# 直近のリリースタグより上げたか (入力で 1 行)
bump-semver compare gt Cargo.toml 'vcs:latest-tag()'

# remote の main より遅れていないか
bump-semver compare lt Cargo.toml vcs:origin/main

# 前の commit からバージョンが変わったか
bump-semver compare eq Cargo.toml vcs:HEAD~1            # FILE は相手から借りる
bump-semver compare eq Cargo.toml vcs:HEAD~1:Cargo.toml # 明示した形

# 他のリポの最新リリースタグを取得
bump-semver compare ge 0.0.13 'vcs:latest-tag(kawaz/pkf-tasks)'  # 今の固定バージョンは最新に追いついているか
# または: bump-semver get 'vcs:latest-release(kawaz/pkf-tasks)' (GitHub Releases、gh が必要)
```

| 形式 | 解釈 |
|---|---|
| `vcs:REV[:FILE]` | `<REV>` 時点の `<FILE>` を VCS から読む。最初の `:` は `vcs:` の prefix、2 つ目の `:` で REV と FILE を分ける。FILE を省略すると、argv の順で最初の兄弟の入力 (FILE、または `vcs:REV:FILE` の形) から借りる |
| `vcs:latest-tag([REPO])` | cwd のリポ (`REPO` を省略) または外部のリポ (`owner/repo` の短縮形 / URL) の、SemVer として最大の stable な tag。pre-release は常に除く。pre-release を含めたい場合や JSON が欲しい場合は [`vcs get latest-tag`](#vcs-サブコマンド) を使う |
| `vcs:latest-release([REPO])` | 最大の stable な GitHub Release (draft は除く)。gh CLI が必要。制約は `vcs:latest-tag()` と同じ |

> 最新の tag / Release は、1 行で書ける上の入力 (値を 1 つ返す) と、オプションを持つ [`vcs get latest-{tag,release}`](#vcs-サブコマンド) サブコマンドの 2 通りで取れる。

**VCS の自動判定** (優先順):

1. `--vcs jj|git` フラグ (`auto` / 未指定なら次へ)
2. cwd またはその親に `.jj` ディレクトリがある → jj
3. `.git` ディレクトリがある → git
4. それ以外 → エラー (`not a git or jj repository`)

`.jj` と `.git` が両方ある場合 (jj の colocate 構成など) は **jj を優先する**。jj の revset 言語が git の ref の指定より広い範囲を表せるため。

**`--write` と `vcs:` は同時に使えない**。VCS の中身に書き戻す機能は持たない (commit / amend が必要になり、扱う範囲の外)。同時に指定すると `--write cannot be used with vcs: inputs (vcs: is read-only)` のエラー。

**`bump-semver` は `git fetch` / `jj git fetch` を自動では実行しない**。`vcs:origin/main` が古い場合も、VCS からのエラーや古い値がそのまま返る。CI では先に fetch してから bump-semver を呼ぶ。

CI のスクリプトを VCS に依存させたくない場合は、jj と git のどちらでも通る形 (`origin/main` (jj では `main@origin` に自動で読み替える) / commit hash) を使う。「最新のリリースタグ」は [`vcs:latest-tag()`](#vcs-入力) (入力、1 行) または [`vcs get latest-tag`](#vcs-サブコマンド) (サブコマンド、オプションあり) を使う。jj / git の判定は `vcs:` 入力と同じ。

### cmd: 入力

`cmd:<shell-command>` は `<shell-command>` を `bash -c` で実行し、stdout の最初の空でない行を VER として読む、読み取り専用の入力。先頭の `v` は取り除き、SemVer 2.0.0 としてパースする。

```bash
# ビルドしたバイナリの --version の出力と VERSION ファイルが一致しているか
bump-semver compare eq VERSION 'cmd:./bin/mytool --version'

# 外部ツールの version を取得 (VCS の tag 一覧では取れない場所)
bump-semver get 'cmd:brew info --json mytool | jq -r .[0].installed[0].version'

# 別の bump-semver の呼び出し結果とも比べられる
LATEST=$(bump-semver vcs get latest-tag)
bump-semver compare gt 'cmd:bump-semver get Cargo.toml' "$LATEST"
```

| 形式 | 解釈 |
|---|---|
| `cmd:<shell-command>` | `bash -c <shell-command>` で実行し、stdout の最初の空でない行を取る。先頭の `v` を取り除いて SemVer としてパースする。終了コードが 0 以外、stdout が空、パースの失敗はエラーになる (子プロセスの stderr を含む)。**読み取り専用** (`vcs:` と同じく `--write` と同時に使えない) |

**`--write` と `cmd:` は同時に使えない** (`vcs:` と同じ)。コマンドの出力に書き戻すという考え方が無いため。

**信頼の境界**: 任意の shell コマンドを実行するので、CI や自動化のスクリプトで使う場合は、呼び出し側の責任で安全なコマンド文字列を組み立てる。外部からの入力 (環境変数、argv など) を `cmd:` の文字列に連結しない。

### エラーメッセージの形式

エラーは stderr に `bump-semver: <reason>` の 1 行で出る。grep で絞り込む使い方も想定し、入力の起源 (VER / FILE) で形式を分けている。

**VER 起源** (位置引数または stdin から渡した semver 文字列):

```
bump-semver: rc1 is not incremental, use --pre PRE
bump-semver: 1.2.3 does not have a pre-release, use --pre PRE
```

**FILE 起源** (ファイルから読んだ version): ファイルの path とファイル内の version の位置を前に付ける。

```
bump-semver: Cargo.toml:[package].version=1.2.3-rc1: rc1 is not incremental, use --pre PRE
bump-semver: package.json:$.version=1.2.3: 1.2.3 does not have a pre-release, use --pre PRE
```

**不一致のエラー** (複数の INPUT で値が食い違う場合): 列を揃えて縦に並べる。`get` の時は先頭の `bump-semver: ` が付かない。

```
bump-semver: version mismatch:
  Cargo.toml:[package].version = 1.2.3
  package.json:$.version       = 1.2.4
  <argv>                       = 1.2.3-rc.1
```

起源のラベル: `<file>:<path>` (FILE 起源) / `<argv>` または `<argv:N>` (位置引数の VER) / `<stdin>` (`-` から)。

### 終了コード

- `0` — 成功 / 述語が真
- `1` — 述語が偽、または不一致:
  - `compare` (失敗したペアを stderr に出す)
  - `get` の version / name の不一致 (一覧を stderr に出す)
  - `vcs is` (stderr には何も出さない)
  - `vcs diff -q` の差分あり (stderr には何も出さない)
  - `vcs outdated` の stale / missing / untracked、または `--strict` でリテラルの FROM が 0 件
- `2` — エラー (パースの失敗、bump 系の version / name の不一致、未対応のファイル、同時に指定できないオプション、IO エラー、`vcs` の未知のサブコマンド / key などの usage エラー)
- `3` — VCS の実行エラー (`vcs` サブコマンドのみ: リポの外、git / jj の実行の失敗、`vcs get latest-tag` / `latest-release` で該当が無い)
- `4` — 曖昧、または整合性違反 (`vcs` サブコマンドのみ):
  - `vcs get current-branch`: DETACHED HEAD、head に bookmark が無い、または同じ head に bookmark が複数
  - `vcs get repository` / `repository-url`: remote を 1 つに選べない
  - `vcs get default-branch-path`: default branch を checkout している worktree が無い
  - `vcs tag push`: 既存の tag が別の rev を指している
- `5` — non-fast-forward (`vcs` サブコマンドのみ):
  - `vcs push`: remote が拒否した (fetch して統合してから再実行する)
  - `vcs promote` / `vcs bookmark set`: 移動が後ろや横への移動になる
  - ほかに `vcs get default-branch-path` で、default branch を checkout している worktree が複数あって 1 つに決められない場合も 5

## シェル補完

```bash
bump-semver completion <bash|zsh|fish|powershell>
```

指定したシェル用の補完スクリプトを生成する (インストール手順は `bump-semver completion <shell> --help` を参照)。例: `bump-semver completion zsh > "${fpath[1]}/_bump-semver"`。

## 機能

現在の機能:

- **bump / 読み取り / 比較**: `major` / `minor` / `patch` / `pre` / `get` と、5 種 × 4 精度 = 20 OP の `compare`。
- **basename による形式の自動判定**: TOML / JSON / YAML / XML のマニフェストと、多数の text + regex の形式 (Cargo / npm / PEP 621 / Maven / Gradle / .NET / Xcode / MoonBit など) に対応し、バックアップ系の suffix の fallback も持つ。
- **カスタムルール**: 組み込みの表に無い入力ファイル用の `--define-rule`。
- **柔軟な入力**: FILE / 生の VER / `-` (stdin) / `vcs:` (jj または git から読む) / `cmd:` (shell コマンドから読む) / `glob:` / `file:`。
- **`vcs` サブコマンド**: git と jj の違いを吸収するヘルパー群 (`get` / `is` / `diff` / `commit` / `fetch` / `push` / `bookmark set` / `promote` / `sync` / `tag push` / `tag delete` / `outdated`)。
- **JSON 出力** (`--json`) と bash / zsh / fish / powershell のシェル補完。

バージョンごとの完全な履歴は [CHANGELOG.md](./CHANGELOG.md)。設計判断は [docs/decisions/](./docs/decisions/)、今後の検討項目は [docs/ROADMAP.md](./docs/ROADMAP.md) を参照。

## 組み込みに無い形式が必要なら

方法は 2 つ:

- **待たない** — [`--define-rule`](#カスタムルール---define-rule) で自分で抽出を定義する。すぐに使える。
- **みんなのために組み込みにする** — [Built-in format request](https://github.com/kawaz/bump-semver/issues/new?template=format-request.yml) を起票する。範囲と PR のガイドラインは [CONTRIBUTING.md](./CONTRIBUTING.md) を参照。

## ライセンス

[MIT](LICENSE)
