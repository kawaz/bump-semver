このファイルは local-issue が各 issue の frontmatter から生成する。手で編集しない (編集しても次の生成で戻る)。

| date | category | status | issue | title | blocked_by |
|---|---|---|---|---|---|
| 2026-12-24 | design | open | [shared-build-workflow-with-separated-permission](./2026-12-24-shared-build-workflow-with-separated-permission.md) | ビルドと署名の workflow を権限の分かれた共有リポに置くかを検討する |  |
| 2026-12-23 | request | open | [release-attestation-and-immutable-releases](./2026-12-23-release-attestation-and-immutable-releases.md) | リリースの成果物に attestation を付け、immutable releases を有効にする |  |
| 2026-12-18 | bug | open | [is-on-default-branch-fails-silently](./2026-12-18-is-on-default-branch-fails-silently.md) | vcs is on-default-branch が失敗の理由を出力せず、残った worktree のブランチで止まった時に原因が分からない |  |
| 2026-12-14 | bug | open | [vcs-outdated-picks-ignored-files](./2026-12-14-vcs-outdated-picks-ignored-files.md) | vcs outdated の glob が、VCS の ignore 対象のディレクトリにあるファイルも拾って untracked で落ちる |  |
| 2026-12-05 | bug | open | [help-exit2-vs-bare-invocation-help](./2026-12-05-help-exit2-vs-bare-invocation-help.md) | vcs の verb の help が「必須の指定が無ければ exit 2」と書くが、何も付けない実行は help を出して exit 0 |  |
| 2026-11-22 | request | open | [vcs-outdated-no-way-to-mark-reviewed](./2026-11-22-vcs-outdated-no-way-to-mark-reviewed.md) | vcs outdated で、正本を直して翻訳先は直す所が無いと確かめた時に、それを記録する手段が無い |  |
| 2026-11-18 | bug | open | [release-waits-for-ci](./2026-11-18-release-waits-for-ci.md) | release.yml が CI の結果を待たずに release / publish する |  |
| 2026-11-18 | bug | open | [vcs-outdated-scans-ignored-files](./2026-11-18-vcs-outdated-scans-ignored-files.md) | vcs outdated が git に無視されたファイル (global の excludes) も拾って翻訳の検査が落ちる |  |
| 2026-09-28 | bug | open | [monorepo-tag-prefix-latest-tag](./2026-09-28-monorepo-tag-prefix-latest-tag.md) | monorepo の prefix 付き tag 経由で vcs get latest-tag / latest-release が絞り込めない |  |
| 2026-09-24 | request | open | [get-notfound-vs-argerror-same-exitcode](./2026-09-24-get-notfound-vs-argerror-same-exitcode.md) | bump-semver get が「ファイル無し」と「引数エラー」を同じ exit code 2 で返す |  |
| 2026-09-19 | bug | open | [watch-recipe-requires-watch-workflow-on-path](./2026-09-19-watch-recipe-requires-watch-workflow-on-path.md) | just watch recipe が watch-workflow.sh を PATH 前提で呼んでいる |  |
| 2026-09-10 | bug | open | [check-version-bumped-fails-when-origin-lacks-version-file](./2026-09-10-check-version-bumped-fails-when-origin-lacks-version-file.md) | check-version-bumped が origin に version file が無い初回 push で常に失敗する |  |
| 2026-07-15 | request | open | [vcs-latest-noresult-vs-error-exitcode](./2026-07-15-vcs-latest-noresult-vs-error-exitcode.md) | vcs get latest-release / latest-tag で「該当なし」と subprocess エラーが exit code で区別できない |  |
