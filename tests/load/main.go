package main

import (
    "bytes"
    "encoding/json"
    "fmt"
    "net/http"
    "sync"
    "time"
)

func main() {
    url := "http://localhost:8080/tasks"
    n := 100
    var wg sync.WaitGroup
    start := time.Now()

    for i := 0; i < n; i++ {
        wg.Add(1)
        go func(i int) {
            defer wg.Done()
            body := map[string]string{
                "title":       fmt.Sprintf("Task %d", i),
                "description": "load test",
            }
            data, _ := json.Marshal(body)
            resp, err := http.Post(url, "application/json", bytes.NewReader(data))
            if err != nil {
                fmt.Printf("Error: %v\n", err)
                return
            }
            resp.Body.Close()
        }(i)
    }
    wg.Wait()
    elapsed := time.Since(start)
    fmt.Printf("Created %d tasks in %s\n", n, elapsed)
}