package updatecheck

import (
	"encoding/json"
	"fmt"
	"frozeniron/util"
	"io"
	"net/http"
	"time"
)

var u = "https://api.github.com/repos/FrozenGuy7/frozeniron/tags"

type RespEntry struct {
	Name       string `json:"name"`
	ZipballUrl string `json:"zipball_url"`
	TarballUrl string `json:"tarball_url"`
	Commit     struct {
		Sha string `json:"sha"`
		Url string `json:"url"`
	} `json:"commit"`
	NodeId string `json:"node_id"`
}

func Check() (bool, string, error) {
	v := util.GetVersion()
	if v.Dirty {
		return false, "", fmt.Errorf("this build is dirty")
	}

	c := http.Client{Timeout: time.Second * 5}
	resp, err := c.Get(u)
	if err != nil {
		return false, "", fmt.Errorf("failed to check for updates: %w", err)
	}

	data, err := io.ReadAll(resp.Body)
	if err != nil {
		return false, "", fmt.Errorf("failed to read update data: %w", err)
	}

	tags := []RespEntry{}
	if err = json.Unmarshal(data, &tags); err != nil {
		return false, "", fmt.Errorf("failed to unmarshal update tag list: %w", err)
	}

	return newer(v.Tag, tags)
}

// newer reports whether tags hold a release newer than the one the running build is based on, and which.
func newer(current string, tags []RespEntry) (bool, string, error) {
	base := util.ReleaseBase(current)
	if base == "" {
		return false, "", fmt.Errorf("this build (%s) isn't based on a release", current)
	}

	latest := ""
	for _, t := range tags {
		if _, ok := util.CompareSemver(t.Name, t.Name); !ok {
			continue // not a version tag
		}
		if c, _ := util.CompareSemver(t.Name, latest); latest == "" || c > 0 {
			latest = t.Name
		}
	}

	if latest == "" {
		return false, "", fmt.Errorf("no release tags found")
	}

	if c, _ := util.CompareSemver(base, latest); c >= 0 {
		return false, "", nil
	}

	return true, latest, nil
}
