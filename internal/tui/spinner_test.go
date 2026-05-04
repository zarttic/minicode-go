package tui

import (
	"strings"
	"testing"
	"time"
)

func TestSpinnerNewSpinner(t *testing.T) {
	s := NewSpinner(SpinnerDots, "loading")
	if s == nil {
		t.Fatal("NewSpinner returned nil")
	}
	if s.Label() != "loading" {
		t.Errorf("label should be 'loading', got %q", s.Label())
	}
	if s.Style() != SpinnerDots {
		t.Errorf("style should be SpinnerDots, got %d", s.Style())
	}
}

func TestSpinnerNewSpinnerDots(t *testing.T) {
	s := NewSpinnerDots("test")
	if s.Style() != SpinnerDots {
		t.Error("NewSpinnerDots should create dots spinner")
	}
}

func TestSpinnerNewSpinnerInvalidStyle(t *testing.T) {
	s := NewSpinner(SpinnerStyle(99), "test")
	if s.Style() != SpinnerDots {
		t.Error("Invalid style should fall back to SpinnerDots")
	}
}

func TestSpinnerSetLabel(t *testing.T) {
	s := NewSpinner(SpinnerDots, "")
	s.SetLabel("new label")
	if s.Label() != "new label" {
		t.Errorf("SetLabel should update label, got %q", s.Label())
	}
}

func TestSpinnerSetStyle(t *testing.T) {
	s := NewSpinner(SpinnerDots, "")
	s.SetStyle(SpinnerBlock)
	if s.Style() != SpinnerBlock {
		t.Error("SetStyle should change style")
	}
}

func TestSpinnerSetStyleInvalid(t *testing.T) {
	s := NewSpinner(SpinnerDots, "")
	s.SetStyle(SpinnerStyle(99))
	if s.Style() != SpinnerDots {
		t.Error("SetStyle with invalid style should not change")
	}
}

func TestSpinnerSetInterval(t *testing.T) {
	s := NewSpinner(SpinnerDots, "")
	s.SetInterval(50 * time.Millisecond)
}

func TestSpinnerStartStop(t *testing.T) {
	s := NewSpinner(SpinnerDots, "test")
	if s.IsRunning() {
		t.Error("spinner should not be running initially")
	}

	s.Start()
	if !s.IsRunning() {
		t.Error("spinner should be running after Start")
	}

	s.Start()
	if !s.IsRunning() {
		t.Error("spinner should still be running after double Start")
	}

	s.Stop()
	if s.IsRunning() {
		t.Error("spinner should not be running after Stop")
	}

	s.Stop()
}

func TestSpinnerRender(t *testing.T) {
	s := NewSpinner(SpinnerDots, "")
	result := s.Render()
	if result == "" {
		t.Error("Render should return non-empty string")
	}

	frames := spinnerFrameSets[SpinnerDots]
	found := false
	for _, f := range frames {
		if result == f {
			found = true
			break
		}
	}
	if !found {
		t.Errorf("Render returned %q which is not a valid dots frame", result)
	}
}

func TestSpinnerRenderWithLabel(t *testing.T) {
	s := NewSpinner(SpinnerDots, "loading")
	result := s.Render()
	if !strings.Contains(result, "loading") {
		t.Errorf("Render with label should include label, got %q", result)
	}
}

func TestSpinnerRenderWithColor(t *testing.T) {
	s := NewSpinner(SpinnerDots, "")
	result := s.RenderWithColor(ColorThinking)
	if !strings.Contains(result, "\033[38;5;") {
		t.Error("RenderWithColor should include color escape code")
	}
	if !strings.Contains(result, "\033[0m") {
		t.Error("RenderWithColor should reset color")
	}
}

func TestSpinnerRenderWithColorAndLabel(t *testing.T) {
	s := NewSpinner(SpinnerDots, "test")
	result := s.RenderWithColor(ColorPrimary)
	if !strings.Contains(result, "test") {
		t.Error("RenderWithColor with label should include label")
	}
}

func TestSpinnerReset(t *testing.T) {
	s := NewSpinner(SpinnerDots, "")
	s.Start()
	time.Sleep(150 * time.Millisecond)
	s.Stop()
	s.Reset()
	if s.Render() != spinnerFrameSets[SpinnerDots][0] {
		t.Error("Reset should go back to first frame")
	}
}

func TestSpinnerFrameCount(t *testing.T) {
	tests := []struct {
		style    SpinnerStyle
		expected int
	}{
		{SpinnerDots, 10},
		{SpinnerBlock, 4},
		{SpinnerBar, 14},
		{SpinnerArrow, 8},
		{SpinnerCircle, 4},
		{SpinnerPulse, 6},
	}

	for _, tt := range tests {
		s := NewSpinner(tt.style, "")
		if s.FrameCount() != tt.expected {
			t.Errorf("FrameCount for style %d should be %d, got %d", tt.style, tt.expected, s.FrameCount())
		}
	}
}

func TestSpinnerAnimation(t *testing.T) {
	s := NewSpinner(SpinnerDots, "")
	s.SetInterval(50 * time.Millisecond)
	s.Start()

	frames := make(map[string]bool)
	for i := 0; i < 5; i++ {
		frames[s.Render()] = true
		time.Sleep(60 * time.Millisecond)
	}
	s.Stop()

	if len(frames) < 2 {
		t.Error("Spinner should animate through multiple frames")
	}
}

func TestSpinnerProgressBar(t *testing.T) {
	tests := []struct {
		progress float64
		width    int
		wantMin  int
	}{
		{0.0, 10, 10},
		{0.5, 10, 10},
		{1.0, 10, 10},
		{0.5, 20, 20},
	}

	for _, tt := range tests {
		result := ProgressBar(tt.progress, tt.width)
		if len(result) < tt.wantMin {
			t.Errorf("ProgressBar(%f, %d) too short: %q", tt.progress, tt.width, result)
		}
		if !strings.Contains(result, "%") {
			t.Error("ProgressBar should contain percentage")
		}
	}
}

func TestSpinnerProgressBarClamp(t *testing.T) {
	result := ProgressBar(-0.5, 10)
	if !strings.Contains(result, "0%") {
		t.Errorf("Negative progress should clamp to 0%%, got %q", result)
	}

	result = ProgressBar(1.5, 10)
	if !strings.Contains(result, "100%") {
		t.Errorf("Progress >1 should clamp to 100%%, got %q", result)
	}
}

func TestSpinnerTokenBar(t *testing.T) {
	result := TokenBar(500, 1000, 10)
	if !strings.Contains(result, "%") {
		t.Error("TokenBar should contain percentage")
	}
}

func TestSpinnerTokenBarZeroTotal(t *testing.T) {
	result := TokenBar(500, 0, 10)
	if !strings.Contains(result, "500") {
		t.Error("TokenBar with zero total should show token count")
	}
}

func TestSpinnerFrameSets(t *testing.T) {
	for style, frames := range spinnerFrameSets {
		if len(frames) == 0 {
			t.Errorf("Style %d has no frames", style)
		}
		for i, f := range frames {
			if f == "" {
				t.Errorf("Style %d frame %d is empty", style, i)
			}
		}
	}
}
