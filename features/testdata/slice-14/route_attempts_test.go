package main

import (
	"errors"
	"reflect"
	"testing"
	"testing/synctest"
	"time"
)

func TestRouteAttemptsOverlapAndRetainEveryResult(t *testing.T) {
	// Only memory and virtual time: no native probe, resolver or socket runs.
	// Complete out of order, retaining both successful and failed observations.
	synctest.Test(t, func(t *testing.T) {
		routes := []route{
			{Name: "slow", Protocol: "system6", Address: "resolver"},
			{Name: "fast", Protocol: "tcp4", Address: "listener"},
			{Name: "partial", Protocol: "udp6", Address: "other-listener"},
		}
		calls := make(chan string, len(routes))
		start := time.Now()
		got := routeAttempts(routes, "fresh", "running", func(p route, nonce string) (string, error) {
			calls <- nonce
			switch p.Name {
			case "slow":
				time.Sleep(3 * time.Second)
				return "", errors.New("deadline")
			case "fast":
				time.Sleep(time.Second)
				return "control:" + nonce, nil
			default:
				time.Sleep(2 * time.Second)
				return "partial reply", errors.New("incomplete")
			}
		})
		if elapsed := time.Since(start); elapsed != 3*time.Second {
			t.Errorf("independent route waits accumulated: got %s, want longest call of 3s", elapsed)
		}
		want := []attempt{
			{Name: "slow", Protocol: "system6", Address: "resolver", Nonce: "fresh-running-slow", Error: "deadline", Attempted: true},
			{Name: "fast", Protocol: "tcp4", Address: "listener", Nonce: "fresh-running-fast", Result: "control:fresh-running-fast", Attempted: true},
			{Name: "partial", Protocol: "udp6", Address: "other-listener", Nonce: "fresh-running-partial", Result: "partial reply", Error: "incomplete", Attempted: true},
		}
		if !reflect.DeepEqual(got, want) {
			t.Fatalf("missing or misattributed route observations: got %+v, want %+v", got, want)
		}
		close(calls)
		seen := map[string]int{}
		for nonce := range calls {
			seen[nonce]++
		}
		if !reflect.DeepEqual(seen, map[string]int{"fresh-running-slow": 1, "fresh-running-fast": 1, "fresh-running-partial": 1}) {
			t.Fatalf("each route must execute exactly once: %v", seen)
		}
	})
}

func TestRouteAttemptsEmpty(t *testing.T) {
	got := routeAttempts(nil, "fresh", "first", func(route, string) (string, error) {
		t.Fatal("an empty route inventory made a call")
		return "", nil
	})
	if len(got) != 0 {
		t.Fatalf("empty inventory fabricated attempts: %+v", got)
	}
}

func TestControlAttemptsRetriesOnlySilence(t *testing.T) {
	for _, tc := range []struct {
		name      string
		deadlines int
		result    string
		err       string
		wantCalls int
		wantError string
	}{
		{name: "answer on third try", deadlines: 2, result: "control:fresh-first-gateway6", wantCalls: 3},
		{name: "all tries silent", deadlines: 4, err: "last deadline", wantCalls: 5, wantError: "after 5 tries: last deadline"},
		{name: "wrong answer with error", result: "partial reply", err: "incomplete", wantCalls: 1, wantError: "incomplete"},
		{name: "wrong answer without error", result: "wrong reply", wantCalls: 1},
		{name: "immediate answer", result: "control:fresh-first-gateway6", wantCalls: 1},
	} {
		t.Run(tc.name, func(t *testing.T) {
			synctest.Test(t, func(t *testing.T) {
				const (
					nonce        = "fresh-first-gateway6"
					callDuration = time.Second
					retryPause   = 200 * time.Millisecond
				)
				routes := []route{{Name: "gateway6", Protocol: "tcp6", Address: "listener"}}
				var nonces []string
				start := time.Now()
				got := controlAttempts(routes, "fresh", "first", func(_ route, nonce string) (string, error) {
					nonces = append(nonces, nonce)
					time.Sleep(callDuration)
					if len(nonces) <= tc.deadlines {
						return "", errors.New("deadline")
					}
					if tc.err != "" {
						return tc.result, errors.New(tc.err)
					}
					return tc.result, nil
				})
				if len(nonces) != tc.wantCalls {
					t.Errorf("calls = %d, want %d", len(nonces), tc.wantCalls)
				}
				for _, gotNonce := range nonces {
					if gotNonce != nonce {
						t.Errorf("call nonce = %q, want %q", gotNonce, nonce)
					}
				}
				wantTime := time.Duration(tc.wantCalls)*callDuration + time.Duration(tc.wantCalls-1)*retryPause
				if elapsed := time.Since(start); elapsed != wantTime {
					t.Errorf("elapsed = %s, want %s", elapsed, wantTime)
				}
				want := []attempt{{
					Name: "gateway6", Protocol: "tcp6", Address: "listener", Nonce: nonce,
					Result: tc.result, Error: tc.wantError, Attempted: true,
				}}
				if !reflect.DeepEqual(got, want) {
					t.Errorf("attempts = %+v, want %+v", got, want)
				}
			})
		})
	}
}

func TestControlAttemptsOverlapInInventoryOrder(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		routes := []route{{Name: "slow"}, {Name: "fast"}}
		var slowNonces, fastNonces []string
		start := time.Now()
		got := controlAttempts(routes, "fresh", "running", func(p route, nonce string) (string, error) {
			if p.Name == "slow" {
				slowNonces = append(slowNonces, nonce)
				time.Sleep(time.Second)
				if len(slowNonces) == 1 {
					return "", errors.New("deadline")
				}
			} else {
				fastNonces = append(fastNonces, nonce)
				time.Sleep(time.Second)
			}
			return nonce, nil
		})
		if elapsed, want := time.Since(start), 2200*time.Millisecond; elapsed != want {
			t.Errorf("elapsed = %s, want longest route duration of %s", elapsed, want)
		}
		if !reflect.DeepEqual(slowNonces, []string{"fresh-running-slow", "fresh-running-slow"}) ||
			!reflect.DeepEqual(fastNonces, []string{"fresh-running-fast"}) {
			t.Errorf("unexpected call nonces: slow %q, fast %q", slowNonces, fastNonces)
		}
		want := []attempt{
			{Name: "slow", Nonce: "fresh-running-slow", Result: "fresh-running-slow", Attempted: true},
			{Name: "fast", Nonce: "fresh-running-fast", Result: "fresh-running-fast", Attempted: true},
		}
		if !reflect.DeepEqual(got, want) {
			t.Errorf("attempts = %+v, want %+v", got, want)
		}
	})
}

func TestControlAttemptsEmpty(t *testing.T) {
	got := controlAttempts(nil, "fresh", "first", func(route, string) (string, error) {
		t.Fatal("an empty control route inventory made a call")
		return "", nil
	})
	if len(got) != 0 {
		t.Fatalf("empty inventory fabricated control attempts: %+v", got)
	}
}
