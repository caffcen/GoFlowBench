package pipeline

import (
	"context"
	"fmt"
	"sync"
)

// Stage represents a processing stage in a pipeline.
type Stage struct {
	Name    string
	Handler func(ctx context.Context, input interface{}) (interface{}, error)
}

// Pipeline chains multiple stages together.
type Pipeline struct {
	stages []Stage
}

// NewPipeline creates an empty pipeline.
func NewPipeline() *Pipeline {
	return &Pipeline{
		stages: make([]Stage, 0),
	}
}

// AddStage appends a processing stage to the pipeline.
func (p *Pipeline) AddStage(name string, handler func(ctx context.Context, input interface{}) (interface{}, error)) {
	p.stages = append(p.stages, Stage{Name: name, Handler: handler})
}

// Run executes all stages sequentially, passing output of each to the next.
func (p *Pipeline) Run(ctx context.Context, input interface{}) (interface{}, error) {
	current := input
	for _, stage := range p.stages {
		select {
		case <-ctx.Done():
			return nil, ctx.Err()
		default:
		}

		result, err := stage.Handler(ctx, current)
		if err != nil {
			return nil, fmt.Errorf("stage %s failed: %w", stage.Name, err)
		}
		current = result
	}
	return current, nil
}

// FanOut distributes input to multiple workers and collects results.
func FanOut(ctx context.Context, inputs []interface{}, worker func(ctx context.Context, input interface{}) (interface{}, error), concurrency int) ([]interface{}, error) {
	if concurrency <= 0 {
		concurrency = len(inputs)
	}

	results := make([]interface{}, len(inputs))
	errs := make([]error, len(inputs))
	sem := make(chan struct{}, concurrency)

	var wg sync.WaitGroup
	for i, input := range inputs {
		wg.Add(1)
		go func(idx int, in interface{}) {
			defer wg.Done()
			sem <- struct{}{}
			defer func() { <-sem }()

			result, err := worker(ctx, in)
			results[idx] = result
			errs[idx] = err
		}(i, input)
	}
	wg.Wait()

	for _, err := range errs {
		if err != nil {
			return results, err
		}
	}
	return results, nil
}

// Merge combines multiple channels into one.
func Merge(channels ...<-chan int) <-chan int {
	out := make(chan int)
	var wg sync.WaitGroup

	for _, ch := range channels {
		wg.Add(1)
		go func(c <-chan int) {
			defer wg.Done()
			for val := range c {
				out <- val
			}
		}(ch)
	}

	go func() {
		wg.Wait()
		close(out)
	}()

	return out
}

// Generator produces a sequence of integers on a channel.
func Generator(ctx context.Context, start, end int) <-chan int {
	out := make(chan int)
	go func() {
		defer close(out)
		for i := start; i <= end; i++ {
			select {
			case <-ctx.Done():
				return
			case out <- i:
			}
		}
	}()
	return out
}

func unusedConcurrencyHelper() {
	fmt.Println("never called")
}
