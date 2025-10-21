package commands

import (
	"Sidovsk/backloggd-discord-bot/src/store"
	"fmt"
	"log"

	"github.com/bwmarrin/discordgo"
)

func FindUserInfo(session *discordgo.Session, interaction *discordgo.InteractionCreate) {
	options := interaction.ApplicationCommandData().Options
	optionMap := make(map[string]*discordgo.ApplicationCommandInteractionDataOption, len(options))
	for _, opt := range options {
		optionMap[opt.Name] = opt
	}

	err := session.InteractionRespond(interaction.Interaction, &discordgo.InteractionResponse{
		Type: discordgo.InteractionResponseDeferredChannelMessageWithSource,
		Data: &discordgo.InteractionResponseData{
			Content: "Searching user on backloggd...",
		},
	})

	if err != nil {
		log.Printf("Error responding interaction %s", err)
		session.FollowupMessageCreate(interaction.Interaction, true, &discordgo.WebhookParams{
			Content: "Something went wrong.",
		})
	}

	if opt, ok := optionMap["account"]; ok {
		account := opt.StringValue()
		userInfo, _ := store.FindUserInfo(account)

		if userInfo == nil {
			session.FollowupMessageCreate(interaction.Interaction, true, &discordgo.WebhookParams{
				Embeds: []*discordgo.MessageEmbed{
					{
						Description: fmt.Sprintf("User **%s** not found on Backloggd.", account),
						Color:       0x6610f2,
					},
				},
			})
			return
		}
		description := ""
		if len(userInfo.Favorites) > 0 {
			description += "**Favorites**: \n"
			for _, favorite := range userInfo.Favorites {
				description += fmt.Sprintf("> [%s](%s) \n", favorite.Name, favorite.Url)
			}
		}

		session.FollowupMessageCreate(interaction.Interaction, true, &discordgo.WebhookParams{
			Embeds: []*discordgo.MessageEmbed{
				{
					Description: description,
					Color:       0x6610f2,
					Thumbnail: &discordgo.MessageEmbedThumbnail{
						URL: userInfo.Avatar,
					},
					Fields: []*discordgo.MessageEmbedField{
						{
							Name:   "Total played",
							Value:  userInfo.TotalPlayedCount,
							Inline: true,
						},
						{
							Name:   "Played this year",
							Value:  userInfo.YearPlayedCount,
							Inline: true,
						},
					},
					Author: &discordgo.MessageEmbedAuthor{
						IconURL: userInfo.Avatar,
						Name:    userInfo.Name,
						URL:     userInfo.Url,
					},
				},
			},
		})
	}
}
