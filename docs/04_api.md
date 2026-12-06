# 勤怠管理システム IF一覧

最終更新：2026-12-06

## 共通仕様

REST形式のJSON API。詳細な仕様はこの一覧をもとにOpenAPIで書き、フロントの型を自動生成する。

| 項目 | 仕様 |
| --- | --- |
| ベースURL | `/api/v1` |
| 形式 | リクエスト・レスポンスとも `application/json`。キーはキャメルケース（例：`workDate`） |
| 認証 | ログイン成功時にセッショントークンをCookieで返す（HttpOnly、Secure、SameSite=Lax）。ログイン以外の全APIで必須 |
| CSRF対策 | 更新系（POST・PUT・DELETE）は `X-CSRF-Token` ヘッダーを確認する |
| 日時 | ISO 8601、タイムゾーン付き（例：`2026-12-06T09:00:00+09:00`） |
| 日付・年月 | `2026-12-06`、`2026-12` |
| 時間の長さ | 分単位の整数（例：`workMinutes: 480`） |
| 一覧のページング | `?page=1&perPage=20`。レスポンスに `total` を含める |
| 権限 | ロールの確認はサーバー側で必ず行う。他人のデータは「上長であるか」「管理者か」も確認する |

**ステータスコード**

| コード | 使う場面 |
| --- | --- |
| 200 | 取得・更新の成功 |
| 201 | 登録の成功 |
| 204 | 削除・ログアウトの成功（本文なし） |
| 400 | 入力チェックのエラー |
| 401 | 未ログイン、セッション切れ |
| 403 | 権限がない |
| 404 | 対象がない |
| 409 | 状態が合わない（例：未出勤で退勤、承認済みの申請を再度承認） |
| 500 | サーバーエラー |

**エラーの返し方**（全API共通）

```json
{
  "error": {
    "code": "VALIDATION_ERROR",
    "message": "入力内容に誤りがあります",
    "details": [
      { "field": "clockOutAt", "message": "退勤は出勤より後にしてください" }
    ]
  }
}
```

## API一覧

1周目のAPIは38本。パスはベースURL `/api/v1` の後ろを書く。「自分」はログイン中の社員のデータだけを扱うAPI。

### 認証

| ID | メソッド | パス | 概要 | ロール | 画面 |
| --- | --- | --- | --- | --- | --- |
| IF-01 | POST | /auth/login | ログイン。セッションCookieを発行 | なし | S01 |
| IF-02 | POST | /auth/logout | ログアウト。セッションを削除 | 全員 | 共通ヘッダー |
| IF-03 | GET | /me | ログイン中の社員とロール、CSRFトークン | 全員 | 共通ヘッダー |

### 打刻・勤怠（自分）

| ID | メソッド | パス | 概要 | ロール | 画面 |
| --- | --- | --- | --- | --- | --- |
| IF-04 | GET | /punches/today | 今日の打刻一覧と現在の状態 | 全員 | S02 |
| IF-05 | POST | /punches | 打刻（出勤・退勤・休憩開始・休憩終了） | 全員 | S02 |
| IF-06 | GET | /attendance/{年月} | 月次勤務表（日ごとの勤怠と月の合計） | 全員 | S03 |
| IF-07 | GET | /attendance/days/{日付} | 対象日の打刻と日次勤怠 | 全員 | S04 |

### 申請（自分）

| ID | メソッド | パス | 概要 | ロール | 画面 |
| --- | --- | --- | --- | --- | --- |
| IF-08 | GET | /requests | 自分の申請一覧（状況で絞り込み） | 全員 | S05 |
| IF-09 | GET | /requests/{id} | 申請の詳細と承認履歴。申請者と承認者、管理者が見られる | 全員 | S04, S05, S06 |
| IF-10 | POST | /requests/punch-corrections | 打刻修正を申請 | 全員 | S04 |
| IF-11 | PUT | /requests/punch-corrections/{id} | 差し戻された申請を直して再申請 | 全員 | S04 |

### 承認

