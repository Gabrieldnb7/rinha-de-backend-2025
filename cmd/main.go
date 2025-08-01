    package main

    import (
        "fmt"
        "net/http"
        "log"
        "rinhadebackend/internal/nosql" 
        "rinhadebackend/internal/api"
    )
    func main() {
        nosql.InitRedis()
        mux := http.NewServeMux()
        api.HandleRoutes(mux)        
        fmt.Println("Server running on :8080")
        log.Fatal(http.ListenAndServe(":8080", mux))
    }