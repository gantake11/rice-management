# rice-management (お米管理Webアプリ)

家庭内の米の在庫管理、および消費・贈答履歴を家族間でリアルタイムに共有・記録するためのWebアプリケーションです。

---

## 1. プロジェクト概要

### 背景
- これまで米の在庫管理や「いつ・誰（親戚など）に・どれくらい渡したか」「自宅でどれくらい消費したか」の記録を祖母が紙のノートで行っていました。
- 紙の管理では家族間でのリアルタイムな情報共有が難しく、記録漏れや過去データの参照に手間がかかるという課題がありました。
- 誰でも簡単に記録・参照でき、履歴が埋もれないようにWebアプリとしてデジタル化を目指します。

### 目的・提供価値
- **入力の手軽さ**: スマートフォンなどから手軽に入出庫（消費・贈答・補充）を記録。
- **閲覧性の確保**: 現在の在庫数と過去の利用履歴を一目で直感的に把握。
- **属人化の解消**: 米の在庫・流通状況を家族全員で可視化・共有し、適切な消費・配分を実現。

詳細な要件や背景については [doc/01_requirements/01_overview.md](doc/01_requirements/01_overview.md) を参照してください。

---

## 2. ディレクトリ構造

プロジェクトは設計ドキュメントを管理する `doc/` と、アプリケーションの実装コードを配置する `develop/` に分かれています。

```text
rice-management/
├── README.md                          # [本ファイル] プロジェクト概要・構成ガイド
│
├── develop/                           # アプリケーションソースコード・実装用ディレクトリ
│
└── doc/                               # 設計・仕様・進捗管理ドキュメント
    ├── todo.md                        # 全体進捗管理・ToDoリスト（論点・タスク一覧）
    │
    ├── 01_requirements/               # 【Phase 1: 要件定義】
    │   ├── 01_overview.md             # プロジェクト概要・背景・解決する課題・目的（✅ 作成済）
    │   ├── 02_user_and_scope.md       # ターゲットユーザー・ペルソナ・スコープ(MVP/将来)（✅ 作成済）
    │   ├── 03_functional_requirements.md # 機能要件一覧・優先度・各機能の詳細
    │   └── 04_non_functional_req.md   # 非機能要件（性能・セキュリティ・端末対応・運用）
    │
    ├── 02_tech_stack/                 # 【Phase 2: 技術スタック選定】
    │   ├── 01_architecture.md         # 全体アーキテクチャ方針（モノリス/SPA+API等）
    │   ├── 02_frontend.md             # フロントエンド選定（言語/FW/UIライブラリ）
    │   ├── 03_backend.md              # バックエンド選定（言語/FW/ORM）
    │   ├── 04_database.md             # データベース・ストレージ選定
    │   └── 05_infra_devops.md         # インフラ・ホスティング・CI/CD・開発ツール
    │
    ├── 03_design/                     # 【Phase 3: DB・画面設計】
    │   ├── 01_data_model.md           # データモデル・ER図・テーブル定義・制約
    │   ├── 02_screen_flow.md          # 画面一覧・画面遷移図
    │   ├── 03_ui_wireframes.md        # 画面レイアウト・ワイヤーフレーム・UI状態仕様
    │   ├── 04_api_design.md           # API設計（エンドポイント一覧・入出力JSON・エラー仕様）
    │   └── 05_auth_security.md        # 認証・認可フロー・権限マトリクス・セキュリティ設計
    │
    └── 04_implementation/             # 【Phase 4: 実装手順】
        ├── 01_setup_guide.md          # 開発環境構築手順・環境変数仕様
        ├── 02_milestones_wbs.md       # マイルストーン・タスク分解（WBS）・依存関係
        ├── 03_implementation_steps.md# フェーズ別実装ステップ詳細（基盤→コア→応用）
        └── 04_test_and_deploy.md      # テスト計画・QAチェック・デプロイ/リリース手順
```

---

## 3. 開発フロー・進捗管理

開発は以下の4つのフェーズに沿って進めています。  
全体のタスク進捗や次に決定すべき論点は [doc/todo.md](doc/todo.md) にて管理しています。

| フェーズ | 格納場所 | 内容 | ステータス |
| :--- | :--- | :--- | :--- |
| **Phase 1: 要件定義** | [`doc/01_requirements/`](doc/01_requirements/) | 課題・ペルソナ・機能/非機能要件の定義 | **進行中 (2/4 完了)** |
| **Phase 2: 技術スタック選定** | [`doc/02_tech_stack/`](doc/02_tech_stack/) | 言語、FW、DB、インフラ選定 | 未着手 |
| **Phase 3: DB・画面設計** | [`doc/03_design/`](doc/03_design/) | ER図、画面遷移、ワイヤーフレーム、API仕様 | 未着手 |
| **Phase 4: 実装手順** | [`doc/04_implementation/`](doc/04_implementation/) | 環境構築手順、WBS、実装ステップ詳細 | 未着手 |
| **Implementation** | [`develop/`](develop/) | ソースコードの実装・テスト | 設計完了後に着手 |

---

## 4. 開発補助ツール (`tools/`)

- **[`tools/dburl/`](tools/dburl/)**: DB接続URL（URI / JDBC / Go DSN）を生成する Go 製 CLI ツール
  ```bash
  go install github.com/gantake11/rice-management/tools/dburl@latest
  dburl mysql -f jdbc -d rice_management -q serverTimezone=Asia/Tokyo
  ```

