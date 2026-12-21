package chatai

import (
	"testing"

	"github.com/bwmarrin/discordgo"
)

func TestKiyomcSupportQuestionScope(t *testing.T) {
	t.Setenv("KIYOMC_SUPPORT_API_KEY", "test-only")
	session, err := discordgo.New("Bot test-only")
	if err != nil {
		t.Fatal(err)
	}
	guild := &discordgo.Guild{
		ID:      kiyomcSupportGuild,
		OwnerID: "owner",
		Roles:   []*discordgo.Role{{ID: "admin", Permissions: discordgo.PermissionAdministrator}},
	}
	if err := session.State.GuildAdd(guild); err != nil {
		t.Fatal(err)
	}
	msg := &discordgo.MessageCreate{Message: &discordgo.Message{
		GuildID: guild.ID, Content: "Ad ơi server Bedrock bị lỗi", Author: &discordgo.User{ID: "customer"}, Member: &discordgo.Member{},
	}}
	if !isKiyomcSupportQuestion(session, msg) {
		t.Fatal("expected a customer's support question")
	}
	msg.Member.Roles = []string{"admin"}
	if isKiyomcSupportQuestion(session, msg) {
		t.Fatal("administrator messages must not trigger the public support fallback")
	}
	msg.Member.Roles = nil
	msg.GuildID = "another-guild"
	if isKiyomcSupportQuestion(session, msg) {
		t.Fatal("another guild must not trigger the KiyoMC public support fallback")
	}
}
