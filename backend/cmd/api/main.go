package main

import (
	"fmt"
	"time"

	"github.com/kamatyan1226-sketch/attendance-system/backend/internal/domain/attendance"
)

func main() {
	jst, err := time.LoadLocation("Asia/Tokyo")
	if err != nil {
		fmt.Println("タイムゾーンの読み込みに失敗:", err)
		return
	}

	clockIn := time.Date(2026, 12, 1, 9, 0, 0, 0, jst)
	clockOut := time.Date(2026, 12, 1, 19, 30, 0, 0, jst)

	minutes, err := attendance.CalcWorkMinutes(clockIn, clockOut, 60)
	if err != nil {
		fmt.Println("エラー:", err)
		return
	}
	fmt.Println("実労働時間（分）:", minutes)
}
