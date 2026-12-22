package videophash

import (
	"context"
	"image"
	"sync"
)

// frames takes all frames. Stash seeks fast until a frame fails, takes that one
// again with the accurate seek and stays with it for the rest. The two can give
// different pictures, so the switch has to come at the same frame.
func (h *Hasher) frames(ctx context.Context, input string, times []float64) (frames []image.Image, accurate bool, err error) {
	frames = make([]image.Image, len(times))
	p := &progress{tell: h.OnFrame, total: len(times)}
	failed, err := h.take(ctx, input, times, frames, 0, false, p)
	if err == nil {
		return frames, false, nil
	}
	if ctx.Err() != nil || h.FastSeekOnly {
		return nil, false, err
	}
	if _, err = h.take(ctx, input, times, frames, failed, true, p); err != nil {
		return nil, true, err
	}
	return frames, true, nil
}

// take fills frames from the one at from on. On failure it returns the first
// frame that failed; all before it are done.
func (h *Hasher) take(ctx context.Context, input string, times []float64, frames []image.Image, from int, accurate bool, p *progress) (failed int, err error) {
	var mu sync.Mutex
	next, end := from, len(times)
	p.from(from)
	var wg sync.WaitGroup
	for range min(max(h.Workers, 1), len(times)) {
		wg.Go(func() {
			for {
				mu.Lock()
				i := next
				next++
				stop := i >= end
				mu.Unlock()
				if stop {
					return
				}
				img, frameErr := h.frame(ctx, input, times[i], accurate)
				mu.Lock()
				if frameErr == nil {
					frames[i] = img
					p.one()
				} else if i < end {
					// Later frames are of no use now, earlier ones still are.
					end, failed, err = i, i, &FrameError{Index: i, Time: times[i], Err: frameErr}
				}
				mu.Unlock()
			}
		})
	}
	wg.Wait()
	return failed, err
}

// progress counts frames. After a switch to the accurate seek some are taken a
// second time; the caller does not see the count fall.
type progress struct {
	tell              func(done, total int)
	done, told, total int
}

func (p *progress) from(done int) { p.done = done }

func (p *progress) one() {
	p.done++
	if p.tell != nil && p.done > p.told {
		p.told = p.done
		p.tell(p.done, p.total)
	}
}
