package main

import (
	"bufio"
	"context"
	"fmt"
	"mine_game/company"
	"mine_game/minehttp"
	"mine_game/miners"
	"os"
	"strings"
)

func main() {
	ctx, ctxCancel := context.WithCancel(context.Background())
	coalChannel := make(chan miners.Coal)

	mineCompany := company.NewCompany(ctx, ctxCancel, coalChannel)
	handlers := minehttp.NewMineHandlers(mineCompany)
	server := minehttp.NewMineHttpServer(handlers)

	go func() {
		for {
			reader := bufio.NewReader(os.Stdin)
			input, _ := reader.ReadString('\n')
			input = strings.TrimSpace(input)
			if input == "exit" {
				break
			}
		}
	}()

	if err := server.StartServer(":5555"); err != nil {
		fmt.Println(err)
	}
}
