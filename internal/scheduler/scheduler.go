package scheduler

import (
	"context"
	"encoding/json"
	"fmt"
	"math/rand"
	"path/filepath"
	"strings"
	"sync"
	"time"

	"mochiclip/internal/publisher"
	"mochiclip/internal/store"
)

type Scheduler struct {
	store     *store.Store
	getPub    func() publisher.Publisher
	onChange  func(job store.PublishJob)
	randSrc   *rand.Rand
	mu        sync.Mutex
	lastRunBy map[string]time.Time
	cancel    context.CancelFunc
}

func New(s *store.Store, getPub func() publisher.Publisher, onChange func(store.PublishJob)) *Scheduler {
	return &Scheduler{
		store:     s,
		getPub:    getPub,
		onChange:  onChange,
		randSrc:   rand.New(rand.NewSource(time.Now().UnixNano())),
		lastRunBy: make(map[string]time.Time),
	}
}

func (s *Scheduler) Start(ctx context.Context) {
	runCtx, cancel := context.WithCancel(ctx)
	s.cancel = cancel
	go func() {
		ticker := time.NewTicker(10 * time.Second)
		defer ticker.Stop()
		for {
			select {
			case <-runCtx.Done():
				return
			case <-ticker.C:
				s.Tick(runCtx, time.Now())
			}
		}
	}()
}

func (s *Scheduler) Stop() {
	if s.cancel != nil {
		s.cancel()
	}
}

// RandomDelaySec picks a jittered anti-risk delay inside [minSec, maxSec].
func RandomDelaySec(r *rand.Rand, minSec, maxSec int) int {
	if minSec <= 0 {
		minSec = 45
	}
	if maxSec < minSec {
		maxSec = minSec
	}
	if maxSec == minSec {
		return minSec
	}
	return minSec + r.Intn(maxSec-minSec+1)
}

// IsJobDue reports whether a job should execute at now.
func IsJobDue(j store.PublishJob, now time.Time) bool {
	if j.Status != "pending" && j.Status != "scheduled" {
		return false
	}
	if strings.TrimSpace(j.ScheduledAt) == "" {
		return true
	}
	t, err := time.Parse(time.RFC3339, j.ScheduledAt)
	if err != nil {
		return true
	}
	return !t.After(now)
}

func (s *Scheduler) Tick(ctx context.Context, now time.Time) {
	jobs, err := s.store.ListPublishJobs()
	if err != nil {
		return
	}
	cfg, err := s.store.GetSettings()
	if err != nil {
		return
	}

	for _, j := range jobs {
		if !IsJobDue(j, now) {
			continue
		}
		if cnt, err := s.store.CountTodaySuccessByAccount(j.AccountID, now); err == nil && cnt >= cfg.DailyLimitPerAccount {
			continue
		}
		s.mu.Lock()
		last := s.lastRunBy[j.AccountID]
		cooldown := time.Duration(RandomDelaySec(s.randSrc, cfg.MinDelaySec, cfg.MaxDelaySec)) * time.Second
		if !last.IsZero() && now.Sub(last) < cooldown {
			s.mu.Unlock()
			continue
		}
		s.lastRunBy[j.AccountID] = now
		s.mu.Unlock()

		s.ExecuteJob(ctx, j.ID)
		return
	}
}

func (s *Scheduler) ExecuteJob(ctx context.Context, jobID string) {
	job, err := s.store.GetPublishJob(jobID)
	if err != nil {
		return
	}
	acc, err := s.store.GetAccount(job.AccountID)
	if err != nil {
		s.finish(job, "failed", job.LogText, "", "找不到关联账号: "+err.Error())
		return
	}
	cfg, _ := s.store.GetSettings()

	var videoPath string
	var imagePaths []string
	if job.Mode == "images" {
		post, pErr := s.store.GetPost(job.VideoID)
		if pErr != nil {
			s.finish(job, "failed", job.LogText, "", "找不到关联图文帖子: "+pErr.Error())
			return
		}
		_ = json.Unmarshal([]byte(post.ImagePathsJSON), &imagePaths)
		if len(imagePaths) == 0 {
			s.finish(job, "failed", job.LogText, "", "该图文帖子尚未导出图片")
			return
		}
	} else {
		video, vErr := s.store.GetVideo(job.VideoID)
		if vErr != nil {
			s.finish(job, "failed", job.LogText, "", "找不到关联成片: "+vErr.Error())
			return
		}
		videoPath = video.VideoPath
	}

	shotPath := filepath.Join(s.store.DataDir(), "screenshots", job.ID+".png")

	var logs strings.Builder
	appendLog := func(line string) {
		logs.WriteString(line)
		logs.WriteByte('\n')
		_ = s.store.UpdatePublishJobStatus(job.ID, "running", logs.String(), "", "")
		job.Status = "running"
		job.LogText = logs.String()
		if s.onChange != nil {
			s.onChange(*job)
		}
	}
	appendLog(fmt.Sprintf("[%s] 开始原生自动发布到 %s (%s)", time.Now().Format("15:04:05"), acc.Platform, acc.Name))

	var tags []string
	_ = json.Unmarshal([]byte(job.TagsJSON), &tags)

	pub := s.getPub()
	err = pub.Publish(ctx, publisher.PublishRequest{
		AccountID:        acc.ID,
		Platform:         job.Platform,
		Mode:             job.Mode,
		CookiePath:       acc.CookiePath,
		VideoPath:        videoPath,
		ImagePaths:       imagePaths,
		CoverPath:        job.CoverPath,
		Title:            job.Title,
		Body:             job.Body,
		Tags:             tags,
		ScheduledAt:      job.ScheduledAt,
		ScreenshotPath:   shotPath,
		ProxyURL:         cfg.ProxyURL,
		AutoClickPublish: cfg.AutoClickPublish,
	}, appendLog)

	if err != nil {
		appendLog("ERROR: " + err.Error())
		s.finish(job, "failed", logs.String(), shotPath, err.Error())
		return
	}
	appendLog("发布流程完成")
	s.finish(job, "success", logs.String(), "", "")
}

func (s *Scheduler) finish(job *store.PublishJob, status, logText, screenshot, errMsg string) {
	_ = s.store.UpdatePublishJobStatus(job.ID, status, logText, screenshot, errMsg)
	job.Status = status
	job.LogText = logText
	job.ScreenshotPath = screenshot
	job.ErrorMsg = errMsg
	if s.onChange != nil {
		s.onChange(*job)
	}
}
