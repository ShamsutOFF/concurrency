package main

import (
	"encoding/json"
	"fmt"
	"math/rand/v2"
	"net/http"
)

func main() {
	router := http.NewServeMux()
	router.HandleFunc("/getrandom", getRandom)
	server := http.Server{
		Addr:    ":7777",
		Handler: router,
	}
	fmt.Println("Start listen on port 7777")
	if err := server.ListenAndServe(); err != nil {
		fmt.Println("Server error:", err)
	}
}

func getRandom(w http.ResponseWriter, req *http.Request) {
	num := randRange(1, 6)
	resp := map[string]int{"number": num}
	w.Header().Set("Content-Type", "application/json")
	if err := json.NewEncoder(w).Encode(resp); err != nil {
		fmt.Println("Encode error:", err)
	}
}

func randRange(min, max int) int {
	return rand.IntN(max-min+1) + min
}
