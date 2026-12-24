# DR-0044: リリースの成果物に build provenance の attestation を付ける

- Status: Active
- Date: 2026-12-24

## Context

GitHub Releases で配るバイナリには `.sha256` を添えている。`.sha256` で分かるのはダウンロード中に壊れていないことだけで、バイナリと `.sha256` を両方差し替えられると気づけない。どの commit からどの workflow がビルドしたかを、利用者が後から確かめる手段が要る。

本リポの release.yml は `kawaz/*` の canonical なので、private リポに写しても落ちない形にする必要がある。

## Decision

ビルドと署名を reusable workflow の `build.yml` に置き、`release.yml` から呼ぶ。`build.yml` は 6 ターゲットのバイナリと `.sha256` を作り、`actions/attest@v4` で全部に SLSA build provenance を付ける。

- **守れるのは SLSA Build Level 2 まで**: reusable workflow への分離は Level 3 の構成だが、`build.yml` と `release.yml` は同じリポにあり、同じ権限で書き換えられる。分離には形式としての意味しか無く、Level 3 を満たすとは言わない。それでも分けるのは、Level 3 に足りないものを構成とコメントで残すためと、`build.yml` を権限の分かれた場所へ移せば済む形にしておくため。増えるのは短い job 1 つで、ビルドの回数は変わらない
- **`gh release create` より前に attestation を付ける**: attestation を付けられなかった成果物を公開しない
- **public リポの時だけ attestation を付ける** (`!github.event.repository.private`): private リポで attestation を使えるのは GitHub Enterprise Cloud だけで、user 所有の private リポでは job ごと落ちる
- **署名の権限は `attest` job だけが使う** (`id-token: write`、`attestations: write`): 依存モジュールのコードを扱う `build` job には渡さない。README にある `artifact-metadata: write` は、container registry へ push する時の storage record 用なので付けない
- **成果物は `gh release create` に全部渡す**: `gh` は下書きの release を作り、添付が全部終わってから公開する。公開後に成果物を足さないので、immutable releases が有効でも通る
- **immutable releases を有効にする** (リポの設定): 公開した成果物と tag を変更できなくする。リリースのやり直しは check-version が止めているので、失う操作がほとんど無い

## Alternatives Considered

- **`actions/attest-build-provenance`**: v4 からは `actions/attest` を呼ぶだけの wrapper なので、直接 `actions/attest` を使う
- **`release.yml` の中だけで完結させる**: ファイルは 1 つで済み、守れる範囲も同じ。Level 3 に何が足りないかが構成に現れない
- **`build.yml` を権限の分かれた共有リポに置く**: 1 つのリポの書き込み権限が漏れても、ビルドの手順を変えた成果物を検証で落とせる。一方で、共有リポの不具合が全リポのリリースに波及し、普段使う token の権限の見直しも要る。本リポだけでは決められないので、[issue](../issue/2026-12-24-shared-build-workflow-with-separated-permission.md) で検討する
- **承認用に別の GitHub アカウントを作る**: GitHub の規約は無料アカウントを 1 人 1 つまでとしている (自動処理専用の machine account は別枠)。採らない

## Consequences

- 利用者は `gh attestation verify <file> --repo kawaz/bump-semver` で検証できる。Homebrew の formula はバイナリをそのまま置くので、`brew install` した後のファイルも検証できる
- attestation の署名元は `build.yml` になる。`--signer-workflow` で workflow まで縛る時は `kawaz/bump-semver/.github/workflows/build.yml` を指定する (v0.49.0 の署名元は `release.yml`)
- 公開したリリースは差し替えられない。リリースごと削除しても同じ tag 名は使えないので、壊れた版は次の版で直す
- リリースが Sigstore と GitHub の attestation API に依存する。どちらかが落ちている間はリリースが失敗する。tag を作る前に止まるので、同じ run の "Re-run failed jobs" でやり直せる
- 証明するのはビルド元だけで、commit や workflow の中身が安全かどうかは保証しない
