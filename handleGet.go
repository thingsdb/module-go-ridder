package main

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"time"

	timod "github.com/thingsdb/go-timod/v2"
)

func handleGet(pid uint16, get *request) {

	if get.Path == nil {
		timod.WriteEx(
			pid,
			timod.ExBadData,
			"Error: missing `path` in request")
		return
	}

	params := url.Values{}

	reqURL, err := url.Parse(*cfg.RidderBaseUrl + *get.Path)
	if err != nil {
		timod.WriteEx(
			pid,
			timod.ExBadData,
			fmt.Sprintf("Error: Failed to parse URL (%s)", err))
		return
	}

	for i := 0; i < len(get.Params); i++ {
		param := get.Params[i]
		key, value := param[0], param[1]
		params.Set(key, value)
	}

	reqURL.RawQuery = params.Encode()

	req, err := http.NewRequest("GET", reqURL.String(), nil)
	if err != nil {
		timod.WriteEx(
			pid,
			timod.ExBadData,
			fmt.Sprintf("Error: Failed to create HTTP request (%s)", err))
		return
	}

	cfg.setHeader(req)

	client := &http.Client{
		Timeout: 30 * time.Second,
	}

	res, err := client.Do(req)
	if err != nil {
		timod.WriteEx(
			pid,
			timod.ExOperation,
			fmt.Sprintf("Error: Failed to do the HTTP request (%s)", err))
		return
	}
	defer func() {
		_ = res.Body.Close()
	}()

	body, err := io.ReadAll(res.Body)
	if err != nil {
		timod.WriteEx(
			pid,
			timod.ExBadData,
			fmt.Sprintf("Error: Failed to read bytes from HTTP response (%s)", err))
		return
	}

	if res.StatusCode < 200 || res.StatusCode >= 300 {
		timod.WriteEx(
			pid,
			timod.ExOperation,
			fmt.Sprintf("Error: HTTP %d (%s): %s", res.StatusCode, http.StatusText(res.StatusCode), string(body)))
		return
	}

	var response any
	if err := json.Unmarshal(body, &response); err != nil {
		timod.WriteEx(
			pid,
			timod.ExBadData,
			fmt.Sprintf("Error: Failed to unpack JSON response (%s)", err))
		return
	}

	timod.WriteResponse(pid, &response)
}
