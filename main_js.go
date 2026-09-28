//go:build js

package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"syscall/js"
)

// ptt is the client connected by the most recent pollingMessages call; the
// JS-exposed pushMessage reuses it since a wasm page holds one PTT session
// at a time.
var ptt *PttClient

func main() {
	done := make(chan int, 0)
	js.Global().Set("pollingMessages", js.FuncOf(pollingMessagesJs))
	js.Global().Set("pushMessage", js.FuncOf(pushMessageJs))
	<-done
}

func pollingMessagesJs(this js.Value, args []js.Value) interface{} {
	account := args[0].String()
	password := args[1].String()
	revokeOthers := args[2].Bool()
	board := args[3].String()
	article := args[4].String()
	callback := args[5]
	reject := args[6]
	debug := args[7].Bool()

	go func() {
		defer func() {
			if r := recover(); r != nil {
				fmt.Println(r)
				reject.Invoke(fmt.Sprint(r))
			}
		}()

		PollingMessages(account, password, revokeOthers, board, article, debug,
			func(p *PttClient) { ptt = p },
			func(messages []Message) {
				data, err := json.Marshal(messages)
				if err != nil {
					logError("marshal json failed", err)
					return
				}
				callback.Invoke(string(data))
			},
			func(msg string) { reject.Invoke(msg) },
		)
	}()
	return nil
}

func pushMessageJs(this js.Value, args []js.Value) interface{} {
	message := args[0].String()
	reject := args[1]
	go pushMessage(message, reject)
	return nil
}

func pushMessage(message string, reject js.Value) {
	defer func() {
		if r := recover(); r != nil {
			fmt.Println(r)
			reject.Invoke(fmt.Sprint(r))
		}
	}()

	if ptt == nil {
		reject.Invoke("尚未登入 PTT")
		return
	}
	err := ptt.PushMessage(message)
	if err != nil {
		fmt.Println(err)
		if errors.Is(err, MsgEncodeError) {
			reject.Invoke(MsgEncodeError.Error())
			return
		}
		reject.Invoke("推文失敗")
	}
}
