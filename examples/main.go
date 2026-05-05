package main

import (
	"fmt"

	"github.com/LucaLucareli/lru-cache-study/internal/cache"
)

func main() {
	fmt.Println("LRU Cache Demo")

	lru := cache.NewLRUCache(2)

  fmt.Println("\nAdicionando:")
	lru.Put(1, 10)
	fmt.Println("PUT(1, 10)")

	lru.Put(2, 20)
	fmt.Println("PUT(2, 20)")

	fmt.Println("\nBuscando chave 1:")
	fmt.Printf("GET(1) => %d\n", lru.Get(1))

	fmt.Println("\nAdicionando novo item:")
	lru.Put(3, 30)
	fmt.Println("PUT(3, 30)")

	fmt.Println("\nBuscando chave 2:")
	fmt.Printf("GET(2) => %d\n", lru.Get(2))

	fmt.Println("\nBuscando chave 3:")
	fmt.Printf("GET(3) => %d\n", lru.Get(3))

	fmt.Println("\nBuscando chave 1:")
	fmt.Printf("GET(1) => %d\n", lru.Get(1))

	fmt.Println("\nExecução finalizada")
}
