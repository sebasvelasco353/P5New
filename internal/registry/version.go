// Package registry manages the connection to the npm registry to get the latest version of the library
package registry

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"strconv"
	"strings"
	"time"
)

type registryResponse struct {
	Version string `json:"version"`
}

func fetchFromRegistry(ctx context.Context, url string) (data registryResponse, err error) {
	ctx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return registryResponse{}, err
	}
	res, err := http.DefaultClient.Do(req)
	if err != nil {
		return registryResponse{}, err
	}
	defer res.Body.Close()
	if res.StatusCode != http.StatusOK {
		return registryResponse{}, errors.New("unexpected status: " + res.Status)
	}
	err = json.NewDecoder(res.Body).Decode(&data)
	if err != nil {
		return registryResponse{}, err
	}
	return data, nil
}

func ValidateVersionOverride(ctx context.Context, version string) error {
	url := "https://registry.npmjs.org/p5/" + version
	values := strings.Split(version, ".")
	major, err := strconv.Atoi(values[0])
	if err != nil {
		return err
	}
	if major < 2 {
		return errors.New("p5 version must be 2.0.0 or newer")
	}
	_, err = fetchFromRegistry(ctx, url)
	if err != nil {
		return errors.New("the specified p5 version does not exist")
	}

	return nil
}

func GetP5Version(ctx context.Context) (version string, isFallback bool) {
	url := "https://registry.npmjs.org/p5/latest"
	version = "2.0.0"
	isFallback = true
	data, err := fetchFromRegistry(ctx, url)
	if err != nil {
		return version, isFallback
	}

	return data.Version, false
}
