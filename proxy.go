package main

import (
	"bytes"
	"fmt"
	"io"
	"net/http"
	"os"
	"regexp"
	"strconv"
	"time"
)

var proxy_api_key = os.Getenv("PROXY_API_KEY")
var google_api_key = os.Getenv("GEMINI_API_KEY")
var model_regex = regexp.MustCompile(`/v1beta/models/([^:]+):generateContent`)
var client = &http.Client{
	Timeout: 300 * time.Second,
}

const port = 7860

func main() {
	http.HandleFunc("/", googleRequest)

	err := http.ListenAndServe(":"+strconv.Itoa(port), nil)
	if err != nil {
		fmt.Println(err)
	}
}

func googleRequest(w http.ResponseWriter, r *http.Request) {
	defer r.Body.Close()
	if r.URL.Query().Get("key") == proxy_api_key {
		println(r.URL.Path)
		if r.URL.Path == "/v1beta/models" {
			resp, err := client.Get("https://generativelanguage.googleapis.com/v1beta/models?key=" + google_api_key)
			if err != nil {
				println("[proxy->google, request]: error")
				return
			}
			defer resp.Body.Close()
			body_bytes, err := io.ReadAll(resp.Body)
			if err != nil {
				println("[proxy->google, parse_body]: error")
				return
			}
			body_string := string(body_bytes)
			io.WriteString(w, body_string)
		} else if model_regex.MatchString(r.URL.Path) {
			w.Header().Add("content-type", "application/json; charset=UTF-8")
			matches := model_regex.FindStringSubmatch(r.URL.Path)
			if len(matches) < 2 {
				http.Error(w, "400", http.StatusBadRequest)
				return
			}
			body_bytes1, err := io.ReadAll(r.Body)
			if err != nil {
				println("[user->proxy, parse_body]: error")
				return
			}
			body_reader := bytes.NewBuffer(body_bytes1)
			post_string := "https://generativelanguage.googleapis.com/v1beta/models/" + matches[1] + ":generateContent?key=" + google_api_key
			resp, err := client.Post(post_string, "application/json", body_reader)
			if err != nil {
				println("[proxy->google, request]: error")
				return
			}
			fmt.Printf("Status Code (int): %d\n", resp.StatusCode)
			defer resp.Body.Close()
			body_bytes2, err := io.ReadAll(resp.Body)
			if err != nil {
				println("[proxy->google, parse_body]: error")
				return
			}
			body_string := string(body_bytes2)
			println(body_string)
			io.WriteString(w, body_string)
		} else {
			http.Error(w, "404", http.StatusNotFound)
		}
	} else if r.URL.Path == "/" {
		io.WriteString(w, "listening...")
	} else {
		http.Error(w, "403", http.StatusForbidden)
	}
}
