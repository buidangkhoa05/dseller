package images

import "context"

// maxDecoding is small because of the memory: 40 million pixels can need 1 GB. See "Files" in
// docs/product/architecture.md before changing it.
const maxDecoding = 2

// turns limits how many images are decoded at once. Each value in the channel is a taken turn.
type turns chan struct{}

func newTurns() turns {
	return make(turns, maxDecoding)
}

// take waits until a turn is free or the context ends.
func (t turns) take(ctx context.Context) error {
	// When both are ready, select picks one at random.
	if err := ctx.Err(); err != nil {
		return err
	}

	select {
	case t <- struct{}{}:
		return nil
	case <-ctx.Done():
		return ctx.Err()
	}
}

func (t turns) giveBack() {
	<-t
}
