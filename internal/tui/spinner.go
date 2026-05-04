package tui

import (
	"fmt"
	"strings"
	"sync"
	"time"
)

// SpinnerStyle defines the animation frames for a spinner.
type SpinnerStyle int

const (
	// SpinnerDots uses braille dot patterns: ⠋⠙⠹⠸⠼⠴⠦⠧⠇⠏
	SpinnerDots SpinnerStyle = iota
	// SpinnerBlock uses block characters: ▖▘▝▗
	SpinnerBlock
	// SpinnerBar uses growing bar: ▏▎▍▌▋▊▉█▊▋▌▍▎▏
	SpinnerBar
	// SpinnerArrow uses arrow rotation: ←↖↑↗→↘↓↙
	SpinnerArrow
	// SpinnerCircle uses circle quarters: ◴◷◶◵
	SpinnerCircle
	// SpinnerPulse uses pulsing dots: ●◎○◌○◎
	SpinnerPulse
)

// spinnerFrameSets maps styles to their frame sequences.
var spinnerFrameSets = map[SpinnerStyle][]string{
	SpinnerDots:   {"⠋", "⠙", "⠹", "⠸", "⠼", "⠴", "⠦", "⠧", "⠇", "⠏"},
	SpinnerBlock:  {"▖", "▘", "▝", "▗"},
	SpinnerBar:    {"▏", "▎", "▍", "▌", "▋", "▊", "▉", "█", "▊", "▋", "▌", "▍", "▎", "▏"},
	SpinnerArrow:  {"←", "↖", "↑", "↗", "→", "↘", "↓", "↙"},
	SpinnerCircle: {"◴", "◷", "◶", "◵"},
	SpinnerPulse:  {"●", "◎", "○", "◌", "○", "◎"},
}

// Spinner provides a concurrent-safe terminal spinner animation.
type Spinner struct {
	mu        sync.Mutex
	frames    []string
	interval  time.Duration
	current   int
	label     string
	running   bool
	stop      chan struct{}
	done      chan struct{}
	style     SpinnerStyle
}

// NewSpinner creates a new spinner with the given style and label.
func NewSpinner(style SpinnerStyle, label string) *Spinner {
	frames, ok := spinnerFrameSets[style]
	if !ok {
		style = SpinnerDots
		frames = spinnerFrameSets[SpinnerDots]
	}
	return &Spinner{
		frames:   frames,
		interval: 100 * time.Millisecond,
		label:    label,
		style:    style,
		stop:     make(chan struct{}),
		done:     make(chan struct{}),
	}
}

// NewSpinnerDots creates a dot-style spinner (default).
func NewSpinnerDots(label string) *Spinner {
	return NewSpinner(SpinnerDots, label)
}

// Style returns the current spinner style.
func (s *Spinner) Style() SpinnerStyle {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.style
}

// SetStyle changes the spinner style (frames).
func (s *Spinner) SetStyle(style SpinnerStyle) {
	s.mu.Lock()
	defer s.mu.Unlock()
	frames, ok := spinnerFrameSets[style]
	if !ok {
		return
	}
	s.frames = frames
	s.style = style
	s.current = 0
}

// SetLabel updates the spinner label.
func (s *Spinner) SetLabel(label string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.label = label
}

// Label returns the current label.
func (s *Spinner) Label() string {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.label
}

// SetInterval changes the animation speed.
func (s *Spinner) SetInterval(d time.Duration) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.interval = d
}

// IsRunning returns true if the spinner is currently animating.
func (s *Spinner) IsRunning() bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.running
}

// Start begins the spinner animation in a background goroutine.
// It is safe to call Start on an already-running spinner (no-op).
func (s *Spinner) Start() {
	s.mu.Lock()
	if s.running {
		s.mu.Unlock()
		return
	}
	s.running = true
	s.stop = make(chan struct{})
	s.done = make(chan struct{})
	s.mu.Unlock()

	go func() {
		ticker := time.NewTicker(s.interval)
		defer ticker.Stop()
		defer close(s.done)

		for {
			select {
			case <-s.stop:
				s.mu.Lock()
				s.running = false
				s.mu.Unlock()
				return
			case <-ticker.C:
				s.mu.Lock()
				s.current = (s.current + 1) % len(s.frames)
				s.mu.Unlock()
			}
		}
	}()
}

// Stop halts the spinner animation.
func (s *Spinner) Stop() {
	s.mu.Lock()
	if !s.running {
		s.mu.Unlock()
		return
	}
	close(s.stop)
	s.mu.Unlock()

	// Wait for goroutine to finish
	<-s.done

	s.mu.Lock()
	s.running = false
	s.mu.Unlock()
}

// Render returns the current frame of the spinner as a string.
func (s *Spinner) Render() string {
	s.mu.Lock()
	defer s.mu.Unlock()
	if len(s.frames) == 0 {
		return ""
	}
	frame := s.frames[s.current%len(s.frames)]
	if s.label != "" {
		return fmt.Sprintf("%s %s", frame, s.label)
	}
	return frame
}

// RenderWithColor returns the current frame colored with the given ANSI color.
func (s *Spinner) RenderWithColor(color int) string {
	s.mu.Lock()
	defer s.mu.Unlock()
	if len(s.frames) == 0 {
		return ""
	}
	frame := s.frames[s.current%len(s.frames)]
	if s.label != "" {
		return fmt.Sprintf("\033[38;5;%dm%s\033[0m %s", color, frame, s.label)
	}
	return fmt.Sprintf("\033[38;5;%dm%s\033[0m", color, frame)
}

// Reset resets the spinner to its first frame.
func (s *Spinner) Reset() {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.current = 0
}

// FrameCount returns the number of frames in the current style.
func (s *Spinner) FrameCount() int {
	s.mu.Lock()
	defer s.mu.Unlock()
	return len(s.frames)
}

// ProgressBar renders a progress bar of the given width.
// progress should be between 0.0 and 1.0.
func ProgressBar(progress float64, width int) string {
	if progress < 0 {
		progress = 0
	}
	if progress > 1 {
		progress = 1
	}

	filled := int(progress * float64(width))
	if filled > width {
		filled = width
	}
	empty := width - filled

	bar := strings.Repeat("█", filled) + strings.Repeat("░", empty)
	return fmt.Sprintf("%s %3.0f%%", bar, progress*100)
}

// TokenBar renders a compact token usage bar.
func TokenBar(used, total int, width int) string {
	if total <= 0 {
		return fmt.Sprintf("Tokens: %d", used)
	}
	progress := float64(used) / float64(total)
	return ProgressBar(progress, width)
}
