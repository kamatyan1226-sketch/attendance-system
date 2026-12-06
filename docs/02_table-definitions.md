# 勤怠管理システム テーブル定義書

最終更新：2026-12-06

## 共通ルール

1周目は12テーブル。DBはPostgreSQLで、すべてのテーブルの主キーはシーケンス採番の `id` とする。

| 項目 | ルール |
| --- | --- |
| テーブル名 | 接頭辞 ＋ 英小文字のスネークケース、複数形（例：`t_time_punches`） |
| 接頭辞 | `m_`：マスタ、`t_`：トランザクション（業務の記録）、`s_`：システム用（セッションなど） |
| 主キー | `id bigint GENERATED ALWAYS AS IDENTITY` |
| 外部キー | `<参照先の単数形>_id`（例：`user_id`）。接頭辞は付けない。型は `bigint` |
| 日時 | `timestamptz`（タイムゾーン付き）。表示は日本時間 |
| 日付 | `date`（勤務日、休日、入社日など） |
| 時間の長さ | `integer` の分単位（例：`work_minutes`）。小数を使わない |
| 区分値 | `varchar` に英字のコードを入れ、`CHECK` 制約で値を制限する |
| 共通カラム | 全テーブルに `created_at`・`updated_at`（`timestamptz NOT NULL DEFAULT now()`） |
| 論理削除 | マスタ（`m_`）だけ `deleted_at timestamptz NULL`。打刻ログ・承認履歴など事実の記録には付けない |
| ユニーク制約と論理削除 | 削除済みを除いてユニークにしたいものは部分インデックス（`WHERE deleted_at IS NULL`）を使う |
| Goの構造体名 | sqlc の設定で接頭辞を外す（例：`m_users` → `User`） |

以下の各表では、共通カラム（`created_at`・`updated_at`）を省略する。

## ER図

```mermaid
erDiagram
  m_roles ||--o{ m_users : "role_id"
  m_departments ||--o{ m_users : "department_id"
  m_positions ||--o{ m_users : "position_id"
  m_users |o--o{ m_users : "manager_id"
  m_users ||--o{ s_sessions : "user_id"
  m_users ||--o{ t_time_punches : "user_id"
  m_users ||--o{ t_daily_attendances : "user_id"
  m_users ||--o{ t_attendance_closings : "user_id"
  m_users ||--o{ t_requests : "user_id"
  m_users |o--o{ t_requests : "approver_id"
  m_users ||--o{ t_approval_histories : "actor_id"
  t_requests ||--o| t_punch_correction_requests : "request_id"
  t_requests ||--o{ t_approval_histories : "request_id"
  t_requests |o--o{ t_daily_attendances : "correction_request_id"
  m_company_calendars {
    date holiday_date
    varchar holiday_type
  }
  m_work_rules {
    date effective_from
    integer scheduled_work_minutes
  }
```

勤怠・申請のテーブルはすべて m_users を参照し、打刻修正申請と承認履歴は t_requests にぶら下がる。m_company_calendars と m_work_rules は外部キーを持たない。

## マスタ

社員と組織、休日、勤務ルールを持つ6テーブル。すべて論理削除（`deleted_at`）を持つ。

### m_users（ユーザー）

| カラム | 型 | NULL | キー・制約 | 説明 |
| --- | --- | --- | --- | --- |
| id | bigint | 不可 | PK | 内部ID |
| employee_no | varchar(20) | 不可 | UNIQUE | 社員番号。ログインIDとして使う。使い回さないので削除済みも含めてユニーク |
| name | varchar(100) | 不可 | | 氏名 |
| email | varchar(255) | 可 | | メールアドレス |
| password_hash | varchar(255) | 不可 | | ハッシュ化したパスワード（bcrypt） |
| role_id | bigint | 不可 | FK → m_roles | ロール |
| department_id | bigint | 不可 | FK → m_departments | 所属部署 |
| position_id | bigint | 不可 | FK → m_positions | 役職 |
| manager_id | bigint | 可 | FK → m_users、CHECK(manager_id <> id) | 上長。空なら申請は管理者ロールが承認 |
| hired_on | date | 不可 | | 入社日 |
| retired_on | date | 可 | | 退職日。再雇用時はクリアする |
| deleted_at | timestamptz | 可 | | 論理削除日時 |

### m_roles（ロール）

