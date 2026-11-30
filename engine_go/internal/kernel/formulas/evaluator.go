package formulas

import (
	"fmt"
	"math/rand/v2"

	"github.com/expr-lang/expr/vm"
)

// Evaluator runs compiled formula programs against an environment map.
// It is designed to be reused across multiple evaluations by updating the
// env map in place (avoiding allocations in the Hot Path).
//
// An Evaluator is NOT safe for concurrent use: it owns one reusable VM whose
// stack and scratch buffers persist between runs (vm.Run would otherwise build
// a fresh VM, and allocate, on every evaluation).
type Evaluator struct {
	env map[string]any
	vm  vm.VM
	// rng is the engine generator, kept here so build-time helpers that compile
	// a throwaway Registry (see NewRegistryWithRand) draw from the same stream.
	rng *rand.Rand
}

// NewEvaluator creates an Evaluator with a pre-allocated environment map.
func NewEvaluator(initialCapacity int) *Evaluator {
	if initialCapacity < 64 {
		initialCapacity = 64
	}
	return &Evaluator{
		env: make(map[string]any, initialCapacity),
	}
}

// SetRand records the engine generator (nil keeps the registry default).
func (e *Evaluator) SetRand(g *rand.Rand) { e.rng = g }

// Rand returns the generator recorded with SetRand, or nil.
func (e *Evaluator) Rand() *rand.Rand { return e.rng }

// Env returns the internal environment map for direct manipulation.
// Callers should set variable values here before calling Run/RunInt/RunFloat.
func (e *Evaluator) Env() map[string]any {
	return e.env
}

// Set sets a variable in the environment.
func (e *Evaluator) Set(name string, value any) {
	e.env[name] = value
}

// The shared table of pre-boxed integers covers [boxedIntMin, boxedIntMax).
// Negatives matter: "never" memory values are -1.
const (
	boxedIntMin = -1024
	boxedIntMax = 1 << 16
)

// boxedInts[v-boxedIntMin] holds v already converted to an interface. Storing
// an int > 255 in a map[string]any allocates (Go boxes it on the heap); reusing
// these shared, read-only values makes SetInt allocation-free inside the range.
// Built once at start-up (about 1.5 MB) and never written afterwards, so it is
// safe for concurrent readers.
var boxedInts = func() []any {
	t := make([]any, boxedIntMax-boxedIntMin)
	for i := range t {
		t[i] = i + boxedIntMin
	}
	return t
}()

// SetInt sets an integer variable. It does not allocate for values in
// [-1024, 65536) or when the variable already holds the same value.
func (e *Evaluator) SetInt(name string, value int) {
	if value >= boxedIntMin && value < boxedIntMax {
		e.env[name] = boxedInts[value-boxedIntMin]
		return
	}
	if old, ok := e.env[name].(int); ok && old == value {
		return
	}
	e.env[name] = value
}

// SetFloat sets a float64 variable. It skips the write (and the allocation
// that boxing a float64 costs) when the variable already holds the same value,
// the usual case for genotype and fixed morphology across ticks.
func (e *Evaluator) SetFloat(name string, value float64) {
	if old, ok := e.env[name].(float64); ok && old == value {
		return
	}
	e.env[name] = value
}

// Clear removes all variables from the environment.
func (e *Evaluator) Clear() {
	for k := range e.env {
		delete(e.env, k)
	}
}

// Run executes a compiled program and returns the raw result.
func (e *Evaluator) Run(program *vm.Program) (any, error) {
	result, err := e.vm.Run(program, e.env)
	if err != nil {
		return nil, fmt.Errorf("formula eval: %w", err)
	}
	return result, nil
}

// RunInt executes a compiled program and returns the result as int, rounded
// to the nearest integer like the legacy Calculate.GetInt (see roundToInt).
func (e *Evaluator) RunInt(program *vm.Program) (int, error) {
	result, err := e.Run(program)
	if err != nil {
		return 0, err
	}
	return roundToInt(result), nil
}

// RunFloat executes a compiled program and returns the result as float64.
func (e *Evaluator) RunFloat(program *vm.Program) (float64, error) {
	result, err := e.Run(program)
	if err != nil {
		return 0, err
	}
	return toFloat64(result), nil
}

// RunProgram is a convenience method that takes a *Program from the registry.
func (e *Evaluator) RunProgram(p *Program) (any, error) {
	if p == nil {
		return 0, nil
	}
	return e.Run(p.Compiled)
}

// RunProgramInt evaluates a Program and returns int.
func (e *Evaluator) RunProgramInt(p *Program) (int, error) {
	if p == nil {
		return 0, nil
	}
	return e.RunInt(p.Compiled)
}

// RunProgramFloat evaluates a Program and returns float64.
func (e *Evaluator) RunProgramFloat(p *Program) (float64, error) {
	if p == nil {
		return 0, nil
	}
	return e.RunFloat(p.Compiled)
}

// EvalRegistryInt is a convenience that looks up a key in the registry and evaluates as int.
func EvalRegistryInt(reg *Registry, eval *Evaluator, key string) (int, error) {
	p := reg.Get(key)
	if p == nil {
		return 0, fmt.Errorf("formula key not found: %s", key)
	}
	return eval.RunInt(p.Compiled)
}

// EvalRegistryFloat is a convenience that looks up a key and evaluates as float64.
func EvalRegistryFloat(reg *Registry, eval *Evaluator, key string) (float64, error) {
	p := reg.Get(key)
	if p == nil {
		return 0, fmt.Errorf("formula key not found: %s", key)
	}
	return eval.RunFloat(p.Compiled)
}
