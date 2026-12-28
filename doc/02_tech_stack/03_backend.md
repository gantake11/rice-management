# バックエンド技術選定書

本ドキュメントは、お米管理Webアプリ（`rice-management`）におけるバックエンドの言語・フレームワーク、データアクセス手法（jOOQ）、および認証・ロジック設計を定義したものです。

---

## 1. バックエンド技術スタック一覧

| 項目 | 採用技術 | バージョン / 詳細 | 選定理由 |
| :--- | :--- | :--- | :--- |
| **言語** | **Java** | **Java 25 (LTS)** | 最新の言語機能（パターンマッチング、Record、仮想スレッド等）を活用し、高パフォーマンスかつ堅牢な実装を実現。 |
| **フレームワーク** | **Spring Boot** | **4.x** | Java 25 にネイティブ対応した次世代Spring基盤。堅牢なエコシステムと高い生産性。 |
| **データアクセス (ORM)** | **jOOQ** | **3.x** | MySQLのスキーマからJavaクラスを自動生成し、完全に型安全なSQLクエリを構築。N+1問題や不要な抽象化を排除。 |
| **DBマイグレーション**| **Flyway** | **最新版** | SQLベースでDBスキーマの変更履歴を管理。jOOQコード生成の入力元として機能。 |
| **バリデーション** | **Jakarta Validation** | **3.x (Hibernate Validator)** | フォーム入力値（数量の正数チェック、相手先名必須チェック等）のアノテーション検証。 |
| **ビルドツール** | **Gradle** | **最新版 (Gradle Wrapper)** | ビルド速度、プラグインの柔軟性（jOOQ code generator プラグイン等の導入）。 |

---

## 2. jOOQ によるデータアクセス設計

### 2.1 なぜ jOOQ を選定したか
* **完全な型安全性**: カラム名のタイポやデータ型の不一致は、実行時ではなくコンパイル時にすべて検出。
* **複雑な集計・在庫計算の容易さ**:
  * 「年度ごとの在庫残数」「相手先別の過去の贈答合計」「直近の出納履歴」などの集計クエリを、SQLそのままの感覚で安全に記述可能。
* **JPA/Hibernateとの比較**:
  * エンティティの遅延ロード（Lazy loading）やセッションキャッシュの扱いに悩まされず、直感的で予測可能なSQLが発行される。

### 2.2 jOOQ コード生成のワークフロー

```mermaid
flowchart LR
    Migration["Flyway SQL\n(V1__init.sql 等)"]
    MySQL[("Docker MySQL\n(スキーマ反映)")]
    jOOQGen["jOOQ Code Generator\n(Gradleタスク)"]
    JavaCode["生成されたJavaクラス\n(Tables, Records等)"]
    Repository["Spring Repository\n(DSLContextを利用)"]

    Migration -->|Flyway migrate| MySQL
    MySQL -->|スキーマ読み込み| jOOQGen
    jOOQGen -->|自動生成| JavaCode
    JavaCode --> Repository
```

---

## 3. ビジネスロジック & トランザクション設計

### 3.1 在庫増減と履歴記録の原子性保証 (`@Transactional`)
* 出納操作（消費・贈答・補充・修正・削除）は、**「在庫テーブルの更新」と「履歴テーブルへのINSERT/UPDATE」を同一トランザクション** でコミットします。
* 例外が発生した場合は即座に全ロールバックし、不整合（「履歴はあるが在庫が減っていない」等のデータ不整合）を確実に防止します。

```java
@Service
public class TransactionService {

    private final DSLContext dsl;

    @Transactional
    public void recordConsumption(ConsumeForm form, Long memberId) {
        // 1. 履歴レコードの作成
        dsl.insertInto(STOCK_TRANSACTIONS)
           .set(STOCK_TRANSACTIONS.MEMBER_ID, memberId)
           .set(STOCK_TRANSACTIONS.TRANSACTION_TYPE, TransactionType.CONSUME.name())
           .set(STOCK_TRANSACTIONS.BAG_COUNT, form.bagCount())
           .set(STOCK_TRANSACTIONS.RECORDED_AT, form.recordedAt())
           .execute();

        // 2. 在庫残数の減算更新
        dsl.update(RICE_STOCKS)
           .set(RICE_STOCKS.CURRENT_BAGS, RICE_STOCKS.CURRENT_BAGS.minus(form.bagCount()))
           .where(RICE_STOCKS.YEAR.eq(form.riceYear()))
           .execute();
    }
}
```

---

## 4. 認証・アクセス制御設計 (HMAC署名付き専用URL & 2回目以降のCookie二重検証)

### 4.1 専用URL認証 & 2回目以降のCookie二重検証フロー
シニア層（祖母）にとってパスワード入力は最大の利用障壁となるため、管理画面から発行した専用URL（ランダムトークン ＋ 環境変数秘密キーによるHMAC署名）を起点にアクセスする方式を採用します。  
初回アクセス時に端末へ認証Cookieを発行して紐付け、**2回目以降の専用URLアクセスではトークン・HMAC署名に加えて端末のCookieも併せて検証**することで、別端末からのURL流用を防止します。また、`/` や `/history` などへの**直接アクセスはCookieを所持していても許可せず**、必ず専用URL経由でのアクセスを必須とします。

