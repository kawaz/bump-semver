# vcs sync --onto の境界ケース (git / jj)

調査日: 2026-12-05。bump-semver v0.48.2 (PATH のバイナリ) と `go run ./src` の両方で同じ結果。jj 0.47.1。

## 結論

10 マスのうち 9 マスは DR-0038 と `vcs sync --help` の約束どおりだった。**jj で conflict が起きた時だけ、conflict を抱えたまま exit 0 を返していた** (help は「Conflicts are propagated as exit 3」)。`jj rebase` は conflict を作っても終了コード 0 で warning を出すだけなので、終了コードでは検知できない。jj backend の Sync は rebase の後に `conflicts() & ((<onto>)..@)` を調べ、該当があれば exit 3 にするよう直した (下の表の実測は直す前のもの)。

## 条件

- git: `main` と linked worktree `feature`。jj: git colocate の default workspace と secondary workspace `feature`
- 起動: `bump-semver -C <fixture>/feature vcs sync --onto main` (存在しない ref のケースだけ `--onto missing-reference`)
- 実行後の状態: git は `HEAD` / `main` / `HEAD^` と `git ls-files -u`、jj は `@` / `@-` / `@--` / `main` と `conflicts() & ::@`
- `go run` は中の exit 3 を自分の exit 1 に包む (stderr 末尾に `exit status 3`)。exit code の判定は配布バイナリで行った

## マトリクス

| ケース | backend | 期待 (DR / help) | 実測 | 判定 |
|---|---|---|---|---|
| 通常 divergent | git | feature を main の上へ rebase | exit 0、出力なし。`HEAD^ == main`、clean | 一致 |
| 通常 divergent | jj | workspace の履歴を main の上へ rebase | exit 0、stdout `Rebased 2 commits to destination.`。`@-- == main` | 一致 |
| 既に同じ commit | git | 何もしない | exit 0、stdout `Current branch feature is up to date.`。HEAD 不変 | 一致 |
| 既に同じ commit | jj | 何もしない | exit 0、stdout `No revisions to rebase.`。`@` 不変 | 一致 |
| feature が main の祖先 | git | main まで進める | exit 0、出力なし。`HEAD == main` | 一致 |
| feature が main の祖先 | jj | `@` を main の子へ | exit 0、stdout `Rebased 1 commits to destination.`。`@- == main` | 一致 |
| 同じファイルで conflict | git | exit 3、解決は利用者 | exit 3。stderr に `could not apply ...` と `git rebase --continue / --skip / --abort` の hint。rebase は中断中 (HEAD detached、`feature` の ref は元のまま、unmerged entries あり) | 一致 |
| 同じファイルで conflict | jj | exit 3、解決は利用者 | **exit 0**。stdout に `Rebased 2 commits`、`Warning: There are unresolved conflicts at these paths: VERSION 2-sided conflict` と解決の hint。`@` と `@-` が conflict | **不一致** |
| onto が存在しない | git | exit 3 | exit 3、stderr `git rebase: fatal: invalid upstream 'missing-reference'`。状態不変 | 一致 |
| onto が存在しない | jj | exit 3 | exit 3、stderr `Error: Revision \`missing-reference\` doesn't exist`。状態不変 | 一致 |
| onto が巻き戻し方向 (main が feature の祖先) | git | 祖先関係を保つ | exit 0、stdout `Current branch feature is up to date.`。HEAD 不変 | 一致 |
| onto が巻き戻し方向 | jj | 祖先関係を保つ | exit 0、stdout `Skipped rebase of 2 commits that were already in place.` `Nothing changed.`。`@` 不変 | 一致 |

issue の表は「feature が main の祖先」を no-op と見込んでいたが、DR / help の約束 (`git rebase main` / `jj rebase -d main`) どおり main まで進むのが正しい。

## テスト

`src/vcs_worktree_test.go` に、一致した 9 ケース (git: 同じ commit / 祖先 / 巻き戻し方向 / 存在しない ref / conflict、jj: 同じ commit / 祖先 / 巻き戻し方向 / 存在しない ref) を追加した。jj の conflict は直した後に `TestVcs_Sync_Jj_Conflict` (exit 3 と rebase 結果が残ること) と `TestVcs_Sync_Jj_ConflictBelowOnto` (onto の祖先にある conflict を拾わないこと) を足した。
