package drill

import (
	"fmt"
	"reflect"
)

const todoSentinel = "TODO"

// TODO marks an unimplemented drill function.
func TODO() {
	panic(todoSentinel)
}

// Runner executes drills inside main() and prints PASS / FAIL / SKIP (TODO).
type Runner struct {
	passed  int
	failed  int
	skipped int
}

// Run executes a single drill check function, catching TODO panics cleanly.
func (r *Runner) Run(name string, fn func(c *Check)) {
	c := &Check{}
	skipped := false

	func() {
		defer func() {
			if rec := recover(); rec != nil {
				if rec == todoSentinel {
					skipped = true
					return
				}
				c.errs = append(c.errs, fmt.Sprintf("panic: %v", rec))
			}
		}()
		fn(c)
	}()

	switch {
	case skipped:
		r.skipped++
		fmt.Printf("SKIP  %s (TODO)\n", name)
	case len(c.errs) > 0:
		r.failed++
		fmt.Printf("FAIL  %s\n", name)
		for _, msg := range c.errs {
			fmt.Printf("      %s\n", msg)
		}
	default:
		r.passed++
		fmt.Printf("PASS  %s\n", name)
	}
}

// Summary prints totals for the drill file.
func (r *Runner) Summary() {
	fmt.Printf("\nSummary: %d passed, %d failed, %d skipped (TODO)\n", r.passed, r.failed, r.skipped)
}

// HasFailures reports whether any check failed.
func (r *Runner) HasFailures() bool {
	return r.failed > 0
}

// Check collects assertion failures within a drill.
type Check struct {
	errs []string
}

// Equal verifies two values are deeply equal.
func (c *Check) Equal(got, want any) {
	if !reflect.DeepEqual(got, want) {
		c.errs = append(c.errs, fmt.Sprintf("got %#v, want %#v", got, want))
	}
}

// True verifies cond is true.
func (c *Check) True(cond bool, msg string) {
	if !cond {
		c.errs = append(c.errs, msg)
	}
}
