package main

import (
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strings"
)

// modelRoot is where pretrained models are downloaded from when they are not
// in the cache yet.
const modelRoot = "https://dl.fbaipublicfiles.com/demucs/"

// fetchModel returns the path of a pretrained model, downloading it into the
// cache directory when it is not there yet.
func fetchModel(name, cache string) (string, error) {
	if name == "" {
		return "", fmt.Errorf("no model given")
	}
	if strings.ContainsAny(name, "/\\") {
		return "", fmt.Errorf("invalid model name %q", name)
	}
	path := filepath.Join(cache, name+".safetensors")
	if _, err := os.Stat(path); err == nil {
		return path, nil
	}
	if err := os.MkdirAll(cache, 0o755); err != nil {
		return "", err
	}
	url := modelRoot + name + ".safetensors"
	response, err := http.Get(url)
	if err != nil {
		return "", fmt.Errorf("downloading %s: %w", url, err)
	}
	defer response.Body.Close()
	if response.StatusCode != http.StatusOK {
		return "", fmt.Errorf("downloading %s: %s", url, response.Status)
	}
	temp, err := os.CreateTemp(cache, name+".*.part")
	if err != nil {
		return "", err
	}
	defer os.Remove(temp.Name())
	if _, err := io.Copy(temp, response.Body); err != nil {
		temp.Close()
		return "", fmt.Errorf("downloading %s: %w", url, err)
	}
	if err := temp.Close(); err != nil {
		return "", err
	}
	if err := os.Rename(temp.Name(), path); err != nil {
		return "", err
	}
	return path, nil
}
