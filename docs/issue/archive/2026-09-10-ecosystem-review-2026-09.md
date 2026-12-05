---
title: エコシステム外部レビュー (2026-09) の指摘への対応検討
status: resolved
category: task
created: 2026-09-10T14:53:00+09:00
origin: kawaz 依頼 (2026-09-10、claude-rules-personal セッション経由)
close_reason: implemented
---

# エコシステム外部レビュー (2026-09) の指摘への対応検討

## 概要

外部レビューで本リポ (bump-semver) 向けの指摘が出た。以下 2 ファイルを読んで対応を検討する。

- 個別ファイル: `/Users/kawaz/.local/share/repos/github.com/kawaz/claude-rules-personal/main/docs/research/2026-09-10-ecosystem-review/bump-semver.md`
- 共通ファイル: `/Users/kawaz/.local/share/repos/github.com/kawaz/claude-rules-personal/main/docs/research/2026-09-10-ecosystem-review/common.md`

## 背景

kawaz からの依頼 (2026-09-10、claude-rules-personal セッション経由)。レビューは初版の指摘から個別プロジェクトの精読を進めるたびに認識が改まり、指摘が覆されたケースが多い。**全面的に鵜呑みにせず実物と照合してから採否を決めること**。「裁定待ち」項目は kawaz の判断が要る。対応タイミングは担当セッションまたは kawaz に任せる。

## 受け入れ条件

- [ ] 個別ファイル・共通ファイルの指摘を実物 (本リポのコード・DR・issue) と照合する
- [ ] 各指摘について採用 / 却下と理由を判定する (裁定が要るものは「裁定待ち」として明示)
- [ ] 採否の結果を本 issue に追記して close する

## 照合の結果 (2026-12-05)

個別ファイル (bump-semver.md):

- B-1 `vcs commit` が存在しない path を黙って落とす: 対応済み (DR-0037、hint にも削除 path の扱いを明記)
- B-2 README の冒頭が中身の一部 (version の取得・bump・比較) しか言っていない、「使い方」の一覧に vcs の sync / promote / bookmark 等が無い: 採用。README の添削 (agy neon の指摘の訂正) と同じ作業で直す。ツール名は変えない
- B-3 runbook と DR INDEX が、もう無い `docs-structure` / `release-flow-awareness` を参照している: 採用。今の reference (`docs-authoring/docs-layout`、`justfile/`) を指すように直す
- B-4 push gate の hint: issue 2 本は resolved。「合流していなければ手順を出して失敗する」gate を bump-semver のコマンド側に持たせるか (各リポの justfile に printf を複製しないため) は 👺IS-Q4 で裁定待ち。`vcs is` に出力させる形は DR-0020 (偽は黙って返す) と矛盾するので取らない
- B-5 単一 package: 対応済み (DR-0036 で見送り、再検討のきっかけにまだ当たらない。`go build -a` は 4 秒)

共通ファイル (common.md) のうち bump-semver に関わるもの:

- P-20〜P-23: 事実どおり。bump-semver 側の作業なし
- P-24 (all-or-nothing): 「半分だけ書き換わった状態を作らない」は誇張。DR-0035 は rename の段階の途中で失敗すると部分書き込みが残りうると明記している。rules-personal に反映する時はその旨を書く必要がある
- P-47 (glob-backref spec の conformance fixture / corpus): 見送り。実装が bump-semver 1 つだけで、fixture の価値は 2 つ目の実装が出るか spec を独立リポに切り出す時に生まれる。その時に作る
- P-2 / P-5 / P-12 / P-16: rules-personal のテンプレート側の話。テンプレートが決まったら他リポと一緒に追従する

B-2 (README の冒頭と「使い方」の一覧) と B-3 (無い rule への参照) は 2026-12-05 に直した。B-4 の後半は IS-Q4、P-24 は rules-personal 側に残る。

