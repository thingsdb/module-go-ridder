package main

import (
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"
	"net/url"
	"time"
)

const (
	maxRetries = 3
	retryDelay = 5 * time.Second
)

type List struct {
	Name        string
	Description *string       `msgpack:"description"`
	Path        string        `msgpack:"path"`
	Params      [][2]string   `msgpack:"params"`
	Timeout     time.Duration `msgpack:"timeout"`
	Scope       string        `msgpack:"scope"`
	OnItem      *string       `msgpack:"on_item"`
	OnComplete  *string       `msgpack:"on_complete"`
	OnError     *string       `msgpack:"on_error"`
}

type LinksType struct {
	Self     string `json:"self"`
	Next     string `json:"next"`
	Previous string `json:"previous"`
	Find     string `json:"find"`
}

type ListContextType struct {
	Links       LinksType `json:"links"`
	RecordCount uint64    `json:"recordCount"`
}

type ListResponseType struct {
	ListContext ListContextType `json:"listcontext"`
	Data        []any           `json:"data"`
}

func (list *List) label() string {
	if list.Name != "" {
		return list.Name
	}
	if list.Description != nil && *list.Description != "" {
		return *list.Description
	}
	return list.Path
}

func (list *List) handleOnError(err error) {
	log.Printf("[%s] list processing error: %v", list.label(), err)
	if list.OnError != nil {
		vars := map[string]any{
			"error_msg": err.Error(),
		}
		if _, e := conn.QueryRaw(list.Scope, *list.OnError, vars); e != nil {
			log.Printf("[%s] failed to execute on_error callback: %v", list.label(), e)
		}
	}
}

func (list *List) handleOnItem(item any) {
	if list.OnItem != nil {
		vars := map[string]any{
			"item": item,
		}
		if _, e := conn.QueryRaw(list.Scope, *list.OnItem, vars); e != nil {
			log.Printf("[%s] failed to execute on_item callback: %v", list.label(), e)
		}
	}
}

func (list *List) handleOnComplete(totalProcessed uint64, recordCount uint64) {
	if list.OnComplete != nil {
		vars := map[string]any{
			"processed_count": totalProcessed,
			"record_count":    recordCount,
		}
		if _, e := conn.QueryRaw(list.Scope, *list.OnComplete, vars); e != nil {
			log.Printf("[%s] failed to execute on_complete callback: %v", list.label(), e)
		}
	}
}

func (list *List) fetchPage(client *http.Client, pageURL string) (*ListResponseType, error) {
	var lastErr error

	for attempt := 1; attempt <= maxRetries; attempt++ {
		req, err := http.NewRequest(http.MethodGet, pageURL, nil)
		if err != nil {
			return nil, fmt.Errorf("failed to build request for %s: %w", pageURL, err)
		}

		cfg.setHeader(req)

		res, err := client.Do(req)
		if err != nil {
			lastErr = fmt.Errorf("request to %s failed (attempt %d/%d): %w", pageURL, attempt, maxRetries, err)
			if attempt < maxRetries {
				log.Printf("[%s] %v; retrying in %s...", list.label(), lastErr, retryDelay)
				time.Sleep(retryDelay)
			}
			continue
		}

		body, readErr := io.ReadAll(res.Body)
		_ = res.Body.Close()

		if readErr != nil {
			lastErr = fmt.Errorf("failed to read response body from %s (attempt %d/%d): %w", pageURL, attempt, maxRetries, readErr)
			if attempt < maxRetries {
				log.Printf("[%s] %v; retrying in %s...", list.label(), lastErr, retryDelay)
				time.Sleep(retryDelay)
			}
			continue
		}

		if res.StatusCode == http.StatusTooManyRequests || res.StatusCode >= 500 {
			lastErr = fmt.Errorf("HTTP %d (%s) from %s (attempt %d/%d): %s",
				res.StatusCode, http.StatusText(res.StatusCode), pageURL, attempt, maxRetries, string(body))
			if attempt < maxRetries {
				log.Printf("[%s] %v; retrying in %s...", list.label(), lastErr, retryDelay)
				time.Sleep(retryDelay)
			}
			continue
		}

		if res.StatusCode < 200 || res.StatusCode >= 300 {
			return nil, fmt.Errorf("HTTP %d (%s) from %s: %s",
				res.StatusCode, http.StatusText(res.StatusCode), pageURL, string(body))
		}

		var response ListResponseType
		if err := json.Unmarshal(body, &response); err != nil {
			return nil, fmt.Errorf("failed to decode JSON from %s: %w", pageURL, err)
		}

		return &response, nil
	}

	return nil, lastErr
}

func (list *List) Process(uri *url.URL) {
	mux.RLock()
	defer mux.RUnlock()

	timeout := list.Timeout * time.Second
	if timeout <= 0 {
		timeout = 30 * time.Second
	}

	client := &http.Client{
		Timeout: timeout,
	}

	currentURI := *uri
	nextURL := currentURI.String()

	var totalProcessed uint64
	var recordCount uint64

	for nextURL != "" {
		response, err := list.fetchPage(client, nextURL)
		if err != nil {
			list.handleOnError(err)
			return
		}

		recordCount = response.ListContext.RecordCount

		for _, item := range response.Data {
			list.handleOnItem(item)
			totalProcessed++
		}

		if response.ListContext.Links.Next == nextURL {
			list.handleOnError(fmt.Errorf("pagination loop detected: `next` URL (%s) is identical to current URL", nextURL))
			return
		}

		nextURL = response.ListContext.Links.Next
	}

	list.handleOnComplete(totalProcessed, recordCount)

	if _, err := conn.Run(*cfg.SchemaScope, UnlockProcedure, nil); err != nil {
		log.Printf("Error: failed to unlock: %v\n", err)
	}
}
