package task

import (
	"context"
	"errors"
	"slices"
	"sync"

	"av-split-mygo/internal/media"
)

var ErrAlreadyRunning = errors.New("a split task is already running")

// Manager serializes split work and owns its cancellation context.
type Manager struct {
	mu          sync.Mutex
	state       State
	cancel      context.CancelFunc
	nextID      uint64
	ffmpegPath  string
	ffprobePath string
	onChange    func(State)
}

// NewManager creates a task manager bound to the bundled media executables.
func NewManager(ffmpegPath, ffprobePath string, onChange func(State)) *Manager {
	return &Manager{
		state:       State{Status: Idle, OverallFraction: 0},
		ffmpegPath:  ffmpegPath,
		ffprobePath: ffprobePath,
		onChange:    onChange,
	}
}

// Start validates a request and starts one serial output task in the background.
func (m *Manager) Start(parent context.Context, request media.Request, info media.MediaInfo) (uint64, error) {
	if err := media.ValidateRequest(request, info); err != nil {
		return 0, err
	}
	m.mu.Lock()
	if m.state.Status == Running {
		m.mu.Unlock()
		return 0, ErrAlreadyRunning
	}
	m.nextID++
	id := m.nextID
	ctx, cancel := context.WithCancel(parent)
	m.cancel = cancel
	m.state = State{ID: id, Status: Running, OverallFraction: 0, Total: len(request.VideoFormats) + len(request.AudioFormats)}
	state := cloneState(m.state)
	m.mu.Unlock()
	m.notify(state)
	go m.run(ctx, id, request, info)
	return id, nil
}

// Cancel stops the active FFmpeg process and prevents later formats from starting.
func (m *Manager) Cancel(id uint64) bool {
	m.mu.Lock()
	defer m.mu.Unlock()
	if m.state.ID != id || m.state.Status != Running || m.cancel == nil {
		return false
	}
	m.cancel()
	return true
}

// Snapshot returns a copy of the most recent task state.
func (m *Manager) Snapshot() State {
	m.mu.Lock()
	defer m.mu.Unlock()
	return cloneState(m.state)
}

func (m *Manager) run(ctx context.Context, id uint64, request media.Request, info media.MediaInfo) {
	result, err := media.Split(ctx, m.ffmpegPath, m.ffprobePath, request, info, func(progress media.TaskProgress) {
		m.update(id, func(state *State) {
			state.CurrentFormat = progress.Format
			state.OverallFraction = progress.OverallFraction
			state.Completed = progress.Completed
			state.Succeeded = progress.Succeeded
			state.Total = progress.Total
		})
	})
	m.update(id, func(state *State) {
		state.Outputs = slices.Clone(result.Outputs)
		state.Completed = len(result.Outputs)
		state.Succeeded = 0
		for _, output := range result.Outputs {
			if output.Err == nil {
				state.Succeeded++
			} else if state.Error == "" {
				state.Error = output.Err.Error()
			}
		}
		if result.Cancelled || errors.Is(ctx.Err(), context.Canceled) {
			state.Status = Cancelled
		} else if err != nil {
			state.Status = Failed
			state.Error = err.Error()
		} else if state.Succeeded == len(result.Outputs) && state.Succeeded == state.Total {
			state.Status = Success
			state.OverallFraction = 1
		} else if state.Succeeded > 0 {
			state.Status = PartialSuccess
			state.OverallFraction = 1
		} else {
			state.Status = Failed
			state.OverallFraction = 1
		}
		state.CurrentFormat = ""
		state.Total = max(state.Total, len(request.VideoFormats)+len(request.AudioFormats))
		state.Completed = max(state.Completed, len(result.Outputs))
		m.cancel = nil
	})
}

func (m *Manager) update(id uint64, change func(*State)) {
	m.mu.Lock()
	if m.state.ID != id {
		m.mu.Unlock()
		return
	}
	change(&m.state)
	state := cloneState(m.state)
	m.mu.Unlock()
	m.notify(state)
}

func (m *Manager) notify(state State) {
	if m.onChange != nil {
		m.onChange(state)
	}
}

func cloneState(state State) State {
	state.Outputs = slices.Clone(state.Outputs)
	return state
}

