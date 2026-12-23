# 裁定・確認待ち一覧 (ユーザ用)

## 運用規約

<details>
<summary>ゼロコンテキストエージェント向け（本セクションは消さない）</summary>

- 裁定/確認待ち項目を 1項目=1ラベル=1セクション で記載
- ラベル形式: XX-Q1（XX は 2-3 文字、バッチやセッション内で一意、Qn単独の使い回し禁止、長期一意性は不要)
- 依頼形式: 「👺XX-Q1 の裁定お願いします」（参照用途ではラベルに👺を付けない。誤陽性がユーザのハイライト/アラームを汚す）
- チャット提示と同一ターンで本ファイルに記録 + path 指定 commit (push はリリース窓に同乗)
- 裁定が下りたら該当セクションを即削除し、内容は正規の記録先 (DR / issue / journal / close_reason) へ反映。本ファイルは常に「現在待ち」だけを持つ
- 参照は[]()で提示（リポ内は相対、リポ外はフルパス）
- 初版質問/依頼は長文で書かない（ユーザが説明を求めらたら本ファイルに説明を追加し、チャットで👺ラベルで再依頼）
- **選択肢・確認項目は `- [ ] a: …` 形式（チェックボックス + ラベル）で書く**。Q / C で記法を分けない。回答は「チェックを付ける」でも「XX-Q1a」と言葉で返すでも通る（複数まとめてチェックし「チェックしたよ」の一言で済ませる運用を想定）
- **選択肢のラベルは半角の英小文字と数字だけ**。a, b, c … と振る。掘り下げる時は、親のラベルにハイフンで子を付け、子は英字と数字を交互に使う（項目 a1 の選択肢は a1-a, a1-b, a1-c。a1-b を掘り下げる時は a1b-1, a1b-2, a1b-3）。α β γ や丸数字など、返事で打ちにくい字は使わない

</details>

## 裁定待ち

### IS-Q1: 「対象が存在しない」を exit code で区別するか

今は「該当する tag / release が無い」が subprocess エラーと同じ 3、「ファイルが無い」が引数エラーと同じ 2 に入っていて、呼び出し側は stderr の文言を grep して分けている (kuu の release.yml、passkey の justfile)。canonical justfile の check-version-bumped が初回 push (origin に VERSION が無い) で落ちる件も、これを区別できれば「初版なので通す」と書ける。

- [ ] a: 「対象が存在しない」専用の exit code (6) を足し、get / vcs get latest-tag / latest-release / `vcs:` 入力で共通に使う。2 と 3 は本来の意味だけになる (推し: コマンドをまたいで 1 つの規則で分岐でき、今の文言 grep も壊さない)
- [ ] b: exit code は変えず、`--json` に結果の種別 (found / not-found / error) を足す (コマンドごとに口が増える)
- [ ] c: 変えずに、文言 grep を正式な使い方として文書に書く

関連: [07-15](./issue/2026-07-15-vcs-latest-noresult-vs-error-exitcode.md)、[09-24](./issue/2026-09-24-get-notfound-vs-argerror-same-exitcode.md)、[09-10](./issue/2026-09-10-check-version-bumped-fails-when-origin-lacks-version-file.md)

### IS-Q2: monorepo の prefix 付き tag (`client-v0.1.0`) を latest-tag / latest-release で扱うか

今は tag 全体が SemVer として読めるもの (と `name@ver` 形) だけを候補にし、`name@ver` 形は package をまたいで最大を取っている。

- [ ] a: `--tag-prefix PREFIX` を足す。PREFIX で始まる tag だけに絞り、PREFIX を剥がして SemVer として読む。`name@` も同じ口で絞れるようになる (推し: 絞り込みは利用者しか知らないので明示の指定が要る。DR-0003 の version prefix `v` と紛れないよう名前に tag を付ける)
- [ ] b: 扱わない (利用側で tag を剥がして compare する今の回避を正とする)

関連: [09-28](./issue/2026-09-28-monorepo-tag-prefix-latest-tag.md)

### IS-Q3: vcs outdated で「翻訳先を確かめた、直す所は無い」を記録する口を作るか

正本だけ直して翻訳先は直す所が無い時、今は翻訳先に意味の無い変更を入れないと gate を越えられない。

- [ ] a: commit の trailer (例 `Translation-Checked: README.md`) を、その commit 時点で翻訳先を確かめた印として読み、fresh 扱いにする (推し: 人が commit ごとに明示するので gate の目的を弱めない)
- [ ] b: stale のヒントに対処の仕方を書くだけ (仕組みは足さない)
- [ ] c: gate 側に `--accept DERIVED` を足す (justfile に書かれると常に素通りになり、gate が効かなくなる)

関連: [11-22](./issue/2026-11-22-vcs-outdated-no-way-to-mark-reviewed.md)

### IS-Q4: 「default branch に居なければ手順を出して失敗する」gate を bump-semver 側に持たせるか

今は canonical justfile の `check-on-default-branch` が `[script]` の if と printf で手順を出し、同じ printf が各リポの justfile に別の文言で複製されている。reference の justfile/recipes は「条件分岐はコマンド側に持たせ recipe は 1 行」としていて、これに外れている。`vcs is` は偽を黙って返す決め (DR-0020) なので、そこに出力させる形は取れない。

- [ ] a: 失敗時に stderr へ手順を出す検査用の口を足す (例 `vcs check on-default-branch`)。recipe は 1 行に戻り、文言は 1 か所で直せる (推し)
- [ ] b: 持たせない。各リポの justfile が printf の `[script]` を持つことを recipes の例外として書く

