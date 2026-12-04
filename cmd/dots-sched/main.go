package main

import (
	"flag"
	"fmt"
)

func main() {
	dot := flag.String("dot", "daily-brief", "persistent Dot identifier")
	budget := flag.Int("budget-min", 30, "time budget per background run in minutes")
	engine := flag.String("engine", "gpt-6.2-sol", "backing reasoning engine")
	flag.Parse()

	fmt.Printf("openai-dots-free | dot=%s | engine=%s | budget=%dm | container=ready\n", *dot, *engine, *budget)
}
