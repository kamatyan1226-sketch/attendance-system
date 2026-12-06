package attendance

import (
	"time"
)

// CalcWorkMinutes は、出勤時刻・退勤時刻・休憩時間（分）から実労働時間（分）を計算する。
// 次の場合はエラーを返す。
//   - 退勤時刻が出勤時刻より前（ErrClockOutBeforeClockIn）
//   - 休憩時間がマイナス（ErrNegativeBreak）
//   - 休憩時間が勤務時間より長い（ErrBreakTooLong）
func CalcWorkMinutes(clockIn time.Time, clockOut time.Time, breakTime int) (int, error) {
	if clockIn.After(clockOut) {
		return 0, ErrClockOutBeforeClockIn
	}

	if breakTime < 0 {
		return 0, ErrNegativeBreak
	}
	diff := int(clockOut.Sub(clockIn).Minutes())
	if diff < breakTime {
		return 0, ErrBreakTooLong
	}
	return diff - breakTime, nil
}
