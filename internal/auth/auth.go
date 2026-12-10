package auth

import (
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"
)

type User struct {
	Number   string `json:"number"`
	Name     string `json:"name"`
	Plan     string `json:"plan"`
	Password string `json:"-"`
}

type Store struct {
	DataDir     string
	mu          sync.RWMutex
	usersCache  map[string]User
	usersStamp  string
	bannedCache map[string]bool
	bannedStamp string
	verCache    string
	verMod      time.Time
}

func NewStore(dataDir string) *Store { return &Store{DataDir: dataDir} }

func (s *Store) readLines(name string) []string {
	b, err := os.ReadFile(filepath.Join(s.DataDir, name))
	if err != nil {
		return nil
	}
	var out []string
	for _, line := range strings.Split(string(b), "\n") {
		line = strings.TrimRight(line, "\r")
		if strings.TrimSpace(line) != "" {
			out = append(out, line)
		}
	}
	return out
}

func (s *Store) filesStamp(names ...string) string {
	var b strings.Builder
	for _, n := range names {
		if st, err := os.Stat(filepath.Join(s.DataDir, n)); err == nil {
			b.WriteString(st.ModTime().UTC().Format(time.RFC3339Nano))
		}
		b.WriteByte('|')
	}
	return b.String()
}

func (s *Store) LoadUsers() map[string]User {
	stamp := s.filesStamp("numbers.txt", "passwords.txt", "names.txt", "plans_of_users.txt")
	s.mu.RLock()
	if s.usersCache != nil && s.usersStamp == stamp {
		cp := make(map[string]User, len(s.usersCache))
		for k, v := range s.usersCache {
			cp[k] = v
		}
		s.mu.RUnlock()
		return cp
	}
	s.mu.RUnlock()

	s.mu.Lock()
	defer s.mu.Unlock()
	if s.usersCache != nil && s.usersStamp == stamp {
		return s.usersCache
	}
	users := s.loadUsersLocked()
	s.usersCache = users
	s.usersStamp = stamp
	cp := make(map[string]User, len(users))
	for k, v := range users {
		cp[k] = v
	}
	return cp
}

func (s *Store) loadUsersLocked() map[string]User {
	numbers := s.readLines("numbers.txt")
	passwords := s.readLines("passwords.txt")
	names := s.readLines("names.txt")
	plans := s.readLines("plans_of_users.txt")
	users := make(map[string]User, len(numbers))
	for i, num := range numbers {
		u := User{Number: num}
		if i < len(passwords) {
			u.Password = passwords[i]
		}
		if i < len(names) {
			u.Name = names[i]
		}
		if i < len(plans) {
			u.Plan = plans[i]
		} else {
			u.Plan = "free"
		}
		users[num] = u
	}
	return users
}

func (s *Store) IsBanned(number string) bool {
	stamp := s.filesStamp("bannedusers.txt")
	s.mu.RLock()
	if s.bannedCache != nil && s.bannedStamp == stamp {
		res := s.bannedCache[number]
		s.mu.RUnlock()
		return res
	}
	s.mu.RUnlock()

	s.mu.Lock()
	defer s.mu.Unlock()
	lines := s.readLines("bannedusers.txt")
	m := make(map[string]bool, len(lines))
	for _, n := range lines {
		m[n] = true
	}
	s.bannedCache = m
	s.bannedStamp = stamp
	return m[number]
}

func (s *Store) Version() string {
	path := filepath.Join(s.DataDir, "version.txt")
	st, err := os.Stat(path)
	if err == nil {
		s.mu.RLock()
		if s.verCache != "" && s.verMod.Equal(st.ModTime()) {
			v := s.verCache
			s.mu.RUnlock()
			return v
		}
		s.mu.RUnlock()
	}
	lines := s.readLines("version.txt")
	if len(lines) == 0 {
		return "unknown"
	}
	s.mu.Lock()
	s.verCache = lines[0]
	if err == nil {
		s.verMod = st.ModTime()
	}
	s.mu.Unlock()
	return lines[0]
}

func (s *Store) LogLogin(number string, ok bool) {
	go func() {
		f, err := os.OpenFile(filepath.Join(s.DataDir, "requeststologin.txt"), os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0644)
		if err != nil {
			return
		}
		defer f.Close()
		status := "FAIL"
		if ok {
			status = "OK"
		}
		_, _ = f.WriteString(number + " | " + status + "\n")
	}()
}

func (s *Store) Authenticate(number, password string) (User, bool) {
	if s.IsBanned(number) {
		return User{}, false
	}
	users := s.LoadUsers()
	u, ok := users[number]
	if !ok || u.Password != password {
		s.LogLogin(number, false)
		return User{}, false
	}
	s.LogLogin(number, true)
	return u, true
}

var (
	ErrUserNotFound    = errors.New("user not found")
	ErrInvalidPassword = errors.New("invalid password")
)

func (s *Store) UpdatePlan(number, password, newPlan string) (oldPlan string, err error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	numbers := s.readLines("numbers.txt")
	passwords := s.readLines("passwords.txt")
	plans := s.readLines("plans_of_users.txt")

	idx := -1
	for i, num := range numbers {
		if num == number {
			idx = i
			break
		}
	}
	if idx == -1 {
		return "", ErrUserNotFound
	}

	if password != "" {
		if idx >= len(passwords) || passwords[idx] != password {
			return "", ErrInvalidPassword
		}
	}

	for len(plans) < len(numbers) {
		plans = append(plans, "free")
	}

	oldPlan = plans[idx]
	plans[idx] = newPlan

	content := strings.Join(plans, "\n") + "\n"
	if err := os.WriteFile(filepath.Join(s.DataDir, "plans_of_users.txt"), []byte(content), 0644); err != nil {
		return "", err
	}
	s.usersStamp = ""
	return oldPlan, nil
}

func (s *Store) BannedResponse() []byte {
	b, _ := json.Marshal(map[string]string{"error": "User Banned"})
	return b
}
