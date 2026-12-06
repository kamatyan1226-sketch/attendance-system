package attendance

import (
	"errors"
	"testing"
	"time"
)

// jstTime は、テストで使う日本時間の日時を作る。
// テストケースの表を短く保つため、日付と時分だけを受け取る。
func jstTime(t *testing.T, day int, hour int, minute int) time.Time {
	// t.Helper を呼ぶと、失敗したときの行番号がこの関数ではなく呼び出し元になる
	t.Helper()

	jst, err := time.LoadLocation("Asia/Tokyo")
	if err != nil {
		t.Fatalf("タイムゾーンの読み込みに失敗: %v", err)
	}
	return time.Date(2026, 12, day, hour, minute, 0, 0, jst)
}

func TestCalcWorkMinutes(t *testing.T) {
	tests := []struct {
		name         string
		clockIn      time.Time
		clockOut     time.Time
		breakMinutes int
		wantMinutes  int
		wantErr      error
	}{
		// 正常系
		{
			name:         "定時勤務（9:00〜18:00、休憩60分）",
			clockIn:      jstTime(t, 1, 9, 0),
			clockOut:     jstTime(t, 1, 18, 0),
			breakMinutes: 60,
			wantMinutes:  480,
		},
		{
			name:         "残業あり（9:00〜21:30、休憩60分）",
			clockIn:      jstTime(t, 1, 9, 0),
			clockOut:     jstTime(t, 1, 21, 30),
			breakMinutes: 60,
			wantMinutes:  690,
		},
		{
			name:         "休憩なし（9:00〜13:00）",
			clockIn:      jstTime(t, 1, 9, 0),
			clockOut:     jstTime(t, 1, 13, 0),
			breakMinutes: 0,
			wantMinutes:  240,
		},
		{
			// 要件定義：日をまたぐ勤務は出勤した日の勤務として扱う
			name:         "日をまたぐ夜勤（22:00〜翌7:00、休憩60分）",
			clockIn:      jstTime(t, 1, 22, 0),
			clockOut:     jstTime(t, 2, 7, 0),
			breakMinutes: 60,
			wantMinutes:  480,
		},

		// 境界値
		{
			name:         "出勤と退勤が同時刻",
			clockIn:      jstTime(t, 1, 9, 0),
			clockOut:     jstTime(t, 1, 9, 0),
			breakMinutes: 0,
			wantMinutes:  0,
		},
		{
			name:         "休憩が勤務時間とちょうど同じ",
			clockIn:      jstTime(t, 1, 9, 0),
			clockOut:     jstTime(t, 1, 10, 0),
			breakMinutes: 60,
			wantMinutes:  0,
		},

		// 異常系
		{
			name:         "退勤が出勤より前",
			clockIn:      jstTime(t, 1, 18, 0),
			clockOut:     jstTime(t, 1, 9, 0),
			breakMinutes: 60,
			wantErr:      ErrClockOutBeforeClockIn,
		},
		{
			name:         "休憩がマイナス",
			clockIn:      jstTime(t, 1, 9, 0),
			clockOut:     jstTime(t, 1, 18, 0),
			breakMinutes: -1,
			wantErr:      ErrNegativeBreak,
		},
		{
			name:         "休憩が勤務時間より1分長い",
			clockIn:      jstTime(t, 1, 9, 0),
			clockOut:     jstTime(t, 1, 10, 0),
			breakMinutes: 61,
			wantErr:      ErrBreakTooLong,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			gotMinutes, err := CalcWorkMinutes(tt.clockIn, tt.clockOut, tt.breakMinutes)

			// errors.Is を使うのは、将来エラーを %w で包んで返すようにしても比較が壊れないようにするため
			if !errors.Is(err, tt.wantErr) {
				t.Fatalf("CalcWorkMinutes() err = %v, want %v", err, tt.wantErr)
			}
			if gotMinutes != tt.wantMinutes {
				t.Errorf("CalcWorkMinutes() = %d, want %d", gotMinutes, tt.wantMinutes)
			}
		})
	}
}
