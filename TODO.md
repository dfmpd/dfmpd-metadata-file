# Progress

- [x] Independent bounded FLAC inspector and protocol-only SDK dependency.
- [x] Basic/Credits/CHAPTER tags and deterministic parser validation.
- [x] Host-mediated resource with no original Source URLs/credentials.
- [x] Real Navidrome Free Stuff EP integration: 12 chapters, null audio.
- [ ] CUESHEET, embedded Artwork, additional file formats and Identification providers.
- [x] Publish reviewed SDK and remove development replace only when authorized. (SDK公開済み。利用側の依存固定・独立検証も完了。)

## 公開SDK依存と文書再編（2026-12-30）

- [x] SDK `v0.0.0-20261230133754-df96cfdf902a` の公開を確認。利用側6モジュールからローカルreplaceを除去。
- [x] 隣接SDKなしの各利用側一時コピーでtest・race・vet・buildを確認。
- [x] 利用側の依存固定と人向け文書の再編を完了。
- 人向け文書はWebsiteで目的別に再編。厳密な型・通信契約と過去の検証記録は各リポジトリへ残す。
