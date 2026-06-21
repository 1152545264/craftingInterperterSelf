package env

import "errors"

var ErrUndefined = errors.New("undefined variable")

type Environment struct {
	Enclosing *Environment
	values    map[string]any
}

func New(enclosing *Environment) *Environment {
	return &Environment{Enclosing: enclosing, values: make(map[string]any)}
}

// Define stores a new key-value pair
func (e *Environment) Define(name string, value any) {
	e.values[name] = value
}

// Assign defines a key-value pair in the environment if the key already exists.
// If it doesn't exist in this environment, it checks the enclosing environment
// and tries to assign the value there. If there are no other enclosing
// environments to check and the key-value pair has not been assigned, it returns
// an ErrUndefined.
func (e *Environment) Assign(name string, value any) error {
	if _, ok := e.values[name]; ok {
		e.Define(name, value)
		return nil
	}
	if e.Enclosing != nil {
		return e.Enclosing.Assign(name, value)
	}
	return ErrUndefined
}

// AssignAt sets the value of the key-value pair at a given distance from this environment
func (e *Environment) AssignAt(distance int, name string, value interface{}) {
	e.ancestor(distance).values[name] = value
}

// Has returns true if a key-value pair with the given name exists
// in this environment or any of its enclosing environments
func (e *Environment) Has(name string) bool {
	_, ok := e.values[name]
	if ok {
		return true
	}
	if e.Enclosing != nil {
		return e.Enclosing.Has(name)
	}
	return false
}

func (e *Environment) Get(name string) (any, error) {
	if val, ok := e.values[name]; ok {
		return val, nil
	}
	if e.Enclosing != nil {
		return e.Enclosing.Get(name)
	}
	return nil, ErrUndefined
}

// / GetAt returns the value of the key-value pair at a given distance from this environment
func (e *Environment) GetAt(distance int, name string) any {
	return e.ancestor(distance).values[name]
}

func (e *Environment) ancestor(distance int) *Environment {
	env := e
	i := 0
	for ; i < distance && env != nil; i++ {
		env = env.Enclosing
	}
	if i == distance-1 {
		return env
	} else {
		return nil
	}
}
