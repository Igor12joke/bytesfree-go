package games

import (
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"
)

type Game struct {
	ID      string `json:"id"`
	Name    string `json:"name"`
	MinPlan string `json:"min_plan"`
}

var (
	cacheMu    sync.RWMutex
	cachedDir  string
	cachedMod  time.Time
	cachedList []Game
)

func NormalizeMinPlan(raw string) string {
	switch strings.ToLower(strings.TrimSpace(raw)) {
	case "basic":
		return "Basic"
	case "pro":
		return "Pro"
	case "premium":
		return "Premium"
	default:
		return "Trial"
	}
}

func Load(dataDir string) []Game {
	path := filepath.Join(dataDir, "gamelists.txt")
	st, err := os.Stat(path)
	if err != nil {
		return nil
	}
	mod := st.ModTime()

	cacheMu.RLock()
	if cachedDir == dataDir && cachedMod.Equal(mod) && cachedList != nil {
		out := make([]Game, len(cachedList))
		copy(out, cachedList)
		cacheMu.RUnlock()
		return out
	}
	cacheMu.RUnlock()

	b, err := os.ReadFile(path)
	if err != nil {
		return nil
	}
	var out []Game
	for _, line := range strings.Split(string(b), "\n") {
		line = strings.TrimRight(line, "\r")
		if strings.TrimSpace(line) == "" {
			continue
		}
		parts := strings.SplitN(line, "|", 3)
		g := Game{
			ID:      strings.TrimSpace(parts[0]),
			Name:    strings.TrimSpace(parts[0]),
			MinPlan: "Trial",
		}
		if len(parts) >= 2 && strings.TrimSpace(parts[1]) != "" {
			g.Name = strings.TrimSpace(parts[1])
		}
		if len(parts) == 3 && strings.TrimSpace(parts[2]) != "" {
			g.MinPlan = NormalizeMinPlan(parts[2])
		}
		out = append(out, g)
	}

	cacheMu.Lock()
	cachedDir = dataDir
	cachedMod = mod
	cachedList = make([]Game, len(out))
	copy(cachedList, out)
	cacheMu.Unlock()

	return out
}