関連: [外部レビューの照合](./issue/archive/2026-09-10-ecosystem-review-2026-09.md)

### IS-Q5: `glob:` が尊重する ignore の元を git と揃えるか

DR-0024 は glob base の `.gitignore` 1 つだけを読み、nested `.gitignore`、`.git/info/exclude`、global excludes は「未対応」と決めている。そのため global excludes で外した `tmp.local/` の下の `*-ja.md` を `vcs outdated` が拾って落ちる (sockat で発生)。jj も git と同じ 3 種を見ていることは実機で確かめた。変えると全 verb で選ばれるファイルが変わる。

- [ ] a: git と同じ元 (nested `.gitignore`、`info/exclude`、`core.excludesFile`) をプロセス内で読み、無視されたディレクトリには歩く前に降りない。DR-0024 を改める DR を立てる (推し: backend に依らず同じ意味になり、大きな無視ディレクトリを歩く時間も消える)
- [ ] b: 歩いた後に `git check-ignore` に問う (git では最も正確。ただし歩く時間は残り、colocate でない jj では使えない)
- [ ] c: 対象を VCS が追跡しているファイルに限る (まだ add していない新しい正本が検査から漏れる)
- [ ] d: 変えない (利用側の `.gitignore` に同じパターンを書く)

関連: [11-18](./issue/2026-11-18-vcs-outdated-scans-ignored-files.md)

### IS-Q6: `glob:` の歩行で symlink のディレクトリに降りるか (vcs outdated 以外)

`vcs outdated` は spec どおり降りないよう直した。`get` / bump / `compare` / `vcs diff` の `glob:` は DR-0024 が決めておらず今は降りるので、`/` を指す symlink があると終わらない。

- [ ] a: 全 verb で降りない (推し: glob の意味がコマンドで揃い、ループや外への脱出が起きない。`link/**` のように pattern の先頭に書いた symlink は今までどおり辿る)
- [ ] b: 今のまま (vcs outdated 以外は降りる)

関連: [11-18](./issue/2026-11-18-vcs-outdated-scans-ignored-files.md)

### IS-Q7: `--write` が失敗した時にも新しい version を stdout に出すか

`patch ... --write` で書き込みの段が失敗しても、新しい version が先に stdout に出てから exit 2 になる (ファイルは全件そろって成功しないと書かないので、書き換わってはいない)。DR-0035 は「stdout の出力順は変えない」と決めている。

- [ ] a: 書き込む前の計算を全部終えてから出力し、書き込みが全部成功した時だけ出す。DR-0035 を改める (推し: stdout に出た version は「書いた」の意味で読まれるので、書けなかった時に出すと `v=$(bump-semver patch ... --write)` が誤った値を拾う)
- [ ] b: 今のまま (exit code を見れば分かる)

### IS-Q8: `get` / bump / `compare` で `file:` (一覧ファイル) を入力に受けるか

今は `get file:list` は拒否するのに、`glob:` が 1 つでもあると `file:list` も展開される (同じ関数で両方を展開しているため)。DR-0033 は `file:` を `vcs diff` / `vcs commit` だけに入れ、get / bump は follow-up と書いている。

- [ ] a: 受ける (`glob:` と同じく全 verb の入力で展開する。推し: 入力の書き方が verb で揃い、今の「glob: がある時だけ」という偶然の挙動が正式になる)
- [ ] b: 受けない (`glob:` と一緒の時も拒否する)

### RL-Q1: immutable releases を有効にするか

有効にすると、以後に公開するリリースの成果物と tag を変更できなくなる (過去のリリースには効かない)。設定は後で無効に戻せるが、有効な間に公開したリリースは immutable のまま残る。リリースごと削除はできても、同じ tag 名は二度と使えない。壊れた版を出した時は、作り直しではなく次の版で直すことになる。

今の release.yml のまま通る見込み: `gh release create` は下書きに成果物を添付し終えてから公開し (gh v2.105.0 のソースと help で確認)、公開した後に成果物を足す step は無い。同じ形で出している cli/cli v2.108.0 は immutable になっている。

- [ ] a: kawaz/bump-semver で有効にする (推し: リリースのやり直しは今も check-version が止めていて、失う操作がほとんど無い)
- [ ] b: 有効にしない

関連: [12-23](./issue/2026-12-23-release-attestation-and-immutable-releases.md)

### DOC-Q1: README の構成を組み替えるか

README-ja.md は 745 行 (68KB) で、694 行が「使い方」1 節に入り、vcs の詳細 250 行が冒頭近く、使用例が 559 行目、機能一覧が 723 行目にある。終了コードなどが複数の節に重複して書かれ、片方だけ古くなっていた (agy neon の添削で判明。誤りの訂正は別に進めている)。

- [ ] a: README は概要・インストール・よく使う例・コマンドごとの短い説明に絞り、リファレンス (フラグ一覧、ファイル形式表、vcs の verb ごとの詳細、終了コード) を docs/MANUAL{,-ja}.md に移す (推し: kawaz の docs 標準どおりで、同じ事を 2 か所に書かなくて済む)
- [ ] b: 1 ファイルのまま、概要 → インストール → 例 → 基本操作 → 入力形式 → compare → vcs (H2 に上げる) → リファレンスの順に並べ替える
- [ ] c: 今の構成のまま

## 確認待ち

(なし)
