package attendance

import (
	"errors"
)

var (
	ErrClockOutBeforeClockIn = errors.New("退勤時刻は出勤時刻より後にしてください")
	ErrNegativeBreak         = errors.New("休憩時間は0分以上にしてください")
	ErrBreakTooLong          = errors.New("休憩時間が勤務時間を超えています	")
)
