package main

import "testing"

func TestParseMessage(t *testing.T) {
	tests := []struct {
		name, line, user, msg, time string
		wantErr                     bool
	}{
		{"long ip", "推 Tashaa: 都上餐桌料理完了還能是什麼進展？        111.251.187.193 09/28 07:35", "Tashaa", "都上餐桌料理完了還能是什麼進展？", "09/28 07:35", false},
		{"short ip", "→ starfishfish: 被賣好價碼的進展嗎？                  39.15.24.42 09/28 09:15", "starfishfish", "被賣好價碼的進展嗎？", "09/28 09:15", false},
		{"dashes and plus", "推 pttjoe: 開價 +1 ------------------------------   114.44.244.127 09/28 08:12", "pttjoe", "開價 +1 ------------------------------", "09/28 08:12", false},
		{"url", "→ q34355997: https://i.imgur.com/fT5EyCb.jpeg     123.193.170.217 09/28 10:59", "q34355997", "https://i.imgur.com/fT5EyCb.jpeg", "09/28 10:59", false},
		{"boo", "噓 JayceYen: 川普的話反著看就對了                    114.24.125.13 09/28 11:49", "JayceYen", "川普的話反著看就對了", "09/28 11:49", false},
		{"no ip", "推 blue820117: 匯款中                               09/28 12:33", "blue820117", "匯款中", "09/28 12:33", false},
		{"ipv6", "推 someone: hello   2001:b011:8001:1234::1 09/28 12:33", "someone", "hello", "09/28 12:33", false},
		{"message ends with number, no ip", "推 someone: 剩 3 個   09/28 12:33", "someone", "剩 3 個", "09/28 12:33", false},
		{"footer line", "  瀏覽 第 16/16 頁 (100%)  目前顯示: 第 311~333 行   (y)回應(X/%)推文 ", "", "", "", true},
		{"no timestamp", "→ someone: hello   1.2.3.4", "", "", "", true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			m, err := parseMessage([]byte(tt.line), 0)
			if (err != nil) != tt.wantErr {
				t.Fatalf("err = %v, wantErr %v", err, tt.wantErr)
			}
			if err != nil {
				return
			}
			if m.User != tt.user || m.Message != tt.msg || m.Time.Format("01/02 15:04") != tt.time {
				t.Errorf("got %q %q %s", m.User, m.Message, m.Time.Format("01/02 15:04"))
			}
		})
	}
}
