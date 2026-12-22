package chatai

import (
	"testing"

	"github.com/bwmarrin/discordgo"
)

func TestMainChatSkipsAI(t *testing.T) {
	// A message in this channel must return before reading settings or calling an AI backend.
	service := &Service{}
	service.HandleMessage(nil, &discordgo.MessageCreate{Message: &discordgo.Message{
		GuildID:   "1380152947199049879",
		ChannelID: "1524784143538327683",
		Author:    &discordgo.User{ID: "member"},
		Content:   "<@bot> Server Minecraft bị lỗi, giúp mình với?",
		Mentions:  []*discordgo.User{{ID: "bot"}},
		Attachments: []*discordgo.MessageAttachment{
			{Filename: "error.png", ContentType: "image/png"},
		},
	}})
}
