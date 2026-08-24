package main

import (
	"bufio"
	"final_project/pkg/api"
	"final_project/pkg/db"
	"fmt"
	"net/http"
	"os"
	"strings"
)

func main() {
	loadEnvFile(".env")

	dbFile := os.Getenv("TODO_DBFILE")
	if dbFile == "" {
		fmt.Println("TODO_DBFILE is not set")
		return
	}

	err := db.Init(dbFile)

	if err != nil {
		fmt.Println("Error initializing database:", err)
		return
	}

	port := os.Getenv("TODO_PORT")
	if port == "" {
		fmt.Println("TODO_PORT is not set")
		return
	}
	webDir := http.Dir("./web")
	http.Handle("/", http.FileServer(webDir))

	api.Init()

	err = http.ListenAndServe(":"+port, nil)
	if err != nil {
		fmt.Println(err)
	}
}

func loadEnvFile(path string) {
	file, err := os.Open(path)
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

		key, value, ok := strings.Cut(line, "=")
		if !ok {
			continue
		}
		key = strings.TrimSpace(key)
		value = strings.Trim(strings.TrimSpace(value), `"'`)
		if key == "" {
			continue
		}
		if _, exists := os.LookupEnv(key); !exists {
			_ = os.Setenv(key, value)
		}
	}
}
