package main

import (
    "encoding/json"
    "fmt"
    "log"
    "net/http"
    "os"
    "time"
)

type LogEvent struct {
    Timestamp string `json:"timestamp"`
    Level     string `json:"level"`
    Service   string `json:"service"`
    Env       string `json:"env"`
    RequestID string `json:"request_id"`
    UserID    string `json:"user_id,omitempty"`
    Message   string `json:"message"`
    Method    string `json:"method"`
    Path      string `json:"path"`
    Status    int    `json:"status"`
}

func writeLog(event LogEvent) {
    file, err := os.OpenFile("logs/app.log", os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0644)
    if err != nil {
        log.Printf("failed to open log file: %v", err)
        return
    }
    defer file.Close()

    data, err := json.Marshal(event)
    if err != nil {
        log.Printf("failed to marshal log event: %v", err)
        return
    }

    _, _ = file.WriteString(string(data) + "\n")
}

func requestID(r *http.Request) string {
    id := r.Header.Get("X-Request-ID")
    if id == "" {
        id = fmt.Sprintf("req-%d", time.Now().UnixNano())
    }
    return id
}

func logRequest(r *http.Request, level, message string, status int, userID string) {
    writeLog(LogEvent{
        Timestamp: time.Now().Format(time.RFC3339),
        Level:     level,
        Service:   "go-backend",
        Env:       "local",
        RequestID: requestID(r),
        UserID:    userID,
        Message:   message,
        Method:    r.Method,
        Path:      r.URL.Path,
        Status:    status,
    })
}

func main() {
    _ = os.MkdirAll("logs", 0755)

    http.HandleFunc("/register", func(w http.ResponseWriter, r *http.Request) {
        logRequest(r, "INFO", "user registration completed", http.StatusCreated, "user-1001")
        w.WriteHeader(http.StatusCreated)
        _, _ = w.Write([]byte("registered\n"))
    })

    http.HandleFunc("/login", func(w http.ResponseWriter, r *http.Request) {
        logRequest(r, "INFO", "user login successful", http.StatusOK, "user-1001")
        _, _ = w.Write([]byte("login success\n"))
    })

    http.HandleFunc("/checkout", func(w http.ResponseWriter, r *http.Request) {
        logRequest(r, "ERROR", "payment provider timeout", http.StatusGatewayTimeout, "user-1001")
        w.WriteHeader(http.StatusGatewayTimeout)
        _, _ = w.Write([]byte("payment timeout\n"))
    })

    log.Println("Go backend running on http://localhost:8080")
    log.Fatal(http.ListenAndServe(":8080", nil))
}
