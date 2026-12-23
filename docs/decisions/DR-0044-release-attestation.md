# DR-0044: リリースの成果物に build provenance の attestation を付ける

- Status: Active
- Date: 2026-12-23

## Context

GitHub Releases で配るバイナリには、同じ workflow が計算した `.sha256` しか付いていない。`.sha256` で分かるのはダウンロード中に壊れていないことだけで、バイナリと `.sha256` を両方差し替えられると気づけない。どの commit からどの workflow がビルドしたかを、利用者が後から確かめる手段が要る。

本リポの release.yml は `kawaz/*` の canonical なので、private リポに写しても落ちない形にする必要がある。

## Decision

release.yml の `release` job で、`.sha256` の生成と `gh release create` の間に `actions/attest@v4` を実行し、バイナリと `.sha256` の全部に SLSA build provenance を付ける。

- **`gh release create` より前に置く**: attestation を付けられなかった成果物を公開しない
- **public リポの時だけ実行する** (`!github.event.repository.private`): private リポで attestation を使えるのは GitHub Enterprise Cloud だけで、user 所有の private リポでは job ごと落ちる
- **権限は `release` job だけに足す** (`id-token: write`、`attestations: write`): 依存モジュールのコードを扱う `build` job に署名の権限を渡さない。README にある `artifact-metadata: write` は、container registry へ push する時の storage record 用なので付けない
- **成果物は `gh release create` に全部渡す**: `gh` は下書きの release を作り、添付が全部終わってから公開する。公開後に成果物を足さないので、immutable releases を有効にしても同じ手順で通る

ビルドを reusable workflow に分けることはしない。

## Alternatives Considered

- **`actions/attest-build-provenance`**: v4 からは `actions/attest` を呼ぶだけの wrapper なので、直接 `actions/attest` を使う
- **`build` job で matrix ごとに付ける**: `build` job に署名の権限を渡すことになり、`.sha256` には別に付ける必要がある。証明される workflow と commit は同じなので、得るものが無い
- **ビルドを reusable workflow に分けて SLSA Build Level 3 を満たす**: 今の形は Build Level 2 に当たる。Level 3 で増えるのは、呼び出し側の workflow からビルドを隔離する保証である。呼び出し側と reusable workflow を同じ 1 人が同じ権限で変更できるので、個人のリポではこの隔離で防げる攻撃がほとんど無い

## Consequences

- 利用者は `gh attestation verify <file> --repo kawaz/bump-semver` で検証できる。Homebrew の formula はバイナリをそのまま置くので、`brew install` した後のファイルも検証できる
- リリースが Sigstore と GitHub の attestation API に依存する。どちらかが落ちている間はリリースが失敗する。tag を作る前に止まるので、同じ run の "Re-run failed jobs" でやり直せる
- 証明するのはビルド元だけで、commit や workflow の中身が安全かどうかは保証しない
