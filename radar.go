package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"net"
	"net/http"
	"os"
	"strings"
	"sync"
	"time"

	"github.com/egoist/mygo"
)

// RadarChanged is sent when the day's topics come in or are seen to.
var RadarChanged = mygo.NewEvent[RadarAlert]("radarChanged")

// RadarConfig is where the day's topics come from: the radar inside
// Publisher, at http://127.0.0.1:14180 (it was the radar.haowu.fun site
// before 2026-12-10), kept in radar.json as it holds the API's token. Acked is the date whose topics were seen
// to, so they pop up once a day.
type RadarConfig struct {
	URL   string `json:"url"`
	Token string `json:"token,omitempty"`
	Acked string `json:"acked,omitempty"`
}

// RadarTopic is one of the day's topics as the bubble lists it.
type RadarTopic struct {
	ID    int    `json:"id"`
	Title string `json:"title"`
	Score int    `json:"score"`
	Form  string `json:"form"`
}

// RadarAlert is the day's topics not yet seen to; none when Date is empty.
type RadarAlert struct {
	Date   string       `json:"date,omitempty"`
	Topics []RadarTopic `json:"topics"`
}

// Radar pops the day's topics, which the radar picks each morning, up in
// the reminder bubble until the user opens or dismisses them.
type Radar struct {
	mu     sync.Mutex
	loaded bool
	cfg    RadarConfig
	alert  RadarAlert

	onAlert func(n int, fresh bool)
}

// radarEvery is how often the radar is asked; its picks come once a day.
const radarEvery = 10 * time.Minute

func (r *Radar) load() {
	if r.loaded {
		return
	}
	r.loaded = true
	r.cfg = RadarConfig{URL: "http://127.0.0.1:14180"}
	if err := readJSON("radar.json", &r.cfg); err != nil && !errors.Is(err, os.ErrNotExist) {
		log.Println("radar:", err)
	}
	r.alert = RadarAlert{Topics: []RadarTopic{}}
}

func (r *Radar) watch() {
	for {
		if err := r.fetch(); err != nil && !isLocalRadarOffline(err) {
			log.Println("radar:", err)
		}
		time.Sleep(radarEvery)
	}
}

// isLocalRadarOffline skips logging when Publisher (127.0.0.1:14180) is
// simply not running.
func isLocalRadarOffline(err error) bool {
	var opErr *net.OpError
	return errors.As(err, &opErr) && opErr.Op == "dial"
}

// fetch asks the site for the day's topics and pops them up when new.
func (r *Radar) fetch() error {
	r.mu.Lock()
	r.load()
	cfg := r.cfg
	r.mu.Unlock()
	if cfg.Token == "" {
		return nil
	}
	req, err := http.NewRequest(http.MethodGet, strings.TrimRight(cfg.URL, "/")+"/api/digest", nil)
	if err != nil {
		return err
	}
	req.Header.Set("Authorization", "Bearer "+cfg.Token)
	client := http.Client{Timeout: 30 * time.Second}
	res, err := client.Do(req)
	if err != nil {
		return err
	}
	defer res.Body.Close()
	if res.StatusCode != http.StatusOK {
		return fmt.Errorf("创作雷达返回 %s", res.Status)
	}
	var body struct {
		Digest *struct {
			Date   string       `json:"date"`
			Topics []RadarTopic `json:"topics"`
		} `json:"digest"`
	}
	if err := json.NewDecoder(res.Body).Decode(&body); err != nil {
		return err
	}
	r.mu.Lock()
	if body.Digest == nil || body.Digest.Date == r.cfg.Acked || len(body.Digest.Topics) == 0 {
		r.mu.Unlock()
		return nil
	}
	fresh := r.alert.Date != body.Digest.Date
	r.alert = RadarAlert{Date: body.Digest.Date, Topics: body.Digest.Topics}
	r.changed(fresh)
	r.mu.Unlock()
	return nil
}

// changed tells the bubble. Call it with mu held.
func (r *Radar) changed(fresh bool) {
	RadarChanged.Broadcast(r.alert)
	if r.onAlert != nil {
		go r.onAlert(len(r.alert.Topics), fresh)
	}
}

// Alert returns the day's topics not yet seen to.
func (r *Radar) Alert() RadarAlert {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.load()
	return r.alert
}

// Ack stops the day's topics popping up.
func (r *Radar) Ack() error {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.load()
	if r.alert.Date == "" {
		return nil
	}
	r.cfg.Acked = r.alert.Date
	r.alert = RadarAlert{Topics: []RadarTopic{}}
	r.changed(false)
	return writeJSON("radar.json", r.cfg)
}

// Open shows the day's topics on Publisher's 选题 page, where the radar
// runs (since 2026-12-10; it had a web page before), and counts them seen.
func (r *Radar) Open() error {
	r.mu.Lock()
	r.load()
	cfg := r.cfg
	r.mu.Unlock()
	req, err := http.NewRequest(http.MethodPost, strings.TrimRight(cfg.URL, "/")+"/api/show", nil)
	if err != nil {
		return err
	}
	req.Header.Set("Authorization", "Bearer "+cfg.Token)
	client := http.Client{Timeout: 10 * time.Second}
	res, err := client.Do(req)
	if err != nil {
		return errors.New("连不上 Publisher，创作雷达在它里面：先打开 Publisher")
	}
	res.Body.Close()
	if res.StatusCode != http.StatusOK {
		return fmt.Errorf("Publisher 没能打开选题页（%s）", res.Status)
	}
	return r.Ack()
}