| ID | メソッド | パス | 概要 | ロール | 画面 |
| --- | --- | --- | --- | --- | --- |
| IF-12 | GET | /approvals | 自分が承認する申請の一覧。管理者は承認者が空の申請も含む | 承認者・管理者 | S06 |
| IF-13 | POST | /requests/{id}/approve | 承認。対象日の日次勤怠を計算し直す | 承認者・管理者 | S06 |
| IF-14 | POST | /requests/{id}/reject | 差し戻し（理由必須） | 承認者・管理者 | S06 |

### 部下の勤怠

| ID | メソッド | パス | 概要 | ロール | 画面 |
| --- | --- | --- | --- | --- | --- |
| IF-15 | GET | /team/members | 部下一覧と今月の法定外残業。管理者は全社員 | 承認者・管理者 | S08 |
| IF-16 | GET | /team/members/{社員ID}/attendance/{年月} | 部下の月次勤務表 | 承認者・管理者 | S08 |

### 社員管理

| ID | メソッド | パス | 概要 | ロール | 画面 |
| --- | --- | --- | --- | --- | --- |
| IF-17 | GET | /admin/users | 社員一覧（社員番号・氏名・部署で検索、退職者を含めるか）。一覧に出す項目だけ返す | 管理者 | S07、S10（上長の候補） |
| IF-18 | GET | /admin/users/{id} | 社員1件の全項目 | 管理者 | S10 |
| IF-19 | POST | /admin/users | 社員を登録 | 管理者 | S10 |
| IF-20 | PUT | /admin/users/{id} | 社員を編集（退職日の入力もここ） | 管理者 | S10 |
| IF-21 | DELETE | /admin/users/{id} | 社員を論理削除 | 管理者 | S10 |
| IF-22 | POST | /admin/users/{id}/rehire | 再雇用（退職日をクリア） | 管理者 | S10 |
| IF-23 | GET | /admin/roles | ロール一覧（選択肢用） | 管理者 | S10 |

### マスタ管理

| ID | メソッド | パス | 概要 | ロール | 画面 |
| --- | --- | --- | --- | --- | --- |
| IF-24 | GET | /admin/departments | 部署一覧 | 管理者 | S09, S10 |
| IF-25 | POST | /admin/departments | 部署を登録 | 管理者 | S09 |
| IF-26 | PUT | /admin/departments/{id} | 部署を編集 | 管理者 | S09 |
| IF-27 | DELETE | /admin/departments/{id} | 部署を論理削除（所属者がいれば不可） | 管理者 | S09 |
| IF-28 | GET | /admin/positions | 役職一覧 | 管理者 | S09, S10 |
| IF-29 | POST | /admin/positions | 役職を登録 | 管理者 | S09 |
| IF-30 | PUT | /admin/positions/{id} | 役職を編集 | 管理者 | S09 |
| IF-31 | DELETE | /admin/positions/{id} | 役職を論理削除（所属者がいれば不可） | 管理者 | S09 |
| IF-32 | GET | /admin/calendars | 休日一覧（年で絞り込み） | 管理者 | S09 |
| IF-33 | POST | /admin/calendars | 休日を登録 | 管理者 | S09 |
| IF-34 | PUT | /admin/calendars/{id} | 休日を編集 | 管理者 | S09 |
| IF-35 | DELETE | /admin/calendars/{id} | 休日を論理削除 | 管理者 | S09 |
| IF-36 | GET | /admin/work-rules | 勤務ルールの一覧（適用開始日ごと） | 管理者 | S09 |
| IF-37 | POST | /admin/work-rules | 新しい勤務ルールを適用開始日付きで追加 | 管理者 | S09 |
| IF-38 | DELETE | /admin/work-rules/{id} | まだ適用前の勤務ルールを論理削除 | 管理者 | S09 |

## 主なAPIの入出力

業務の流れの中心になる4本だけ例を置く。残りはOpenAPIで定義する。

### IF-05 打刻（POST /punches）

打刻時刻はサーバーの現在時刻を使い、クライアントからは受け取らない。状態に合わない打刻は 409。

