package fsm_test

import (
	"context"
	"fmt"
	"sync"
	"testing"

	"github.com/looplab/fsm"
)

func TestCompiledTransitionsShareDefinitionsOnly(t *testing.T) {
	events := fsm.Events{{Name: "run", Src: []string{"new"}, Dst: "ready"}}
	table := fsm.CompileEvents(events)
	events[0].Src[0] = "changed"
	var group sync.WaitGroup
	for i := 0; i < 32; i++ {
		group.Add(1)
		go func(i int) {
			defer group.Done()
			calls := 0
			name := fmt.Sprint(i)
			f := table.NewFSM("new", fsm.Callbacks{"enter_ready": func(_ context.Context, e *fsm.Event) {
				v, _ := e.FSM.Metadata("id")
				if v != name {
					t.Errorf("wrong callback instance: %v, want %s", v, name)
				}
				calls++
			}})
			if _, exists := f.Metadata("id"); exists {
				t.Error("shared metadata")
			}
			f.SetMetadata("id", name)
			if err := f.Event(context.Background(), "run"); err != nil || f.Current() != "ready" || calls != 1 {
				t.Errorf("transition: %v, state %s, %d calls", err, f.Current(), calls)
			}
		}(i)
	}
	group.Wait()
}
