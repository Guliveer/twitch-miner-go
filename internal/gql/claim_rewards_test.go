package gql

import (
	"context"
	"testing"
)

func TestClaimDropRewardsAcceptsLimitedStatus(t *testing.T) {
	transport := &mockTransport{respBody: `{"data":{"claimDropRewards":{"status":"LIMITED"}}}`}
	client := newTestGQLClient(transport)

	claimed, err := client.ClaimDropRewards(context.Background(), "123#campaign#reward-group")
	if err != nil {
		t.Fatalf("ClaimDropRewards returned an error: %v", err)
	}
	if !claimed {
		t.Fatal("expected LIMITED to be treated as an accepted claim")
	}
	vars := transport.getCapturedVars(t)
	input, ok := vars["input"].(map[string]any)
	if !ok || input["dropInstanceID"] != "123#campaign#reward-group" {
		t.Fatalf("unexpected claim variables: %#v", vars)
	}
}