```mermaid
sequenceDiagram
    autonumber
    actor User as 祖母 / 家族
    participant Browser as スマホブラウザ
    participant Interceptor as AuthInterceptor / Filter
    participant Service as AuthService
    participant Controller as DashboardController

    alt 1. 初回アクティベーション (専用URLからアクセス)
        User->>Browser: パラメータ付き専用URLにアクセス<br>(/auth/activate?token=RANDOM_TOKEN&sign=HMAC_SIGN)
        Browser->>Interceptor: GET リクエスト
        Interceptor->>Service: トークン & HMAC署名の検証要求
        Note over Service: 1. 環境変数の秘密キーでHMAC署名を検証<br/>2. トークンが有効かつ未使用かを検証
        alt 検証成功 (未使用 & 署名一致)
            Service->>Service: 端末紐付けCookieトークンを生成・保存 (1端末限定)
            Service-->>Interceptor: 認証OK (端末認証Cookie発行 & セッション開始)
            Interceptor-->>Browser: Set-Cookie (長期有効) & トップ画面へリダイレクト
            Browser-->>User: ダッシュボード画面表示
        else 検証失敗 (無効・再発行済み)
            Interceptor-->>Browser: アクセス拒否 / 無効なURL案内画面を表示
        end

    else 2. 2回目以降のアクセス (専用URLからアクセス)
        User->>Browser: パラメータ付き専用URLにアクセス<br>(/auth/activate?token=RANDOM_TOKEN&sign=HMAC_SIGN)
        Browser->>Interceptor: GET リクエスト (Cookie送信)
        Interceptor->>Service: トークン・HMAC署名 & Cookieの二重検証
        Note over Service: 1. HMAC署名とトークンの有効性を検証<br/>2. 保存済み端末Cookieトークンと送信Cookieが一致するか検証
        alt 二重検証成功 (トークン有効 & Cookie一致)
            Service-->>Interceptor: 認証OK (セッション開始)
            Interceptor-->>Browser: トップ画面へリダイレクト
            Browser-->>User: ダッシュボード画面表示
        else 検証失敗 (Cookieなし / 不一致 / トークン無効)
            Interceptor-->>Browser: アクセス拒否 / 認証エラー画面を表示
        end

    else 3. 直接アクセス (専用URL未経由で / 等へアクセス)
        User->>Browser: トップ画面等に直接アクセス (パラメータなし)
        Browser->>Interceptor: GET / (Cookie有無に関わらず)
        Interceptor->>Service: 専用URL経由の有効なセッション有無を検証
        alt 専用URL経由の有効なセッションなし
            Interceptor-->>Browser: Cookieの有無に関わらず拒否 / 専用URL案内画面を表示
        else アプリ内遷移 (有効なセッションあり)
            Interceptor->>Controller: コントローラーへ通過
            Controller-->>Browser: 対象画面を表示
        end
    end
```

### 4.2 実装方針
* **URLパラメータ**:
  - `token`: ランダム生成された一意の文字列。
  - `sign`: サーバー環境変数の秘密キーを鍵として `token` をハッシュ計算したHMAC-SHA256署名。秘密キーをURLに露出させずに改ざんを防止。
* **端末制限（2回目以降のCookie二重検証）**:
  - 初回アクセス成功時に、暗号論的乱数による端末認証トークンをDBへ保存し、Cookie（`HttpOnly`, `SameSite=Lax`, `Secure`）として発行。
  - 2回目以降の専用URLアクセスでは、URLの `token`・`sign` に加えて端末のCookieも一致することを必須とし、他端末からのURL流用を遮断。
* **直接アクセスの遮断**:
  - `/` や `/history` などへの直接アクセスは、端末認証Cookieを所持していても許可しない。必ず専用URL（`/auth/activate`）を通過して開始された有効なセッションのみ画面遷移を許可する。
* **管理画面からの発行・再発行**:
  - 管理画面から端末用URLを生成。再発行時は対象の旧URLトークンおよび旧端末Cookieを即座に無効化し、古いURL・旧端末からのアクセスを遮断。

### 4.3 管理画面の認証方式 (ID・パスワード認証 / PC専用)
* **対象範囲**: `/admin/**`（PC専用、一般画面との相互遷移なし）。
* **認証方式**: `/admin/login` での **ID・パスワード認証**（Spring Security のフォームログイン、パスワードは BCrypt 等でハッシュ化して照合）。
* **アクセス制御**: 未ログイン状態で `/admin/**` へアクセスした場合は `/admin/login` へリダイレクトし、ログイン成功後に管理者ダッシュボード（`/admin`）へ遷移する。ログアウト（`/admin/logout`）でセッションを破棄し `/admin/login` へ戻る。
