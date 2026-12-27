package github

import (
	"context"
	"os"
	"testing"

	"github.com/whosonfirst/go-webhookd/v4"
	"github.com/whosonfirst/go-webhookd/v4/transformation"
)

func TestRepeatedHaltFilters(t *testing.T) {
	body, err := os.ReadFile("fixtures/events/flights.json")
	if err != nil {
		t.Fatal(err)
	}

	ctx := context.Background()
	for _, scheme := range []string{"githubcommits", "githubrepo"} {
		t.Run(scheme, func(t *testing.T) {
			for _, tc := range []struct {
				query string
				halt  bool
			}{
				{"halt_on_author=other&halt_on_author=^sfomuseumbot$", true},
				{"halt_on_author=sfomuseumbot&halt_on_author=other", true},
				{"halt_on_message=other&halt_on_message=^append+SWIM", true},
				{"halt_on_message=&halt_on_message=SWIM", true},
				{"halt_on_author=other&halt_on_message=SWIM", true},
				{"halt_on_author=other&halt_on_author=&halt_on_message=missing", false},
			} {
				tr, err := transformation.NewTransformation(ctx, scheme+"://?"+tc.query)
				if err != nil {
					t.Fatalf("%s: %v", tc.query, err)
				}
				out, werr := tr.Transform(ctx, body)
				if tc.halt {
					if werr == nil || werr.Code != webhookd.HaltEvent || len(out) != 0 {
						t.Errorf("%s: expected a halt without output, got %v and %d bytes", tc.query, werr, len(out))
					}
				} else if werr != nil || len(out) == 0 {
					t.Errorf("%s: expected output, got %v and %d bytes", tc.query, werr, len(out))
				}
			}

			for _, key := range []string{"halt_on_author", "halt_on_message"} {
				if _, err := transformation.NewTransformation(ctx, scheme+"://?"+key+"=ok&"+key+"=%5B"); err == nil {
					t.Errorf("accepted invalid second %s expression", key)
				}
			}
		})
	}
}
