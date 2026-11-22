このファイルは local-issue が各 issue の frontmatter から生成する。手で編集しない (編集しても次の生成で戻る)。

| date | category | status | issue | title | blocked_by |
|---|---|---|---|---|---|
| 2026-11-22 | request | open | [vcs-outdated-no-way-to-mark-reviewed](./2026-11-22-vcs-outdated-no-way-to-mark-reviewed.md) | vcs outdated で、正本を直して翻訳先は直す所が無いと確かめた時に、それを記録する手段が無い |  |
| 2026-11-18 | bug | open | [release-waits-for-ci](./2026-11-18-release-waits-for-ci.md) | release.yml が CI の結果を待たずに release / publish する |  |
| 2026-11-18 | bug | open | [vcs-outdated-scans-ignored-files](./2026-11-18-vcs-outdated-scans-ignored-files.md) | vcs outdated が git に無視されたファイル (global の excludes) も拾って翻訳の検査が落ちる |  |
| 2026-10-10 | bug | open | [justfile-check-version-bumped-excludes-after-dashdash](./2026-10-10-justfile-check-version-bumped-excludes-after-dashdash.md) | justfile の _check-version-bumped で --excludes が -- の後ろにあり効いていない疑い |  |
| 2026-09-28 | bug | open | [monorepo-tag-prefix-latest-tag](./2026-09-28-monorepo-tag-prefix-latest-tag.md) | monorepo の prefix 付き tag 経由で vcs get latest-tag / latest-release が絞り込めない |  |
| 2026-09-24 | request | open | [get-notfound-vs-argerror-same-exitcode](./2026-09-24-get-notfound-vs-argerror-same-exitcode.md) | bump-semver get が「ファイル無し」と「引数エラー」を同じ exit code 2 で返す |  |
| 2026-09-19 | bug | open | [watch-recipe-requires-watch-workflow-on-path](./2026-09-19-watch-recipe-requires-watch-workflow-on-path.md) | just watch recipe が watch-workflow.sh を PATH 前提で呼んでいる |  |
| 2026-09-10 | bug | open | [check-version-bumped-fails-when-origin-lacks-version-file](./2026-09-10-check-version-bumped-fails-when-origin-lacks-version-file.md) | check-version-bumped が origin に version file が無い初回 push で常に失敗する |  |
| 2026-09-10 | task | open | [ecosystem-review-2026-09](./2026-09-10-ecosystem-review-2026-09.md) | エコシステム外部レビュー (2026-09) の指摘への対応検討 |  |
| 2026-07-29 | bug | open | [justfile-on-success-release-list-help-broken](./2026-07-29-justfile-on-success-release-list-help-broken.md) | justfile の on-success-release の --list 説明が崩れている |  |
| 2026-07-28 | bug | open | [check-on-default-branch-gate-false-no-hint](./2026-07-28-check-on-default-branch-gate-false-no-hint.md) | check-on-default-branch の gate false 時に hint が出ない |  |
| 2026-07-15 | request | open | [vcs-latest-noresult-vs-error-exitcode](./2026-07-15-vcs-latest-noresult-vs-error-exitcode.md) | vcs get latest-release / latest-tag で「該当なし」と subprocess エラーが exit code で区別できない |  |
| 2026-06-22 | request | open | [vcs-get-current-branch-ambiguous-fallback](./2026-06-22-vcs-get-current-branch-ambiguous-fallback.md) | vcs get current-branch ambiguous の subshell 罠を library 側で吸収できないか |  |
| 2026-06-22 | task | open | [vcs-sync-matrix-verification](./2026-06-22-vcs-sync-matrix-verification.md) | vcs sync の動作マトリクス検証 (= 既に sync 済 / divergent / conflict 各ケース) |  |
