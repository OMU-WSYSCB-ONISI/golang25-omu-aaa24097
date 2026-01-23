package main

import (
	"encoding/json"
	"fmt"
	"html"
	"net/http"
	"os"
	"path/filepath" // ディレクトリ操作用に追加
	"runtime"
	"time"
	"strconv"
)

const logFile = "public/logs.json" // データの保存先 --- (*1)

// Log 掲示板に保存するデータを構造体で定義 --- (*2)
type Log struct {
	ID    int    `json:"id"`
	Name  string `json:"name"`
	Body  string `json:"body"`
	CTime int64  `json:"ctime"`
}

func main() {
	fmt.Printf("Go version: %s\n", runtime.Version())

	// 修正: データを保存するディレクトリが存在しない場合は作成する
	dir := filepath.Dir(logFile)
	if err := os.MkdirAll(dir, 0755); err != nil {
		fmt.Printf("Failed to create directory: %v\n", err)
		return
	}

	http.Handle("/", http.FileServer(http.Dir("public/")))
	http.HandleFunc("/hello", hellohandler)
	http.HandleFunc("/bbs", showHandler)
	http.HandleFunc("/write", writeHandler)
	http.HandleFunc("/delete", deleteHandler)

	fmt.Println("Launch server at http://localhost:8080 ...")
	if err := http.ListenAndServe(":8080", nil); err != nil {
		fmt.Printf("Failed to launch server: %v", err)
	}
}

func hellohandler(w http.ResponseWriter, r *http.Request) {
	fmt.Fprintf(w, "こんにちは from Codespace !")
}

// 書き込みログを画面に表示する --- (*6)
func showHandler(w http.ResponseWriter, r *http.Request) {
	// ログを読み出してHTMLを生成 --- (*7)
	htmlLog := ""
	logs := loadLogs() // データを読み出す
	for _, i := range logs {
		htmlLog += fmt.Sprintf(
			"<p>(%d) <span>%s</span>: %s --- %s<a href='/delete?id=%d'>[削除]</a></p>",
			i.ID,
			html.EscapeString(i.Name),
			html.EscapeString(i.Body),
			time.Unix(i.CTime, 0).Format("2006/1/2 15:04"),
			i.ID,)
	}
	// HTML全体を出力 --- (*8)
	htmlBody := "<html><head><style>" +
		"p { border: 1px solid silver; padding: 1em;} " +
		"span { background-color: #eef; } " +
		"</style></head><body><h1>BBS</h1>" +
		getForm() + htmlLog + "</body></html>"
	if _, err := w.Write([]byte(htmlBody)); err != nil {
        fmt.Printf("Response write error: %v\n", err)
    }
}

// フォームから送信された内容を書き込み --- (*9)
func writeHandler(w http.ResponseWriter, r *http.Request) {
	// 修正: エラーチェックを追加
	if err := r.ParseForm(); err != nil {
		http.Error(w, "Form parsing failed", http.StatusBadRequest)
		return
	}

	var log Log
	// 修正: r.Form["key"][0] はデータがないとパニックになるため、
	// 安全な r.FormValue を使用（データがない場合は空文字が返る）
	log.Name = r.FormValue("name")
	log.Body = r.FormValue("body")

	if log.Name == "" {
		log.Name = "名無し"
	}

	// 本文が空の場合は保存しないなどの処理も可能ですが、
	// ここでは元の挙動に合わせてそのまま進めます

	logs := loadLogs() // 既存のデータを読み出し --- (*11)
	log.ID = len(logs) + 1
	log.CTime = time.Now().Unix()
	logs = append(logs, log)             // 追記 --- (*12)
	saveLogs(logs)                       // 保存
	http.Redirect(w, r, "/bbs", 302) // リダイレクト --- (*13)
}

func deleteHandler(w http.ResponseWriter, r *http.Request) {
    //URLの ?id=XX からIDを取得する
    idStr := r.URL.Query().Get("id")

    //文字列のIDを数字(int)に変換する
    id, err := strconv.Atoi(idStr)
    if err != nil {
        http.Error(w, "IDが無効です", http.StatusBadRequest)
        return
    }

    //データを読み込む
    logs := loadLogs()

    //指定されたID以外を残す（新しいスライスを作る）
    var newLogs []Log
    for _, log := range logs {
        if log.ID != id {
            newLogs = append(newLogs, log)
        }
    }

    //保存
    saveLogs(newLogs)
    http.Redirect(w, r, "/bbs", http.StatusFound)
}

// 書き込みフォームを返す --- (*14)
func getForm() string {
	return "<div><form action='/write' method='get'>" +
		"名前: <input type='text' name='name'><br>" +
		"本文: <input type='text' name='body' style='width:30em;'><br>" +
		"<input type='submit' value='書込'>" +
		"</form></div><hr>"
}

// ファイルからログファイルの読み込み --- (*15)
func loadLogs() []Log {
	// ファイルを開く
	text, err := os.ReadFile(logFile)
	if err != nil {
		// ファイルがない場合は空のログを返す（エラーではないとみなす）
		return make([]Log, 0)
	}
	// JSONをパース --- (*16)
	var logs []Log
	if err := json.Unmarshal([]byte(text), &logs); err != nil {
		// 修正: JSON形式がおかしい場合のエラーログを出力
		fmt.Printf("JSON Unmarshal error: %v\n", err)
		return make([]Log, 0)
	}
	return logs
}

// ログファイルの書き込み --- (*17)
func saveLogs(logs []Log) {
	// JSONにエンコード
	bytes, err := json.Marshal(logs)
	if err != nil {
		fmt.Printf("JSON Marshal error: %v\n", err)
		return
	}
	// ファイルへ書き込む
	// 修正: 書き込みエラーをチェック
	if err := os.WriteFile(logFile, bytes, 0644); err != nil {
		fmt.Printf("Failed to write log file: %v\n", err)
	}
}
