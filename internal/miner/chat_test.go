package miner

import (
	"testing"

	"github.com/Guliveer/twitch-miner-go/internal/model"
)

func TestChatRequired(t *testing.T) {
	tests := []struct {
		name      string
		streamers []*model.Streamer
		want      bool
	}{
		{name: "no streamers", want: false},
		{name: "nil settings", streamers: []*model.Streamer{{}}, want: false},
		{name: "all chat disabled", streamers: []*model.Streamer{{Settings: &model.StreamerSettings{Chat: model.ChatNever}}}, want: false},
		{name: "chat enabled", streamers: []*model.Streamer{{Settings: &model.StreamerSettings{Chat: model.ChatAlways}}}, want: true},
		{name: "one streamer needs chat", streamers: []*model.Streamer{{Settings: &model.StreamerSettings{Chat: model.ChatNever}}, {Settings: &model.StreamerSettings{Chat: model.ChatOnline}}}, want: true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := chatRequired(tt.streamers); got != tt.want {
				t.Fatalf("chatRequired() = %v, want %v", got, tt.want)
			}
		})
	}
}
