// Copyright (c) 2020-2021 Uber Technologies, Inc.
//
// Permission is hereby granted, free of charge, to any person obtaining a copy
// of this software and associated documentation files (the "Software"), to deal
// in the Software without restriction, including without limitation the rights
// to use, copy, modify, merge, publish, distribute, sublicense, and/or sell
// copies of the Software, and to permit persons to whom the Software is
// furnished to do so, subject to the following conditions:
//
// The above copyright notice and this permission notice shall be included in
// all copies or substantial portions of the Software.
//
// THE SOFTWARE IS PROVIDED "AS IS", WITHOUT WARRANTY OF ANY KIND, EXPRESS OR
// IMPLIED, INCLUDING BUT NOT LIMITED TO THE WARRANTIES OF MERCHANTABILITY,
// FITNESS FOR A PARTICULAR PURPOSE AND NONINFRINGEMENT. IN NO EVENT SHALL THE
// AUTHORS OR COPYRIGHT HOLDERS BE LIABLE FOR ANY CLAIM, DAMAGES OR OTHER
// LIABILITY, WHETHER IN AN ACTION OF CONTRACT, TORT OR OTHERWISE, ARISING FROM,
// OUT OF OR IN CONNECTION WITH THE SOFTWARE OR THE USE OR OTHER DEALINGS IN
// THE SOFTWARE.

package fx

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"go.uber.org/multierr"
)

func TestLifecycle(t *testing.T) {
	t.Run("Start", func(t *testing.T) {
		var (
			start1 bool
			start2 bool
			stop1  bool
			stop2  bool
		)
		l := &lifecycle{logger: NewNopLogger()}
		l.Append(Hook{
			OnStart: func(context.Context) error {
				start1 = true
				return nil
			},
			OnStop: func(context.Context) error {
				stop1 = true
				return nil
			},
		})
		l.Append(Hook{
			OnStart: func(context.Context) error {
				start2 = true
				return nil
			},
			OnStop: func(context.Context) error {
				stop2 = true
				return nil
			},
		})

		assert.NoError(t, l.Start(context.Background()))
		assert.True(t, start1)
		assert.True(t, start2)

		assert.NoError(t, l.Stop(context.Background()))
		assert.True(t, stop1)
		assert.True(t, stop2)
	})

	t.Run("StartError", func(t *testing.T) {
		var (
			start1 bool
			start2 bool
		)
		l := &lifecycle{logger: NewNopLogger()}
		l.Append(Hook{
			OnStart: func(context.Context) error {
				start1 = true
				return errors.New("start1 error")
			},
		})
		l.Append(Hook{
			OnStart: func(context.Context) error {
				start2 = true
				return nil
			},
		})

		assert.Error(t, l.Start(context.Background()))
		assert.True(t, start1)
		assert.False(t, start2)
	})

	t.Run("StopError", func(t *testing.T) {
		var (
			stop1 bool
			stop2 bool
		)
		l := &lifecycle{logger: NewNopLogger()}
		l.Append(Hook{
			OnStop: func(context.Context) error {
				stop1 = true
				return errors.New("stop1 error")
			},
		})
		l.Append(Hook{
			OnStop: func(context.Context) error {
				stop2 = true
				return errors.New("stop2 error")
			},
		})

		err := l.Stop(context.Background())
		assert.Error(t, err)
		assert.Len(t, multierr.Errors(err), 2)
		assert.True(t, stop1)
		assert.True(t, stop2)
	})
}

func TestHookErrorPropagation(t *testing.T) {
	var (
		stop1 bool
		stop2 bool
		stop3 bool
	)
	l := &lifecycle{logger: NewNopLogger()}
	// Register three OnStop hooks.
	// Hook 1 (first registered, last executed)
	l.Append(Hook{
		OnStop: func(context.Context) error {
			stop1 = true
			return nil
		},
	})
	// Hook 2 (second registered, second executed)
	l.Append(Hook{
		OnStop: func(context.Context) error {
			stop2 = true
			return nil
		},
	})
	// Hook 3 (third registered, first executed)
	l.Append(Hook{
		OnStop: func(context.Context) error {
			stop3 = true
			return errors.New("stop error")
		},
	})

	err := l.Stop(context.Background())
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "stop error")
	assert.True(t, stop1, "first hook should have executed")
	assert.True(t, stop2, "second hook should have executed")
	assert.True(t, stop3, "third hook should have executed")
}

func TestContextCancellationSurvival(t *testing.T) {
	var (
		stop1 = make(chan struct{})
		stop2 = make(chan struct{})
	)
	l := &lifecycle{logger: NewNopLogger()}
	
	ctx, cancel := context.WithCancel(context.Background())
	
	// Hook 1 (first registered, last executed)
	l.Append(Hook{
		OnStop: func(ctx context.Context) error {
			close(stop1)
			return nil
		},
	})
	// Hook 2 (second registered, first executed)
	l.Append(Hook{
		OnStop: func(ctx context.Context) error {
			close(stop2)
			cancel() // Cancel the context during execution of the first executed hook
			return ctx.Err()
		},
	})

	err := l.Stop(ctx)
	assert.Error(t, err)
	
	// Wait for stop1 to be closed, or timeout
	select {
	case <-stop1:
		// Success
	case <-time.After(time.Second):
		t.Fatal("subsequent hook was not invoked or did not complete in time")
	}
	
	select {
	case <-stop2:
		// Success
	default:
		t.Fatal("first executed hook did not run")
	}
}
