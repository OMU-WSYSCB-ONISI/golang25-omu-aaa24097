package main
import (
  "fmt"
  "net/http"
  "net/http/httputil"
)


func main() {
  const url = "https://github.com/OMU-WSYSCB-ONISI/golang25-omu-aaa24097"

  req, _ := http.NewRequest("GET", url, nil)

  dump, _ := httputil.DumpRequestOut(req, true)
  fmt.Printf("%s", dump)

  client := new(http.Client)
  resp, _ := client.Do(req)

  dumpResp, _ := httputil.DumpResponse(resp, true)
  fmt.Printf("%s", dumpResp)
}
