package handlers

import (
	"context"
	"fmt"
	"frozeniron/config"
	"frozeniron/masterserver"
	"frozeniron/savebackup"
	"frozeniron/util"
	handlers "frozeniron/webui/templates"
	"html/template"
	"log/slog"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"strconv"
	"strings"
)

var Server *http.Server
var Config *config.Config
var Version util.Version

var tmpl *template.Template

var StartInstallChan = make(chan bool, 1)

var InstallStat InstallStatus

var HasUpdate bool

type InstallStatus struct {
	Error     string
	Done      bool
	MetaTag   string
	HasUpdate bool
	Version   *util.Version
}

func Init() {
	var err error
	tmpl, err = template.New("").Funcs(template.FuncMap{
		"rawHTML": func(s string) template.HTML {
			return template.HTML(s)
		},
	}).ParseFS(handlers.FS, "*.tmpl", "*.md")

	if err != nil {
		panic(err)
	}
}

type Account struct {
	Name  string
	Value string
}

type pageData struct {
	Config    *config.Config
	Version   *util.Version
	Keys      map[string]bool
	Examples  map[string]string
	MetaTag   string
	HasUpdate bool
	Blacklist []config.LimitListEntry
	Whitelist []config.LimitListEntry
	Accounts  []Account
	Done      bool
}

func Start(w http.ResponseWriter, r *http.Request) {
	if err := Config.Load(); err != nil {
		http.Error(w, fmt.Sprintf("load config: %s", err.Error()), http.StatusBadRequest)
		return
	}

	accs, err := savebackup.GetValidAccounts()
	if err != nil {
		slog.Error("Unable to find valid Steam account", "error", err.Error())
	}

	if accs == nil {
		accs = make([]string, 0)
	}

	aa := []Account{}
	if len(accs) == 1 {
		Config.Dynamite.AccountDir = accs[0]
	} else {
		for _, v := range accs {
			sid := filepath.Base(v)
			sid64, err := strconv.ParseUint(sid, 10, 64)
			if err != nil {
				slog.Warn("invalid account name", "name", sid, "error", err.Error())
				continue
			}

			name, err := util.GetSteamName(sid64)
			if err != nil {
				slog.Warn("Resolve account name", "error", err.Error())
			}
			aa = append(aa, Account{
				Name:  name,
				Value: v,
			})
		}
	}

	d := pageData{
		Config:    Config,
		Version:   &Version,
		Keys:      config.PlayerPadKeys,
		Examples:  make(map[string]string),
		HasUpdate: HasUpdate,
		Accounts:  aa,
	}

	d.Examples["SteamID"] = "Example: 76561197960287930"
	d.Examples["SteamID2"] = "Example: https://steamcommunity.com/id/GabeLoganNewell/"
	d.Examples["SteamID3"] = "Example: https://steamcommunity.com/profiles/76561197960287930/"
	d.Examples["UI Address2"] = "Example: 127.0.0.1:8070"
	d.Examples["UI Address"] = "This page's address"
	d.Examples["Reload Key"] = "Press and hold this key with master key to update key bindings and host Steam ID while in game"

	bd, _ := savebackup.GetAccountDirectory()
	d.Examples["Account Directory2"] = "Example: " + filepath.Join(bd, "<numbers>")
	d.Examples["Account Directory"] = "Used to back up your saves"
	d.Examples["Master Server URL"] = "Example: http://192.168.10.101:6667"
	d.Examples["Master Server URL2"] = "Example: http://1.2.3.4:8080/tppstm/gate"

	for _, v := range Config.Coop.Blacklist {
		ll, err := config.FromString(v)
		if err != nil {
			http.Error(w, fmt.Sprintf("invalid blacklist entry %s: %s", v, err.Error()), http.StatusBadRequest)
			return
		}

		d.Blacklist = append(d.Blacklist, ll)
	}

	for _, v := range Config.Coop.Whitelist {
		ll, err := config.FromString(v)
		if err != nil {
			http.Error(w, fmt.Sprintf("invalid whitelist entry %s: %s", v, err.Error()), http.StatusBadRequest)
			return
		}

		d.Whitelist = append(d.Whitelist, ll)
	}

	if err := tmpl.ExecuteTemplate(w, "start.tmpl", d); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
}

func Stop(w http.ResponseWriter, r *http.Request) {
	Server.Shutdown(context.Background())
}

type SaveData struct {
	Installed bool
	MetaTag   string
	HasUpdate bool
	Version   *util.Version
	Done      bool
}

