package facade

import (
	"bytes"
	"context"
	"errors"
	"testing"
	"time"

	"github.com/goark/gocli/rwi"
)

func TestCommandsRespectParentContext(t *testing.T) {
	for _, command := range []string{"list", "module", "package"} {
		t.Run(command, func(t *testing.T) {
			tests := []struct {
				name string
				ctx  func() (context.Context, context.CancelFunc)
				want error
			}{
				{
					name: "cancelled",
					ctx: func() (context.Context, context.CancelFunc) {
						ctx, cancel := context.WithCancel(context.Background())
						cancel()
						return ctx, cancel
					},
					want: context.Canceled,
				},
				{
					name: "deadline",
					ctx: func() (context.Context, context.CancelFunc) {
						return context.WithDeadline(context.Background(), time.Now().Add(-time.Second))
					},
					want: context.DeadlineExceeded,
				},
			}
			for _, tt := range tests {
				t.Run(tt.name, func(t *testing.T) {
					ctx, cancel := tt.ctx()
					defer cancel()
					var out, errOut bytes.Buffer
					ui := rwi.New(rwi.WithWriter(&out), rwi.WithErrorWriter(&errOut))
					err := newRootCmd(ui, []string{command, "."}).ExecuteContext(ctx)
					if !errors.Is(err, tt.want) {
						t.Fatalf("ExecuteContext() error = %v, want %v", err, tt.want)
					}
					if out.Len() != 0 {
						t.Errorf("unexpected output after cancellation: %s", out.String())
					}
				})
			}
		})
	}
}
