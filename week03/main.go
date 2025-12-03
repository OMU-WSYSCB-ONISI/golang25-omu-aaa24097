package main

import (
	"fmt"
	"net/http"
	"math/rand"
	"time"
)

func main() {
	fmt.Println("Week 03 課題")

	http.HandleFunc("/fortune", fortunehandler)
	err := http.ListenAndServe(":8080", nil)
	if err != nil {
		fmt.Printf("サーバー起動エラー: %v\n", err)
	}
}
func fortunehandler(w http.ResponseWriter, r *http.Request) {
	seed := time.Now().UnixNano()
	d := rand.New(rand.NewSource(seed))
	var fortune =[5]string{"凶", "吉", "中吉", "大吉", "大大吉"}
	var index = d.Int31n(int32(len(fortune)))
  	fmt.Fprintln(w,"今日の運勢は", fortune[index], "です")
}
