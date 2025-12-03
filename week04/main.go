package main

import (
	"fmt"
	"net/http"
	"time"
)

func main() {
	fmt.Println("Week 04 課題")
	http.HandleFunc("/info", infohandler)
	err := http.ListenAndServe(":8080", nil)
	if err != nil {
		fmt.Printf("サーバー起動エラー: %v\n", err)
	}
}

func infohandler(w http.ResponseWriter, r *http.Request) {
    now := time.Now()
    formattedTime := now.Format("15:04:05")

    userAgent := r.Header.Get("User-Agent")

    responseMessage := fmt.Sprintf(
        "今の時刻は%sで、利用しているブラウザは %s、ですね。",
        formattedTime,
        userAgent,
    )
    fmt.Fprintln(w, responseMessage)
}