```json
// リクエスト
{ "punchType": "clock_in" }

// レスポンス 201
{
  "id": 1024,
  "workDate": "2026-12-07",
  "punchType": "clock_in",
  "punchedAt": "2026-12-07T08:58:12+09:00",
  "status": "working"
}
```

### IF-06 月次勤務表（GET /attendance/2026-12）

```json
// レスポンス 200
{
  "yearMonth": "2026-12",
  "closed": false,
  "days": [
    {
      "workDate": "2026-12-01",
      "holidayType": null,
      "clockInAt": "2026-12-01T09:00:00+09:00",
      "clockOutAt": "2026-12-01T19:30:00+09:00",
      "breakMinutes": 60,
      "workMinutes": 570,
      "overtimeWithinLegalMinutes": 0,
      "overtimeOverLegalMinutes": 90,
      "nightMinutes": 0,
      "breakShortage": false,
      "pendingRequestId": null
    }
  ],
  "total": {
    "workDays": 1,
    "workMinutes": 570,
    "overtimeWithinLegalMinutes": 0,
    "overtimeOverLegalMinutes": 90,
    "nightMinutes": 0,
    "legalHolidayMinutes": 0,
    "scheduledHolidayMinutes": 0
  }
}
```

### IF-10 打刻修正を申請（POST /requests/punch-corrections）

承認者はリクエストで受け取らず、サーバーが申請時点の上長を入れる。

```json
// リクエスト
{
  "workDate": "2026-12-01",
  "clockInAt": "2026-12-01T09:00:00+09:00",
  "clockOutAt": "2026-12-01T18:00:00+09:00",
  "breakMinutes": 60,
  "reason": "退勤の打刻を忘れたため"
}

// レスポンス 201
{
  "id": 55,
  "requestType": "punch_correction",
  "status": "pending",
  "approver": { "id": 3, "employeeNo": "00003", "name": "山田 太郎" },
  "submittedAt": "2026-12-02T10:15:00+09:00"
}
```

### IF-13 承認／IF-14 差し戻し

承認は本文なし。差し戻しは理由が必須。どちらも「申請中」以外の申請には 409。

```json
// IF-14 リクエスト
{ "comment": "休憩時間が実際と違うので確認してください" }

// IF-13・IF-14 レスポンス 200
{
  "id": 55,
  "status": "approved",
  "decidedAt": "2026-12-02T17:40:00+09:00"
}
```

## エラーコード一覧

エラーの `code` に入る値。フロントは `code` で表示を切り替え、`message` はそのまま表示してもよい文言にする。

| code | ステータス | 場面 |
| --- | --- | --- |
| VALIDATION_ERROR | 400 | 入力チェックのエラー。`details` に項目ごとの内容 |
| INVALID_CREDENTIALS | 401 | 社員番号またはパスワードが違う。退職・削除済みもこれを返す |
| UNAUTHENTICATED | 401 | 未ログイン、セッション切れ |
| FORBIDDEN | 403 | ロールに権限がない、部下ではない社員のデータ |
| CSRF_TOKEN_INVALID | 403 | CSRFトークンがないまたは違う |
| NOT_FOUND | 404 | 対象がない |
| INVALID_PUNCH_SEQUENCE | 409 | 状態に合わない打刻（未出勤で退勤、二重出勤など） |
| REQUEST_ALREADY_PENDING | 409 | 同じ日に申請中の修正がある |
| REQUEST_NOT_PENDING | 409 | 申請中ではない申請を承認・差し戻ししようとした |
| REQUEST_NOT_REJECTED | 409 | 差し戻しではない申請を再申請しようとした |
| MONTH_CLOSED | 409 | 締め済みの月への申請・変更 |
| DUPLICATE | 409 | 社員番号、コード、休日の日付の重複 |
| IN_USE | 409 | 所属者がいる部署・役職の削除 |
| INTERNAL_ERROR | 500 | サーバーエラー。詳細はログにだけ残す |
