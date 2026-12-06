package attendance

import (
	"time"
)

// 税込み金額を計算する。引数の型は名前の後ろに書く
func CalcWorkMinutes(start_time time.Time, end_time time.Time, break_time int) (int, error) {
	// 出勤時間が退勤時間より後の場合
	if start_time.After(end_time) {
		return 0, ErrClockOutBeforeClockIn
	}

	if break_time < 0 {
		return 0, ErrNegativeBreak
	}

	if int(end_time.Sub(start_time).Minutes()) < break_time {
		return 0, ErrBreakTooLong
	}
	return int(end_time.Sub(start_time).Minutes()) - break_time, nil
}
