package station

import "testing"

// A response that has arrived wins over the deadline and over the connection
// ending, even when all of them are ready, which select alone would decide at
// random.
func TestAwaitResponsePrefersAResponseThatHasArrived(t *testing.T) {
	ended := make(chan struct{})
	close(ended)
	for range 1000 {
		response := make(chan callOutcome, 1)
		response <- callOutcome{}
		if _, how := awaitResponse(response, ended, ended); how != gotResponse {
			t.Fatalf("ended with %v although the response had arrived", how)
		}
	}
}

func TestAwaitResponseReportsHowItEnded(t *testing.T) {
	ended := make(chan struct{})
	close(ended)
	open := make(chan struct{})
	for _, test := range []struct {
		name         string
		ctx, session <-chan struct{}
		want         waitEnd
	}{
		{"the deadline", ended, open, endedByContext},
		{"the connection", open, ended, endedByConnection},
		{"both, which the deadline decides", ended, ended, endedByContext},
	} {
		if _, how := awaitResponse(make(chan callOutcome, 1), test.ctx, test.session); how != test.want {
			t.Errorf("%s: ended with %v, want %v", test.name, how, test.want)
		}
	}
}
