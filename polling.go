package main

import (
	"context"
	"errors"
	"fmt"
	"time"
)

// PollingMessages logs in and streams push messages via onMessages. It is
// shared by both the native driver (main_native.go) and the wasm entrypoint
// (main_js.go); onConnect, when non-nil, is handed the connected client so
// the js side can keep it around for PushMessage. onError reports the
// Chinese, user-facing failure text.
func PollingMessages(account string, password string, revokeOthers bool, board string, article string, debug bool,
	onConnect func(*PttClient), onMessages func([]Message), onError func(string)) {
	ctx, cancel := context.WithTimeout(context.Background(), time.Minute)
	defer cancel()

	ptt := NewPttClient(ctx)
	ptt.Debug = debug
	err := ptt.Connect()
	if err != nil {
		onError("連線 PTT 失敗")
		return
	}
	defer ptt.Close()

	if onConnect != nil {
		onConnect(ptt)
	}

	err = ptt.Login(account, password, revokeOthers)
	if err != nil {
		if errors.Is(err, AuthError) {
			onError("密碼不對或無此帳號")
		} else if errors.Is(err, NotFinishArticleError) {
			onError("有文章尚未完成，請先登入後暫存或捨棄再使用 PTT Chat")
		} else if errors.Is(err, PttOverloadError) {
			onError("系統過載, 請稍後再來")
		} else {
			onError("登入失敗")
		}
		return
	}

	err = ptt.PullMessages(board, article, onMessages)
	if err != nil {
		if errors.Is(err, WrongArticleIdError) {
			onError("找不到這個文章代碼(AID)，可能是文章已消失，或是你找錯看板了")
		} else if errors.Is(err, context.DeadlineExceeded) {
			onError("DEADLINE_EXCEEDED")
		} else {
			onError("發生非預期的錯誤，請重試並確認資料填入正確")
		}
	}
}

func logError(msg string, e error) {
	fmt.Println(msg, e)
}
