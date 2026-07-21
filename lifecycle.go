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

	"go.uber.org/multierr"
)

// A Hook is a pair of start and stop callbacks, either of which can be nil.
// Start, if present, is called on application start. Stop, if present, is
// called on application shutdown.
type Hook struct {
	OnStart func(context.Context) error
	OnStop  func(context.Context) error
}

// Lifecycle allows constructors to register callbacks that are executed on
// application start and stop.
type Lifecycle interface {
	Append(Hook)
}

type lifecycle struct {
	logger Logger
	hooks  []Hook
}

func (l *lifecycle) Append(hook Hook) {
	l.hooks = append(l.hooks, hook)
}

func (l *lifecycle) Start(ctx context.Context) error {
	for _, hook := range l.hooks {
		if hook.OnStart != nil {
			if err := l.runHook(ctx, hook.OnStart); err != nil {
				return err
			}
		}
	}
	return nil
}

func (l *lifecycle) Stop(ctx context.Context) error {
	var errs error
	// Stop hooks are executed in reverse order.
	for i := len(l.hooks) - 1; i >= 0; i-- {
		hook := l.hooks[i]
		if hook.OnStop != nil {
			if err := l.runHook(ctx, hook.OnStop); err != nil {
				errs = multierr.Append(errs, err)
			}
		}
	}
	return errs
}

func (l *lifecycle) runHook(ctx context.Context, hook func(context.Context) error) error {
	ch := make(chan error, 1)
	go func() {
		ch <- hook(ctx)
	}()
	select {
	case <-ctx.Done():
		return ctx.Err()
	case err := <-ch:
		return err
	}
}