| カラム | 型 | NULL | キー・制約 | 説明 |
| --- | --- | --- | --- | --- |
| id | bigint | 不可 | PK | |
| code | varchar(20) | 不可 | UNIQUE、CHECK(general, approver, admin) | プログラムが参照するコード |
| name | varchar(50) | 不可 | | 表示名（一般社員・承認者・管理者） |
| deleted_at | timestamptz | 可 | | |

### m_departments（部署）

| カラム | 型 | NULL | キー・制約 | 説明 |
| --- | --- | --- | --- | --- |
| id | bigint | 不可 | PK | |
| code | varchar(20) | 不可 | 部分UNIQUE（未削除） | 部署コード |
| name | varchar(100) | 不可 | | 部署名 |
| deleted_at | timestamptz | 可 | | |

### m_positions（役職）

| カラム | 型 | NULL | キー・制約 | 説明 |
| --- | --- | --- | --- | --- |
| id | bigint | 不可 | PK | |
| code | varchar(20) | 不可 | 部分UNIQUE（未削除） | 役職コード |
| name | varchar(50) | 不可 | | 役職名 |
| sort_order | integer | 不可 | | 表示順 |
| deleted_at | timestamptz | 可 | | |

### m_company_calendars（会社カレンダー）

休日だけを登録する。登録のない日は出勤日。

| カラム | 型 | NULL | キー・制約 | 説明 |
| --- | --- | --- | --- | --- |
| id | bigint | 不可 | PK | |
| holiday_date | date | 不可 | 部分UNIQUE（未削除） | 休日 |
| holiday_type | varchar(20) | 不可 | CHECK(legal, scheduled) | 法定休日／所定休日 |
| name | varchar(100) | 可 | | 休日名（元日など） |
| deleted_at | timestamptz | 可 | | |

### m_work_rules（勤務ルール）

会社全体に1つのルール。過去の計算結果を変えないよう、適用開始日ごとに行を追加する。

| カラム | 型 | NULL | キー・制約 | 説明 |
| --- | --- | --- | --- | --- |
| id | bigint | 不可 | PK | |
| effective_from | date | 不可 | 部分UNIQUE（未削除） | 適用開始日 |
| scheduled_work_minutes | integer | 不可 | CHECK(> 0)、初期値 480 | 1日の所定労働時間（分） |
| deleted_at | timestamptz | 可 | | |

## 認証

### s_sessions（セッション）

ログイン時に1行作り、ログアウトで削除する（物理削除）。トークンそのものは保存せず、ハッシュだけを持つ。

| カラム | 型 | NULL | キー・制約 | 説明 |
| --- | --- | --- | --- | --- |
| id | bigint | 不可 | PK | |
| token_hash | char(64) | 不可 | UNIQUE | Cookieに入れたトークンのSHA-256 |
| user_id | bigint | 不可 | FK → m_users、INDEX | ログイン中のユーザー |
| expires_at | timestamptz | 不可 | | 有効期限 |
| last_accessed_at | timestamptz | 不可 | | 最終アクセス日時 |

## 勤怠

打刻ログは押した事実だけを残して書き換えない。日次勤怠は打刻ログ（または承認済みの修正申請）から計算した結果で、何度でも計算し直せる。

### t_time_punches（打刻ログ）

| カラム | 型 | NULL | キー・制約 | 説明 |
| --- | --- | --- | --- | --- |
| id | bigint | 不可 | PK | |
| user_id | bigint | 不可 | FK → m_users | 打刻した社員 |
| work_date | date | 不可 | INDEX(user_id, work_date) | 勤務日。日をまたぐ勤務は出勤した日 |
| punch_type | varchar(20) | 不可 | CHECK(clock_in, clock_out, break_start, break_end) | 出勤／退勤／休憩開始／休憩終了 |
| punched_at | timestamptz | 不可 | | 打刻した日時 |

更新・削除はしない（`updated_at` も持たない）。

### t_daily_attendances（日次勤怠）

