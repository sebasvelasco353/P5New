// Package registry manages the connection to the npm registry to get the latest version of the library
package registry

import (
	"context"
	"encoding/json"
	"net/http"
	"time"
)

type registryResponse struct {
	Version string `json:"version"`
}

func GetP5Version(ctx context.Context) (version string, isFallback bool) {
	var data registryResponse
	url := "https://registry.npmjs.org/p5/latest"
	version = "2.0.0"
	isFallback = true

	ctx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return version, isFallback
	}
	res, err := http.DefaultClient.Do(req)
	if err != nil {
		return version, isFallback
	}
	defer res.Body.Close()
	if res.StatusCode != http.StatusOK {
		return version, isFallback
	}
	err = json.NewDecoder(res.Body).Decode(&data)
	if err != nil {
		return version, isFallback
	}

	return data.Version, false
}
