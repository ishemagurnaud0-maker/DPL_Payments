package config

import (
	"errors"
	"fmt"
	"slices"
	"strconv"
	"strings"
	"time"
)

// Struct Env reads from the environment variables. It doesn't stop at the first problem:
//it collects them all so, a misconfigured service reports
// everything thats wrong


type Env struct {
	lookup func(key string) (string, bool)
    problems []string
}


func New(lookup func(key string) (string, bool)) *Env {
	return &Env{lookup: lookup}
} 

// get helper func gets the value of the variable without surrounding spaces

func (e *Env) Get(key string) (string, bool) {
	v,_ := e.lookup(key)
	v = strings.TrimSpace(v)

	return v, v != ""
}

// Invalid records a problem with a variable

func (e *Env) Invalid(key string, problem string) {
	e.problems = append(e.problems, key + ": " + problem )
}

// Err returns nil when each variable is valid. Otherwise ut returns a single 
// error that lists every problem , one per line
func (e *Env) Err() error {
	if len(e.problems) == 0 {
		return nil
	}

	return errors.New("invalid configuration:\n " + strings.Join(e.problems, "\n "))
}

// String returns the variable's value or def if it is unset.


func (e *Env) String(key, def string) string {
	if v, ok := e.Get(key); ok {
		return v
	}
	return def
}

// Required returns the variable's value, and records a problem if it is unset

func (e *Env) Required(key string) string {
	v, ok := e.Get(key)
	if(!ok) {
		e.Invalid(key, "required but not set")
	}

	return v
}

//Oneof returns a the variable's value or default when not set and records a problem when it is not of allowed type


func (e *Env) OneOf(key, def string, allowed ...string) string {
	value := e.String(key,def)
	if !slices.Contains(allowed,value) {
		e.Invalid(key, fmt.Sprintf("Value %q is not allowed.", value))
	}
	
	return value
}


// Parse returns the variable converted by parse or def if it is unset. A 
// value that doesn't parse is recorded 

func Parse[T any] (e *Env, key string, def T, parse func(string) (T, error)) T {
	v, ok := e.Get(key)
	if !ok {
		return def
	}
	x, err := parse(v)
	if err != nil {
		e.Invalid(key, fmt.Sprintf("invalid value %q", v))
		return def
	}
	return x
}

// Int returns the value as a whole number or a def if not set
func (e *Env) Int(key string, def int) int {
	return Parse(e, key, def, strconv.Atoi)
}

// Duration returns the variable as a duration such as 5s 130ms or def if not set

func (e *Env) Duration(key string, def time.Duration) time.Duration {
	return Parse(e, key, def, time.ParseDuration)
}


