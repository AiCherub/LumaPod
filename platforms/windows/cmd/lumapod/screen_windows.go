// SPDX-License-Identifier: GPL-3.0-only
//go:build windows

package main

import (
	"sync"
	"time"
)

const screenSampleInterval = 5 * time.Second

// screenSampler samples the desktop palette immediately when activated and
// every interval thereafter while LightModeScreen is active on a connected HomePod.
type screenSampler struct {
	interval time.Duration
	sample   func() [3]string
	apply    func([3]string)

	mu      sync.Mutex
	active  bool
	started bool
	stopped bool
	gen     uint64

	wake chan struct{}
	stop chan struct{}
	done chan struct{}
}

func newScreenSampler(interval time.Duration, sample func() [3]string, apply func([3]string)) *screenSampler {
	if interval <= 0 {
		interval = screenSampleInterval
	}
	return &screenSampler{
		interval: interval,
		sample:   sample,
		apply:    apply,
		wake:     make(chan struct{}, 1),
		stop:     make(chan struct{}),
		done:     make(chan struct{}),
	}
}

func (s *screenSampler) Start() {
	s.mu.Lock()
	if s.started || s.stopped {
		s.mu.Unlock()
		return
	}
	s.started = true
	s.mu.Unlock()
	go s.run()
}

func (s *screenSampler) Stop() {
	s.mu.Lock()
	wasStarted := s.started
	if !s.stopped {
		s.stopped = true
		close(s.stop)
	}
	s.mu.Unlock()
	if wasStarted {
		<-s.done
	}
}

func (s *screenSampler) SetActive(active bool) {
	s.mu.Lock()
	changed := s.active != active
	s.active = active
	if changed && active {
		s.gen++
	}
	s.mu.Unlock()
	if changed {
		select {
		case s.wake <- struct{}{}:
		default:
		}
	}
}

func (s *screenSampler) state() (bool, uint64) {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.active && !s.stopped, s.gen
}

func (s *screenSampler) run() {
	defer close(s.done)
	var (
		ticker     *time.Ticker
		tickCh     <-chan time.Time
		runningGen uint64
	)
	stopTicker := func() {
		if ticker != nil {
			ticker.Stop()
			ticker = nil
			tickCh = nil
		}
	}
	defer stopTicker()

	step := func(gen uint64) {
		if s.sample == nil || s.apply == nil {
			return
		}
		colors := s.sample()
		if colors[0] == "" {
			return
		}
		if active, curGen := s.state(); active && curGen == gen {
			s.apply(colors)
		}
	}

	reconcile := func() {
		active, gen := s.state()
		if !active {
			stopTicker()
			runningGen = 0
			return
		}
		if ticker == nil || gen != runningGen {
			stopTicker()
			runningGen = gen
			step(gen)
			if curActive, curGen := s.state(); curActive && curGen == gen {
				ticker = time.NewTicker(s.interval)
				tickCh = ticker.C
			}
		}
	}

	reconcile()

	for {
		select {
		case <-s.stop:
			return
		case <-s.wake:
			reconcile()
		case <-tickCh:
			active, gen := s.state()
			if !active {
				stopTicker()
				runningGen = 0
				continue
			}
			if gen != runningGen {
				reconcile()
				continue
			}
			step(gen)
		}
	}
}
