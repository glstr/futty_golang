package drama

import (
	"time"
)

func (s *defaultDramaService) workerLoop() {
	ticker := time.NewTicker(1200 * time.Millisecond)
	defer ticker.Stop()
	for {
		select {
		case <-s.stopCh:
			return
		case <-ticker.C:
			s.tickOnce()
		}
	}
}

func (s *defaultDramaService) tickOnce() {
	type task struct {
		projectIdx int
		jobIdx     int
		shotID     uint64
		provider   string
		prompt     string
		shotCopy   Shot
	}
	var todo *task

	_ = s.store.withLock(func() error {
		for pi := range s.store.data.Projects {
			p := &s.store.data.Projects[pi]
			if p.QueuePaused {
				continue
			}
			for ji := range p.Jobs {
				j := &p.Jobs[ji]
				if j.Status != StatusQueued || j.Kind != "video" {
					continue
				}
				sh, epi, shi, ok := findShot(p, j.ShotID)
				if !ok {
					j.Status = StatusFailed
					j.ErrorMsg = "shot missing"
					continue
				}
				j.Status = StatusRunning
				j.StartedAt = time.Now().Unix()
				sh.Status = StatusRunning
				p.Episodes[epi].Shots[shi] = *sh
				todo = &task{
					projectIdx: pi, jobIdx: ji, shotID: j.ShotID,
					provider: j.Provider, prompt: sh.Prompt, shotCopy: *sh,
				}
				return nil
			}
		}
		return nil
	})

	if todo == nil {
		return
	}

	// Simulate outside lock.
	resultURL, cost, err := MockRenderShot(&todo.shotCopy)
	if todo.provider != "mock" && todo.provider != "" {
		// Non-mock without real SDK: fail with readable message for demo switch.
		if !s.store.snapshot().MockMode {
			err = errProviderUnavailable(todo.provider)
		}
	}

	_ = s.store.withLock(func() error {
		if todo.projectIdx < 0 || todo.projectIdx >= len(s.store.data.Projects) {
			return nil
		}
		p := &s.store.data.Projects[todo.projectIdx]
		if todo.jobIdx < 0 || todo.jobIdx >= len(p.Jobs) {
			return nil
		}
		j := &p.Jobs[todo.jobIdx]
		if j.ID == 0 || j.ShotID != todo.shotID {
			// indices may have shifted; locate by shot+running
			for i := range p.Jobs {
				if p.Jobs[i].ShotID == todo.shotID && p.Jobs[i].Status == StatusRunning {
					j = &p.Jobs[i]
					break
				}
			}
		}
		sh, epi, shi, ok := findShot(p, todo.shotID)
		now := time.Now().Unix()
		if err != nil {
			j.Status = StatusFailed
			j.ErrorMsg = err.Error()
			j.FinishedAt = now
			if ok {
				sh.Status = StatusFailed
				sh.ErrorMsg = err.Error()
				p.Episodes[epi].Shots[shi] = *sh
			}
		} else {
			unit := cost
			if s.store.data.UnitCostVideo > 0 {
				unit = s.store.data.UnitCostVideo
			}
			j.Status = StatusSuccess
			j.CostEstimate = unit
			j.FinishedAt = now
			j.ErrorMsg = ""
			p.CostEstimate += unit
			if ok {
				sh.Status = StatusSuccess
				sh.ResultURL = resultURL
				sh.ErrorMsg = ""
				p.Episodes[epi].Shots[shi] = *sh
			}
		}
		p.UpdatedAt = now
		return nil
	})
}

func errProviderUnavailable(name string) error {
	return &providerErr{msg: name + " 未配置密钥（请开 Mock 或换 mock Provider）"}
}

type providerErr struct{ msg string }

func (e *providerErr) Error() string { return e.msg }