| カラム | 型 | NULL | キー・制約 | 説明 |
| --- | --- | --- | --- | --- |
| id | bigint | 不可 | PK | |
| user_id | bigint | 不可 | FK → m_users、UNIQUE(user_id, work_date) | 社員 |
| work_date | date | 不可 | | 勤務日 |
| clock_in_at | timestamptz | 可 | | 計算に使った出勤日時 |
| clock_out_at | timestamptz | 可 | | 計算に使った退勤日時。未退勤なら空 |
| break_minutes | integer | 不可 | 初期値 0 | 休憩時間（分） |
| work_minutes | integer | 不可 | 初期値 0 | 実労働時間（分） |
| overtime_within_legal_minutes | integer | 不可 | 初期値 0 | 法定内残業（分） |
| overtime_over_legal_minutes | integer | 不可 | 初期値 0 | 法定外残業（分） |
| night_minutes | integer | 不可 | 初期値 0 | 深夜労働（分） |
| legal_holiday_minutes | integer | 不可 | 初期値 0 | 法定休日労働（分） |
| scheduled_holiday_minutes | integer | 不可 | 初期値 0 | 所定休日労働（分） |
| break_shortage | boolean | 不可 | 初期値 false | 休憩不足の警告 |
| correction_request_id | bigint | 可 | FK → t_requests | 修正申請の内容で計算したときの申請 |
| calculated_at | timestamptz | 不可 | | 計算した日時 |

### t_attendance_closings（勤怠確定）

1周目はテーブルだけ用意し、締め処理の画面は2周目で作る。

| カラム | 型 | NULL | キー・制約 | 説明 |
| --- | --- | --- | --- | --- |
| id | bigint | 不可 | PK | |
| user_id | bigint | 不可 | FK → m_users、UNIQUE(user_id, target_month) | 社員 |
| target_month | date | 不可 | CHECK(月の1日) | 対象年月（例：2026-12-01） |
| closed_at | timestamptz | 不可 | | 確定した日時 |
| closed_by | bigint | 不可 | FK → m_users | 確定した管理者 |

## 申請

申請の共通項目を親テーブル（t_requests）に、種類ごとの内容を子テーブルに持つ。差し戻された申請は同じ行を直して再申請し、経緯は承認履歴に残す。

### t_requests（申請）

| カラム | 型 | NULL | キー・制約 | 説明 |
| --- | --- | --- | --- | --- |
| id | bigint | 不可 | PK | |
| user_id | bigint | 不可 | FK → m_users、INDEX | 申請者 |
| request_type | varchar(30) | 不可 | CHECK(punch_correction) | 申請の種類。2周目で leave を追加 |
| status | varchar(20) | 不可 | CHECK(pending, approved, rejected) | 申請中／承認／差し戻し |
| approver_id | bigint | 可 | FK → m_users、INDEX(approver_id, status) | 申請時点の上長をコピー。空なら管理者ロールが承認 |
| reason | varchar(500) | 不可 | | 申請理由 |
| submitted_at | timestamptz | 不可 | | 最後に申請（再申請）した日時 |
| decided_at | timestamptz | 可 | | 承認または差し戻しした日時 |

### t_punch_correction_requests（打刻修正申請）

| カラム | 型 | NULL | キー・制約 | 説明 |
| --- | --- | --- | --- | --- |
| id | bigint | 不可 | PK | |
| request_id | bigint | 不可 | FK → t_requests、UNIQUE | 親の申請（1対1） |
| work_date | date | 不可 | | 修正する勤務日 |
| clock_in_at | timestamptz | 不可 | | 正しい出勤日時 |
| clock_out_at | timestamptz | 不可 | CHECK(clock_out_at > clock_in_at) | 正しい退勤日時 |
| break_minutes | integer | 不可 | CHECK(>= 0) | 正しい休憩時間（分） |

### t_approval_histories（承認履歴）

申請・再申請・承認・差し戻しのたびに1行追加する。更新・削除はしない。

| カラム | 型 | NULL | キー・制約 | 説明 |
| --- | --- | --- | --- | --- |
| id | bigint | 不可 | PK | |
| request_id | bigint | 不可 | FK → t_requests、INDEX | 対象の申請 |
| action | varchar(20) | 不可 | CHECK(submit, resubmit, approve, reject) | 申請／再申請／承認／差し戻し |
| actor_id | bigint | 不可 | FK → m_users | 操作した人 |
| comment | varchar(500) | 可 | | 差し戻し理由など |
| acted_at | timestamptz | 不可 | | 操作した日時 |

## 2周目で追加するテーブル

休暇と有給を作るときに4テーブルを追加する。カラムはそのときに決める。

| テーブル | 役割 |
| --- | --- |
| t_leave_requests（休暇申請） | t_requests の子。休暇の種類、日付、半休かどうか |
| t_paid_leave_grants（有給付与） | 付与日、付与日数、有効期限（付与から2年） |
| t_paid_leave_usages（有給消化） | どの付与分を、どの休暇申請で何日使ったか。古い付与から消化する |
| t_employment_periods（在籍期間） | 再雇用の前後の在籍期間。勤続年数と有給付与日数の計算に使う |
