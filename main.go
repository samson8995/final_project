package main

import (
	"bufio"
	"fmt"
	"net/http"
	"os"
	"strings"

	"final_project/pkg/api"
	"final_project/pkg/db"
)

func main() {
	loadEnvFile(".env")

	dbFile := os.Getenv("TODO_DBFILE")
	if dbFile == "" {
		dbFile = "scheduler.db"
	}

	err := db.Init(dbFile)

	if err != nil {
		fmt.Println("Error initializing database:", err)
		return
	}
	defer db.Close()

	port := os.Getenv("TODO_PORT")
	if port == "" {
		port = "7540"
	}
	webDir := http.Dir("./web")
	http.Handle("/", http.FileServer(webDir))

	api.Init(os.Getenv("TODO_PASSWORD"))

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
