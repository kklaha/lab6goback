package main

import (
	"bufio"
	"fmt"
	"lab6bakc/datab"
	"lab6bakc/form"
	"net/http"
	"net/http/cgi"
	"os"
	"strings"
)

func loadEnv(filename string) {
	file, err := os.Open(filename)
	if err != nil {
		return
	}
	defer file.Close()

	scanner := bufio.NewScanner(file)
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		parts := strings.SplitN(line, "=", 2)
		if len(parts) == 2 {
			key := strings.TrimSpace(parts[0])
			value := strings.TrimSpace(parts[1])
			os.Setenv(key, value)
		}
	}
}

func main() {
	loadEnv("/home/u82188/www/lab6/cgi-bin/.env")

	DB, err := datab.ConnectToDB()
	if err != nil {
		fmt.Println("Status: 500 Internal Server Error")
		fmt.Println("Content-Type: text/plain; charset=utf-8")
		fmt.Println()
		fmt.Printf("DB connection failed: %v\n", err)
		return
	}
	defer DB.Close()

	mux := http.NewServeMux()

	mux.HandleFunc("/admin", form.AdminHandler(DB))
	mux.HandleFunc("/lab6/cgi-bin/cookie.cgi/admin", form.AdminHandler(DB)) // На случай полного пути
	mux.HandleFunc("/", form.FormHandler(DB))

	if err := cgi.Serve(nil); err != nil {
		fmt.Println("Status: 500 Internal Server Error")
		fmt.Println("Content-Type: text/plain")
		fmt.Println()
		fmt.Println("CGI error:", err)
	}

}
