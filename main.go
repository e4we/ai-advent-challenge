package main

import (
	"bufio"
	"context"
	"fmt"
	"log"
	"os"
	"strings"
	"time"

	"github.com/anthropics/anthropic-sdk-go"
	"github.com/anthropics/anthropic-sdk-go/option"
)

func main() {
	apiKey := os.Getenv("ANTHROPIC_API_KEY")
	if apiKey == "" {
		fmt.Fprintln(os.Stderr, "ANTHROPIC_API_KEY is not set")
		os.Exit(1)
	}

	client := anthropic.NewClient(option.WithAPIKey(apiKey))

	var prompt string
	if len(os.Args) > 1 {
		prompt = strings.TrimSpace(strings.Join(os.Args[1:], " "))
	} else {
		scanner := bufio.NewScanner(os.Stdin)
		for {
			fmt.Print("Введите промпт: ")
			if !scanner.Scan() {
				log.Fatal("не удалось прочитать ввод")
			}
			prompt = strings.TrimSpace(scanner.Text())
			if prompt != "" {
				break
			}
		}
	}

	ctx, cancel := context.WithTimeout(context.Background(), 60*time.Second)
	defer cancel()

	message, err := client.Messages.New(ctx, anthropic.MessageNewParams{
		MaxTokens: 1024,
		Messages: []anthropic.MessageParam{
			anthropic.NewUserMessage(anthropic.NewTextBlock(prompt)),
		},
		Model: anthropic.ModelClaudeSonnet4_5_20250929,
	})
	if err != nil {
		log.Fatal(err)
	}

	for _, block := range message.Content {
		switch v := block.AsAny().(type) {
		case anthropic.TextBlock:
			fmt.Print(v.Text)
		}
	}
	fmt.Println()
}
