package demucs

import (
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"time"
)

// This file implements the pretrained model fetcher behind the -n flag of the
// command line tool. Models are cached under the cache directory, next to a
// small signature file, mirroring the torch.hub based fetcher of the Python
// implementation.

const pretrainedRootURL = "https://dl.fbaipublicfiles.com/demucs/"

// pretrainedBags lists the bags of the reference remote repository, from the
// yaml files under demucs/remote: the model signatures and the per model, per
// source weights, when the bag defines any.
type pretrainedBag struct {
	models  []string
	weights [][]float32
}

var pretrainedBags = map[string]pretrainedBag{
	"htdemucs":                {models: []string{"955717e8"}},
	"htdemucs_ft":             {models: []string{"f7e0c4bc", "d12395a8", "92cfc3b6", "04573f0d"}},
	"htdemucs_6s":             {models: []string{"5c90dfd2"}},
	"hdemucs_mmi":             {models: []string{"75fc33f5"}},
	"mdx":                     {models: []string{"0d19c1c6", "7ecf8ec1", "c511e2ab", "7d865c68"}},
	"mdx_extra":               {models: []string{"e51eebcc", "a1d90b5c", "5d2d6c55", "cfa93e08"}},
	"mdx_extra_q":             {models: []string{"83fc094f", "464b36d7", "14fc6a69", "7fd6ef75"}},
	"mdx_q":                   {models: []string{"6b9c2ca1", "b72baf4e", "42e558d4", "305bc58f"}},
	"repro_mdx_a":             {models: []string{"9a6b4851", "1ef250f1", "fa0cb7f9", "902315c2"}},
	"repro_mdx_a_hybrid_only": {models: []string{"fa0cb7f9", "902315c2", "fa0cb7f9", "902315c2"}},
	"repro_mdx_a_time_only":   {models: []string{"9a6b4851", "9a6b4851", "1ef250f1", "1ef250f1"}},
}

// mdxStyleWeights are the weights shared by the mdx and mdx_q bags, which
// use each member model for a different subset of sources.
func mdxStyleWeights() [][]float32 {
	return [][]float32{
		{1, 1, 0, 0},
		{0, 1, 0, 0},
		{1, 0, 1, 1},
		{1, 0, 1, 1},
	}
}

// FetchPretrained loads the named pretrained model, downloading it into the
// cache directory if needed. The model weights are cached as safetensors
// files next to the signature file.
func FetchPretrained(name, cacheDir string) (*Model, error) {
	if cacheDir == "" {
		cacheDir = DefaultCacheDir()
	}
	if err := os.MkdirAll(cacheDir, 0o755); err != nil {
		return nil, fmt.Errorf("cannot create cache directory %s: %w", cacheDir, err)
	}
	bag, ok := pretrainedBags[name]
	if !ok {
		return nil, fmt.Errorf("could not find a pretrained model named %q", name)
	}
	var paths []string
	for _, sig := range bag.models {
		path := cachedModelPath(cacheDir, sig, name)
		if path == "" {
			path = filepath.Join(cacheDir, sig+".safetensors")
			if err := downloadPretrained(sig, path); err != nil {
				return nil, err
			}
		}
		paths = append(paths, path)
	}
	weights := bag.weights
	switch name {
	case "htdemucs_ft":
		weights = [][]float32{
			{1, 0, 0, 0},
			{0, 1, 0, 0},
			{0, 0, 1, 0},
			{0, 0, 0, 1},
		}
	case "mdx", "mdx_q":
		weights = mdxStyleWeights()
	}
	if len(paths) == 1 && weights == nil {
		return Load(paths[0])
	}
	return LoadFiles(paths, weights)
}

// cachedModelPath looks for an already downloaded model in the cache, trying
// the layouts a torch.hub based setup could have left behind. It returns an
// empty string when the model is not cached.
func cachedModelPath(cacheDir, sig, name string) string {
	candidates := []string{
		filepath.Join(cacheDir, sig+".safetensors"),
		filepath.Join(cacheDir, name+".safetensors"),
		filepath.Join(cacheDir, sig+".th"),
		filepath.Join(cacheDir, name+".th"),
		filepath.Join(cacheDir, "checkpoints", sig+".safetensors"),
		filepath.Join(cacheDir, "checkpoints", name+".safetensors"),
		filepath.Join(cacheDir, "checkpoints", sig+".th"),
		filepath.Join(cacheDir, "checkpoints", name+".th"),
	}
	for _, path := range candidates {
		if info, err := os.Stat(path); err == nil && !info.IsDir() {
			return path
		}
	}
	matches, _ := filepath.Glob(filepath.Join(cacheDir, "checkpoints", sig+"-*"))
	if len(matches) > 0 {
		return matches[0]
	}
	matches, _ = filepath.Glob(filepath.Join(cacheDir, sig+"-*"))
	if len(matches) > 0 {
		return matches[0]
	}
	return ""
}

// downloadPretrained fetches one pretrained model into the cache. Only the
// safetensors exports of the models can be loaded by this port.
func downloadPretrained(signature, path string) error {
	url := pretrainedRootURL + "safetensors/" + signature + ".safetensors"
	client := &http.Client{Timeout: 30 * time.Second}
	resp, err := client.Get(url)
	if err != nil {
		return fmt.Errorf("cannot download pretrained model %s: %w", signature, err)
	}
	defer func() {
		_ = resp.Body.Close()
	}()
	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("cannot download pretrained model %s: %s", signature,
			strings.TrimSpace(resp.Status))
	}
	tmp := path + ".part"
	out, err := os.Create(tmp)
	if err != nil {
		return fmt.Errorf("cannot write to the cache: %w", err)
	}
	_, copyErr := io.Copy(out, resp.Body)
	closeErr := out.Close()
	if copyErr != nil {
		_ = os.Remove(tmp)
		return fmt.Errorf("cannot download pretrained model %s: %w", signature, copyErr)
	}
	if closeErr != nil {
		_ = os.Remove(tmp)
		return fmt.Errorf("cannot write to the cache: %w", closeErr)
	}
	if err := os.Rename(tmp, path); err != nil {
		_ = os.Remove(tmp)
		return fmt.Errorf("cannot write to the cache: %w", err)
	}
	return nil
}
