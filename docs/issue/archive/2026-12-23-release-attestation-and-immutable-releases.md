---
title: リリースの成果物に attestation を付け、immutable releases を有効にする
status: resolved
category: request
created: 2026-12-23
origin: workboard-personal の incubator のセッション
close_reason: implemented
---

# リリースの成果物に attestation を付け、immutable releases を有効にする

kawaz が読んだ記事 (<https://songmu.jp/riji/entry/2026-10-11-github-actions-artifact-attestations.html>、2026-10-11) を、kawaz のリリースの流れに当てはめて調べた結果の起票。bump-semver は justfile とリリースの標準なので、ここに入れば他のリポは追従で入る。

採否と直し方は、このリポの担当が裏取りしてから決めてほしい。以下は 2026-12-23 に観測した事実と、記事の主張。

## 記事の主張

- ビルドの直後に GitHub 公式の `actions/attest` を 1 ステップ足すと、成果物に「どのコミットから、どのワークフローでビルドしたか」の証明 (SLSA provenance の attestation) が付く。署名は Actions の実行時の認証情報と Sigstore の短命証明書で行い、鍵の管理は要らない
- `actions/attest-build-provenance` は古い Action で、`actions/attest` に統合された。新しく入れるなら `actions/attest` を使う
- ジョブに要る権限は `attestations: write`、`id-token: write`、`contents: read`
- リポジトリの設定で immutable releases を有効にすると、公開後のリリースを変更できなくなる。有効にする時はリリースの作り方の調整が要る (記事は、下書きで作って添付してから公開する形に触れた別記事を挙げている)
- SLSA の Build Level 3 には、ビルドを独立した reusable workflow に分けることが要る
- 利用者は `gh attestation verify <file> --repo <owner/repo>` で検証できる。`--signer-workflow` と `--source-digest` を足すと、ワークフローとコミットまで縛れる

## 観測した事実 (2026-12-23)

- このリポの `.github/workflows/release.yml` には attestation のステップが無い。`release` ジョブは `actions/download-artifact` → バイナリごとの `.sha256` の生成 → `gh release create` の順
- `gh api repos/kawaz/bump-semver/immutable-releases` は `{"enabled":false}`
- kawaz のリポで attestation を付けているのは llm-gateway と sockat-rs の 2 つで、どちらも `actions/attest-build-provenance@v2`。release のワークフローを持つ残りの約 30 リポは付けていない
- sockat-rs v0.6.5 の `sockat-0.6.5-aarch64-apple-darwin.tar.gz` で `gh attestation verify --repo kawaz/sockat-rs` が通った。証明の builder は `release.yml@refs/heads/main`、コミットは `69761b7f`。ファイルに 1 バイト足すと検証は落ちた (exit 1)
- 利用側で検証している経路は見つからなかった。Homebrew の formula は、同じワークフローが計算した sha256 を書いている

## 頼みたいこと

- [x] `release` ジョブに `actions/attest` を足し、バイナリと `.sha256` に attestation を付ける
- [x] immutable releases を有効にする。有効にした後のリリースは変更も削除もできなくなるので、今の `gh release create` の手順 (作成と同時に全部の成果物を添付している) のままで通るかを先に確かめる
- [x] README のインストールの節に、`gh attestation verify` での検証の仕方を書く
- [x] ビルドを reusable workflow に分けるかを決める。SLSA の Level 3 の形式の要件で、ワークフローを書く人と実行する人が同じ個人のリポでは、守れる範囲はほとんど増えない、というのが起票側の見立て

## 注意点

- attestation が無料で使えるのは public のリポだけ。llm-gateway のワークフローは、public の時だけ attestation のステップを実行する分岐を持っている。標準に入れるなら、private のリポに写した時に落ちない形が要る
- 証明するのは「このワークフローがこのコミットからビルドした」ことだけ。コミットやワークフロー自体が安全かは保証しない
- 手元の Mac でコード署名や notarize をしている配布物は、「Actions の上でビルドした」という証明と合わない (bump-semver は該当しない)

## 対応の状況 (2026-12-23)

- attestation: `gh release create` の前に `actions/attest@v4` を実行する形にした。private リポでは実行しない。判断は [DR-0044](../../decisions/DR-0044-release-attestation.md)
- reusable workflow への分離: 同じリポの `build.yml` に分ける。守れるのは Level 2 までで、形式としての分離 (理由は DR-0044)
- README: インストールの節に検証の仕方を書いた。Homebrew で入れたバイナリも成果物と sha256 が一致するので (v0.48.2 の darwin-arm64 で確認)、同じコマンドで検証できる
- immutable releases: 今の手順のままで通る見込みを確かめた。kawaz の了承を得て、2026-12-24 に有効にした (`gh api repos/kawaz/bump-semver/immutable-releases` が `enabled: true`)。有効にした後の最初のリリースが immutable になることを確かめてから、この issue を閉じる
- 起票時の記述との違い: 公式文書では、immutable なリリースも削除はできる。戻せないのは、その tag 名を二度と使えなくなること
- v0.49.0 で確認した結果: 成果物 12 個 (バイナリ 6、`.sha256` 6) と Homebrew で入れたバイナリが、`--signer-workflow` を付けた `gh attestation verify` に通った (成果物は `--source-digest` 付きでも通る)。1 行足したファイルは落ちた (exit 1)
- v0.49.1 で `build.yml` の構成を確認した: 成果物 12 個が `--signer-workflow` に `build.yml` を指定した検証に通り、`release.yml` を指定すると落ちた。他のリポへの展開は [roll-out-attestation-to-other-repos](../2026-12-24-roll-out-attestation-to-other-repos.md)
- v0.49.2 (2026-12-26) が immutable になった (`immutable: true`、成果物 12 個)。release.yml の手順は変えていない。`gh release verify v0.49.2` も通る
