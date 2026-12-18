package commands

import (
	"encoding/json"
	"fmt"
	"testing"

	"github.com/disgoorg/disgo/discord"
	"github.com/disgoorg/snowflake/v2"
)

// The cache holds no text channels (see the bot's channel cache policy), and GUILD_CREATE channels
// carry no guild_id, so the pick has to work from the payload alone.
func TestWelcomeChannelPicksFromThePayload(t *testing.T) {
	text := func(id, position int, deny discord.Permissions) string {
		return fmt.Sprintf(`{"id":"%d","type":0,"name":"t","position":%d,"permission_overwrites":[{"id":"%s","type":0,"allow":"0","deny":"%d"}]}`,
			id, position, testGuild, deny)
	}
	mute := discord.PermissionSendMessages
	const second, unset = `"21"`, "null"
	tests := []struct {
		name, system, channels string
		want                   snowflake.ID
	}{
		{"system channel", second, text(20, 0, 0) + "," + text(21, 1, 0), 21},
		{"first by position", unset, text(20, 1, 0) + "," + text(21, 0, 0), 21},
		{"muted system channel", second, text(20, 0, 0) + "," + text(21, 1, mute), 20},
		{"nowhere to post", unset, text(20, 0, mute), 0},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			c := testCommands(t, 0, 0)
			c.client.Caches.AddRole(discord.Role{ID: testGuild, GuildID: testGuild, Permissions: welcomeNeeds})
			var g discord.GatewayGuild
			raw := fmt.Sprintf(`{"id":"%s","system_channel_id":%s,"channels":[%s]}`, testGuild, tt.system, tt.channels)
			if err := json.Unmarshal([]byte(raw), &g); err != nil {
				t.Fatalf("decode guild: %v", err)
			}
			if got, ok := c.welcomeChannel(&g); got != tt.want || ok != (tt.want != 0) {
				t.Errorf("welcomeChannel = %s, %t, want %s", got, ok, tt.want)
			}
		})
	}
}
