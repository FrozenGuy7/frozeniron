package util

import (
	"crypto/md5"
	"encoding/xml"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"os"
	"os/exec"
	"runtime"
	"runtime/debug"
	"strconv"
	"strings"
	"time"

	"github.com/unknown321/fuse/steamid"
)

func Md5sum(filePath string) ([]byte, error) {
	file, err := os.Open(filePath)
	if err != nil {
		return nil, err
	}
	defer file.Close()

	hash := md5.New()
	if _, err = io.Copy(hash, file); err != nil {
		return nil, err
	}

	hashInBytes := hash.Sum(nil)
	return hashInBytes, nil
}

type Version struct {
	Commit string
	Date   string
	Dirty  bool
	Tag    string
}

func GetVersion() Version {
	bf, ok := debug.ReadBuildInfo()
	if !ok {
		slog.Error("cannot read build info")
		slog.Error("Press Enter to exit.")
		var a []byte
		_, _ = fmt.Scanln(&a)
		os.Exit(1)
	}

	commit := ""
	commitDate := ""
	dirty := false
	var tag string

	for _, k := range bf.Settings {
		switch k.Key {
		case "vcs.revision":
			commit = k.Value
		case "vcs.time":
			commitDate = k.Value
		case "vcs.modified":
			dirty = k.Value == "true"
		default:
		}
	}

	tag = versionTag(describe, bf.Main.Version, commit, dirty)

	return Version{
		Commit: commit,
		Date:   commitDate,
		Dirty:  dirty,
		Tag:    tag,
	}
}

func GetVersionTime() int64 {
	vv := GetVersion()
	var currentVersion int64
	q, err := time.Parse(time.RFC3339, vv.Date)
	if err != nil {
		currentVersion = 0
	} else {
		currentVersion = q.Unix()
	}

	return currentVersion
}

type SteamProfileXML struct {
	SteamID64 uint64 `xml:"steamID64"`
	SteamID   string `xml:"steamID"`
}

func GetSteamID(steamID string) (uint64, error) {
	var result uint64
	var err error
	if strings.HasPrefix(steamID, "https://steamcommunity.com/id/") {
		var resp *http.Response
		client := http.Client{
			Timeout: time.Second * 5,
		}
		resp, err = client.Get(steamID + "?xml=1")
		if err != nil {
			return 0, err
		}
		defer resp.Body.Close()

		if resp.StatusCode != http.StatusOK {
			return 0, fmt.Errorf("get %s, http code %d", steamID, resp.StatusCode)
		}

		prof := SteamProfileXML{}
		body, err := io.ReadAll(resp.Body)
		if err != nil {
			return 0, fmt.Errorf("get %s, error %w", steamID, err)
		}

		if err = xml.Unmarshal(body, &prof); err != nil {
			return 0, fmt.Errorf("unmarshal %s, error %w", steamID, err)
		}

		// unknown profiles are returned without steamID64
		if err = steamid.Validate(prof.SteamID64); err != nil {
			return 0, fmt.Errorf("cannot resolve %s: %w", steamID, err)
		}

		return prof.SteamID64, nil
	}

	if strings.HasPrefix(steamID, "https://steamcommunity.com/profiles/") {
		result, err = strconv.ParseUint(
			strings.TrimSuffix(strings.TrimPrefix(steamID, "https://steamcommunity.com/profiles/"), "/"),
			10, 64)
		if err != nil {
			return 0, err
		}

		if err = steamid.Validate(result); err != nil {
			return 0, err
		}

		return result, nil
	}

	if strings.HasPrefix(steamID, "7") {
		result, err = strconv.ParseUint(steamID, 10, 64)
		if err != nil {
			return 0, err
		}

		if err = steamid.Validate(result); err != nil {
			return 0, err
		}

		return result, nil
	}

	return 0, fmt.Errorf("unrecognized input: %s", steamID)
}

func GetSteamName(steam3ID uint64) (string, error) {
	result := fmt.Sprintf("unresolved (%d)", steam3ID)
	u := fmt.Sprintf("https://steamcommunity.com/profiles/[U:1:%d]?xml=1", steam3ID)
	client := http.Client{
		Timeout: time.Second * 5,
	}
	resp, err := client.Get(u)
	if err != nil {
		return result, err
	}

	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return result, fmt.Errorf("get %s, http code %d", u, resp.StatusCode)
	}

	prof := SteamProfileXML{}
	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return result, fmt.Errorf("get %s, error %w", u, err)
	}

	if err = xml.Unmarshal(body, &prof); err != nil {
		return result, fmt.Errorf("unmarshal %s, error %w", u, err)
	}

	result = prof.SteamID
	return result, nil
}

func OpenURL(url string) error {
	var cmd string
	var args []string

	switch runtime.GOOS {
	case "windows":
		cmd = "cmd.exe"
		args = []string{"/c", "start", url}
	case "darwin":
		cmd = "open"
		args = []string{url}
	default:
		if isWSL() {
			cmd = "cmd.exe"
			args = []string{"/c", "start", url}
		} else {
			return openURLLinux(url)
		}
	}
	if len(args) > 1 {
		// args[0] is used for 'start' command argument, to prevent issues with URLs starting with a quote
		args = append(args[:1], append([]string{""}, args[1:]...)...)
	}
	cmnd := exec.Command(cmd, args...)
	g := GetAttr()
	cmnd.SysProcAttr = &g
	if err := cmnd.Start(); err != nil {
		return err
	}

	return cmnd.Wait()
}

func isWSL() bool {
	releaseData, err := exec.Command("uname", "-r").Output()
	if err != nil {
		return false
	}
	return strings.Contains(strings.ToLower(string(releaseData)), "microsoft")
}

// linuxOpeners lists commands that open url, most common first. The last one asks a running Steam client to open it
// in Steam's own browser, which also works on a Steam Deck in Game Mode.
func linuxOpeners(url string) [][]string {
	return [][]string{
		{"xdg-open", url},
		{"gio", "open", url},
		{"sensible-browser", url},
		{"x-www-browser", url},
		{"steam", "steam://openurl/" + url},
	}
}

func openURLLinux(url string) error {
	var errs []error
	for _, c := range linuxOpeners(url) {
		if _, err := exec.LookPath(c[0]); err != nil {
			continue
		}
		cmd := exec.Command(c[0], c[1:]...)
		g := GetAttr()
		cmd.SysProcAttr = &g
		if err := cmd.Start(); err != nil {
			errs = append(errs, fmt.Errorf("%s: %w", c[0], err))
			continue
		}
		if c[0] == "steam" {
			return nil // hands the URL to the running client; don't wait for a client that wasn't running
		}
		if err := cmd.Wait(); err != nil {
			errs = append(errs, fmt.Errorf("%s: %w", c[0], err))
			continue
		}
		return nil
	}

	if len(errs) == 0 {
		return fmt.Errorf("no command to open a browser found (tried xdg-open, gio, sensible-browser, x-www-browser, steam)")
	}

	return errors.Join(errs...)
}
