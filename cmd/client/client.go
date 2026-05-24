package main

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"os"
	"time"
)

func main() {
	ctx := context.Background()

	client := QuoteClient{
		baseURL:  "http://localhost:8080",
		filename: "cotacao.txt",
	}

	quote, err := client.GetQuote(ctx)
	if err != nil {
		log.Fatal(err)
	}

	if err := client.SaveQuote(ctx, quote); err != nil {
		log.Fatal(err)
	}
}

type QuoteClient struct {
	baseURL  string
	filename string
}

type Quote struct {
	Bid string `json:"bid"`
}

func (c QuoteClient) GetQuote(ctx context.Context) (Quote, error) {
	ctx, cancel := context.WithTimeout(ctx, 300*time.Millisecond)
	defer cancel()

	url := fmt.Sprintf("%s/cotacao", c.baseURL)
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return Quote{}, fmt.Errorf("new quote request: %w", err)
	}

	res, err := http.DefaultClient.Do(req)
	if err != nil {
		return Quote{}, fmt.Errorf("calling quote API: %w", err)
	}
	defer res.Body.Close()

	var quote Quote
	if err := json.NewDecoder(res.Body).Decode(&quote); err != nil {
		return Quote{}, fmt.Errorf("decode quote response: %w", err)
	}

	return quote, nil
}

func (c QuoteClient) SaveQuote(ctx context.Context, quote Quote) error {
	file, err := os.Create(c.filename)
	if err != nil {
		return fmt.Errorf("create file: %w", c.filename, err)
	}

	content := fmt.Sprintf("Dólar: %s\n", quote.Bid)
	if _, err := file.Write([]byte(content)); err != nil {
		return fmt.Errorf("write quote: %w", err)
	}

	return nil
}
