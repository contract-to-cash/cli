# c2c CLI レビュー指摘修正計画

## 修正対象

| # | 指摘 | 重要度 | ステータス |
|---|------|--------|-----------|
| 1 | テンプレートの統合テスト追加（生成→Go構文検証） | 高 | ✅ 完了 |
| 2 | tplパッケージのユニットテスト追加 | 中 | ✅ 完了 |
| 3 | scaffold各関数のユニットテスト追加 | 中 | ✅ 完了 |
| 4 | `RepositoryData.EntityType` 未使用フィールド削除 | 低 | ✅ 完了 |
| 5 | Repository scaffoldをgenericsで型安全に改善 | 中 | ✅ 完了 |
| 6 | coreバージョンとテンプレートの互換性管理（`CompatibleCoreVersion`定数追加） | 低 | ✅ 完了 |

## 修正詳細

### #1 テンプレート統合テスト (`internal/scaffold/init_test.go`)
- Minimal / Full / UsageBasedOnly の3パターンで `Init()` を実行
- 生成されたGoファイルを `go/parser.ParseFile` で構文検証
- Dockerfile の条件生成を検証
- `UsageRepo` の条件出現を検証

### #2 tplユニットテスト (`internal/tpl/helpers_test.go`)
- `ToCamel`, `ToLowerCamel`, `ToSnake`, `ToPackage` のテーブル駆動テスト
- ハイフン、アンダースコア、camelCase、空文字、数字入り等のパターン網羅
- `FuncMap()` の全キー存在チェック

### #3 scaffoldユニットテスト
- `internal/scaffold/scaffold_test.go`: WriteFile, ParseGoMod, Render, RenderAndWrite
- `internal/scaffold/plugin_test.go`: AddPlugin（単一/複数フック、不正フック名）
- `internal/scaffold/gateway_test.go`: AddGateway（複数/単一メソッド）
- `internal/scaffold/repository_test.go`: AddRepository（異なるエンティティ名）

### #4 EntityType削除 (`internal/scaffold/repository.go`)
- `RepositoryData.EntityType` フィールドを削除（未使用）

### #5 Repository generics化 (`templates/repository/`)
- `map[string]any` → `map[string]T` にジェネリクス化
- `Repository[T any]` 型パラメータ付きに変更
- FindByIDの戻り値を `(T, error)` に型安全化
- テストテンプレートも `Repository[string]` に更新

### #6 互換バージョン管理 (`internal/scaffold/scaffold.go`, `cmd/init.go`)
- `scaffold.CompatibleCoreVersion` 定数を追加
- initコマンド完了時に互換バージョンを表示