func Save(w http.ResponseWriter, r *http.Request) {
	if r.Method != "POST" {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	err := r.ParseForm()
	if err != nil {
		http.Error(w, "Bad Request", http.StatusBadRequest)
		return
	}

	if r.FormValue("reinstall") == "on" {
		Config.Dynamite.Installed = false
	}

	Config.Coop.Host = r.FormValue("Config.Coop.Host") == "on"
	if Config.Coop.Host {
		Config.Coop.Blacklist = make([]string, 0, len(r.Form["Config.Coop.Blacklist.SteamID"]))
		blacklistNotes := r.Form["Config.Coop.Blacklist.Note"]
		for i, v := range r.Form["Config.Coop.Blacklist.SteamID"] {
			v = strings.TrimSpace(v)
			if v == "" {
				continue
			}

			sid, err := util.GetSteamID(v)
			if err != nil {
				http.Error(w, fmt.Sprintf("cannot parse blacklist steamID %s: %s", v, err.Error()), http.StatusBadRequest)
				return
			}

			ll := config.LimitListEntry{
				SteamID: sid,
			}
			if i < len(blacklistNotes) {
				ll.Note = blacklistNotes[i]
			}

			Config.Coop.Blacklist = append(Config.Coop.Blacklist, ll.String())
		}

		Config.Coop.Whitelist = make([]string, 0, len(r.Form["Config.Coop.Whitelist.SteamID"]))
		whitelistNotes := r.Form["Config.Coop.Whitelist.Note"]
		for i, v := range r.Form["Config.Coop.Whitelist.SteamID"] {
			v = strings.TrimSpace(v)
			if v == "" {
				continue
			}

			sid, err := util.GetSteamID(v)
			if err != nil {
				http.Error(w, fmt.Sprintf("cannot parse whitelist steamID %s: %s", v, err.Error()), http.StatusBadRequest)
				return
			}

			ll := config.LimitListEntry{
				SteamID: sid,
			}
			if i < len(whitelistNotes) {
				ll.Note = whitelistNotes[i]
			}

			Config.Coop.Whitelist = append(Config.Coop.Whitelist, ll.String())
		}
	} else {
		Config.Coop.HostSteamID, err = util.GetSteamID(r.FormValue("Config.Coop.HostSteamID"))
		if err != nil {
			http.Error(w, fmt.Sprintf("Bad host SteamID: %s", err.Error()), http.StatusBadRequest)
			return
		}
	}

	Config.Dynamite.AccountDir = r.FormValue("Config.Dynamite.AccountDir")
	Config.Dynamite.UIAddress = r.FormValue("Config.Dynamite.UIAddress")

	Config.Dynamite.MasterKey = r.FormValue("Config.Dynamite.MasterKey")
	if ok, _ := config.PlayerPadKeys[Config.Dynamite.MasterKey]; !ok {
		http.Error(w, "Invalid key "+Config.Dynamite.MasterKey, http.StatusBadRequest)
		return
	}

	Config.Dynamite.ReloadKey = r.FormValue("Config.Dynamite.ReloadKey")
	if ok, _ := config.PlayerPadKeys[Config.Dynamite.ReloadKey]; !ok {
		http.Error(w, "Invalid key "+Config.Dynamite.ReloadKey, http.StatusBadRequest)
		return
	}

	Config.Dynamite.SkipConfig = r.FormValue("Config.Dynamite.SkipConfig") == "on"

	Config.Dynamite.UseLocalMasterServer = r.FormValue("Config.Dynamite.UseLocalMasterServer") == "on"
	if Config.Dynamite.UseLocalMasterServer {
		Config.MasterServer.URL = masterserver.DefaultClientAddress
	} else {
		u, err := normalizeMasterServerURL(r.FormValue("Config.MasterServer.URL"))
		if err != nil {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}
		Config.MasterServer.URL = u
	}

	Config.Misc.PlaySound = r.FormValue("Config.Misc.PlaySound") == "on"

	Config.Keys = []config.Key{}
	for i := 0; ; i++ {
		name := r.FormValue("Config.Keys[" + strconv.Itoa(i) + "].Name")
		if name == "" {
			break
		}
		if ok, _ := config.PlayerPadKeys[name]; !ok {
			http.Error(w, "Invalid key "+name, http.StatusBadRequest)
			return
		}

		Config.Keys = append(Config.Keys, config.Key{
			Name:     name,
			Module:   r.FormValue("Config.Keys[" + strconv.Itoa(i) + "].Module"),
			Function: r.FormValue("Config.Keys[" + strconv.Itoa(i) + "].Function"),
		})
	}

	Config.Debug.FoxBlock = r.FormValue("Config.Debug.FoxBlock") == "on"
	Config.Debug.FoxBlockProcess = r.FormValue("Config.Debug.FoxBlockProcess") == "on"
	Config.Debug.MemoryAllocTail = r.FormValue("Config.Debug.MemoryAllocTail") == "on"
	Config.Debug.PlayerTarget = r.FormValue("Config.Debug.PlayerTarget") == "on"
	Config.Debug.LuaLog = r.FormValue("Config.Debug.LuaLog") == "on"
	Config.Debug.SetScriptVars = r.FormValue("Config.Debug.SetScriptVars") == "on"
	Config.Debug.Messages = r.FormValue("Config.Debug.Messages") == "on"
	Config.Debug.RouteGroupGetEventID = r.FormValue("Config.Debug.RouteGroupGetEventID") == "on"
	Config.Debug.FoxCreateQuark = r.FormValue("Config.Debug.FoxCreateQuark") == "on"
	Config.Debug.AiControllerNode = r.FormValue("Config.Debug.AiControllerNode") == "on"
	Config.Debug.CoreAiVehicle = r.FormValue("Config.Debug.CoreAiVehicle") == "on"
	Config.Debug.SoldierRouteVehicleGetInStep = r.FormValue("Config.Debug.SoldierRouteVehicleGetInStep") == "on"
	Config.Debug.StatusControllerIsOnline = r.FormValue("Config.Debug.StatusControllerIsOnline") == "on"
	Config.Debug.SoldierRouteAiImplPreUpdate = r.FormValue("Config.Debug.SoldierRouteAiImplPreUpdate") == "on"
	Config.Debug.GetSVarHandle = r.FormValue("Config.Debug.GetSVarHandle") == "on"
	Config.Debug.RttAndLoss = r.FormValue("Config.Debug.RttAndLoss") == "on"
	Config.Debug.Nio = r.FormValue("Config.Debug.Nio") == "on"
	Config.Debug.NioDetailed = r.FormValue("Config.Debug.NioDetailed") == "on"
	Config.Debug.MuxSendError = r.FormValue("Config.Debug.MuxSendError") == "on"
	Config.Debug.DynamiteMsg = r.FormValue("Config.Debug.DynamiteMsg") == "on"
	Config.Debug.BossQuiet = r.FormValue("Config.Debug.BossQuiet") == "on"

	if Config.Dynamite.AccountDir == "" {
		http.Error(w, "Account directory is required", http.StatusBadRequest)
		return
	}

	s, err := os.Stat(Config.Dynamite.AccountDir)
	if err != nil {
		http.Error(w, fmt.Sprintf("Invalid account directory %s, error: %s", Config.Dynamite.AccountDir, err.Error()), http.StatusBadRequest)
		return
	}

	if !s.IsDir() {
		http.Error(w, fmt.Sprintf("Not a directory: %s", Config.Dynamite.AccountDir), http.StatusBadRequest)
		return
	}

	if err = Config.Save(); err != nil {
		http.Error(w, fmt.Sprintf("Failed to save config: %s", err.Error()), http.StatusInternalServerError)
		return
	}

	ss := SaveData{
		Installed: Config.Dynamite.Installed,
		MetaTag:   `<meta http-equiv="refresh" content="5;URL='/status'" />`,
		Version:   &Version,
	}
	if err := tmpl.ExecuteTemplate(w, "save.tmpl", ss); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	StartInstallChan <- true
}

func Status(w http.ResponseWriter, r *http.Request) {
	InstallStat.HasUpdate = HasUpdate
	InstallStat.Version = &Version
	InstallStat.MetaTag = ""

	if !InstallStat.Done {
		InstallStat.MetaTag = `<meta http-equiv="refresh" content="2;" />`
	}

	if err := tmpl.ExecuteTemplate(w, "status.tmpl", InstallStat); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
}

func Docs(w http.ResponseWriter, r *http.Request) {
	p := pageData{
		Config:    nil,
		Version:   &Version,
		Keys:      nil,
		Examples:  nil,
		MetaTag:   "",
		HasUpdate: HasUpdate,
	}

	Config.Dynamite.DocsRead = true
	if err := Config.Save(); err != nil {
		http.Error(w, fmt.Sprintf("cannot save config: %s", err.Error()), http.StatusInternalServerError)
		return
	}

	if err := tmpl.ExecuteTemplate(w, "docs.tmpl", p); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
}

func MissionList(w http.ResponseWriter, r *http.Request) {
	p := pageData{
		Config:    nil,
		Version:   &Version,
		Keys:      nil,
		Examples:  nil,
		MetaTag:   "",
		HasUpdate: HasUpdate,
	}

	if err := tmpl.ExecuteTemplate(w, "missionlist.md", p); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
}

func License(w http.ResponseWriter, r *http.Request) {
	p := pageData{
		Config:    nil,
		Version:   &Version,
		Keys:      nil,
		Examples:  nil,
		MetaTag:   "",
		HasUpdate: HasUpdate,
	}

	if err := tmpl.ExecuteTemplate(w, "license.tmpl", p); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
}

// normalizeMasterServerURL adds the /tppstm/gate path when the URL has none, and rejects URLs the game can't take.
func normalizeMasterServerURL(raw string) (string, error) {
	u, err := url.Parse(raw)
	if err != nil {
		return "", fmt.Errorf("invalid master server url %s: %w", raw, err)
	}

	if !strings.HasSuffix(u.RequestURI(), "/tppstm/gate") {
		if u.Path != "" && u.Path != "/" {
			return "", fmt.Errorf("master server url must end in /tppstm/gate")
		}
		u.Path = "/tppstm/gate"
		u.RawPath = ""
		u.RawQuery = ""
		u.RawFragment = ""
	}

	s := u.String()
	if len(s) > config.MaxMasterServerURLLength {
		return "", fmt.Errorf("master server url %s is %d characters long; the game has room for %d", s, len(s), config.MaxMasterServerURLLength)
	}

	return s, nil
}
