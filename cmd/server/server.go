package main

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"net/http"
	"time"

	_ "github.com/mattn/go-sqlite3"
)

func main() {
	client := QuoteClient{
		baseURL: "https://economia.awesomeapi.com.br",
	}

	db, err := sql.Open("sqlite3", "cotacao.db")
	if err != nil {
		panic(err)
	}

	if err := db.Ping(); err != nil {
		panic(err)
	}

	storage := QuoteStorage{
		db: db,
	}

	if err := storage.Migrate(context.Background()); err != nil {
		panic(err)
	}

	server := Server{
		client:  client,
		storage: storage,
	}

	http.HandleFunc("/cotacao", server.GetQuote)

	log.Printf("server listening on http://localhost:8080")
	log.Fatal(http.ListenAndServe(":8080", nil))
}

type Server struct {
	client  QuoteClient
	storage QuoteStorage
}

func (s Server) GetQuote(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()

	quote, err := s.client.GetQuote(ctx, "USD", "BRL")
	if err != nil {
		log.Printf("failed to get quote from API: %s", err)
		w.WriteHeader(http.StatusBadGateway)
		return
	}

	if err := s.storage.Store(ctx, quote); err != nil {
		log.Printf("failed to store quote in database: %s", err)
		w.WriteHeader(http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	if err := json.NewEncoder(w).Encode(quote); err != nil {
		log.Printf("failed to send response to client: %s", err)
		return
	}
}

type QuoteClient struct {
	baseURL string
}

type Quote struct {
	Code       string `json:"code"`
	CodeIn     string `json:"codeIn"`
	Name       string `json:"name"`
	High       string `json:"high"`
	Low        string `json:"low"`
	VarBid     string `json:"varBid"`
	PctChange  string `json:"pctChange"`
	Bid        string `json:"bid"`
	Ask        string `json:"ask"`
	Timestamp  string `json:"timestamp"`
	CreateDate string `json:"create_date"`
}

func (c QuoteClient) GetQuote(ctx context.Context, sourceCurrency, targetCurrency string) (Quote, error) {
	ctx, cancel := context.WithTimeout(ctx, 200*time.Millisecond)
	defer cancel()

	url := fmt.Sprintf("%s/json/last/%s-%s", c.baseURL, sourceCurrency, targetCurrency)

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return Quote{}, fmt.Errorf("new quote request: %w", err)
	}

	res, err := http.DefaultClient.Do(req)
	if err != nil {
		return Quote{}, fmt.Errorf("call quote API: %w", err)
	}
	defer res.Body.Close()

	result := make(map[string]Quote)
	if err := json.NewDecoder(res.Body).Decode(&result); err != nil {
		return Quote{}, fmt.Errorf("decode quote body: %w", err)
	}

	key := fmt.Sprintf("%s%s", sourceCurrency, targetCurrency)
	quote, ok := result[key]
	if !ok {
		return Quote{}, errors.New("quote not found")
	}

	return quote, nil
}

type QuoteStorage struct {
	db *sql.DB
}

func (s QuoteStorage) Migrate(ctx context.Context) error {
	log.Printf("running database migrations")

	const query = `
	CREATE TABLE IF NOT EXISTS quotes (
		code CHAR(3),
		code_in CHAR(3),
		name TEXT,
		high NUMERIC,
		low NUMERIC,
		var_bid NUMERIC,
		pct_change NUMERIC,
		bid NUMERIC,
		ask NUMERIC,
		timestamp BIGINT,
		create_date INTEGER,
		PRIMARY KEY (code, code_in, timestamp)
	)
	`
	if _, err := s.db.ExecContext(ctx, query); err != nil {
		return fmt.Errorf("failed to migrate database: %w", err)
	}

	log.Printf("database migrated successfully")

	return nil
}

func (s QuoteStorage) Store(ctx context.Context, quote Quote) error {
	ctx, cancel := context.WithTimeout(ctx, 10*time.Millisecond)
	defer cancel()

	const query = `
	INSERT INTO quotes (code, code_in, name, high, low, var_bid, pct_change, bid, ask, timestamp, create_date)
	VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11)
	ON CONFLICT (code, code_in, timestamp) DO NOTHING
	`
	stmt, err := s.db.PrepareContext(ctx, query)
	if err != nil {
		return fmt.Errorf("prepare insert quote query: %w", err)
	}

	_, err = stmt.ExecContext(ctx, quote.Code, quote.CodeIn, quote.Name, quote.High, quote.Low, quote.VarBid, quote.PctChange, quote.Bid, quote.Ask, quote.Timestamp, quote.CreateDate)
	if err != nil {
		return fmt.Errorf("exec insert quote query: %w", err)
	}

	return nil
}
