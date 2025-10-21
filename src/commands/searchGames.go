package commands

import (
	"Sidovsk/backloggd-discord-bot/src/store"
	"fmt"
	"log"
	"math"

	"github.com/bwmarrin/discordgo"
)

func createSearchResultMessage(gameName string, suggestions []store.GameSuggestion) *discordgo.WebhookParams {
	resultLength := int(math.Min(5, float64(len(suggestions))))
	buttons := make([]discordgo.MessageComponent, resultLength)
	for i := 0; i < resultLength; i++ {
		suggestion := suggestions[i]
		buttons[i] = discordgo.Button{
			Label:    fmt.Sprintf("%s (%s)", suggestion.Data.Title, suggestion.Data.Year),
			Style:    discordgo.PrimaryButton,
			Disabled: false,
			CustomID: fmt.Sprintf("fetchDetail_%s", suggestion.Data.Slug),
		}
	}

	return &discordgo.WebhookParams{
		Embeds: []*discordgo.MessageEmbed{
			{
				Description: fmt.Sprintf("Search result for **%s**:", gameName),
				Color:       0x6610f2,
			},
		},
		Components: []discordgo.MessageComponent{
			discordgo.ActionsRow{
				Components: buttons,
			},
		},
	}
}

func SearchGames(session *discordgo.Session, interaction *discordgo.InteractionCreate) {
	options := interaction.ApplicationCommandData().Options
	optionMap := make(map[string]*discordgo.ApplicationCommandInteractionDataOption, len(options))
	for _, opt := range options {
		optionMap[opt.Name] = opt
	}

	err := session.InteractionRespond(interaction.Interaction, &discordgo.InteractionResponse{
		Type: discordgo.InteractionResponseDeferredChannelMessageWithSource,
		Data: &discordgo.InteractionResponseData{
			Content: "Searching games on backloggd...",
		},
	})

	if err != nil {
		log.Printf("Error responding interaction %s", err)
		session.FollowupMessageCreate(interaction.Interaction, true, &discordgo.WebhookParams{
			Content: "Something went wrong.",
		})
	}

	if opt, ok := optionMap["name"]; ok {
		gameName := opt.StringValue()
		searchResult, err := store.SearchGames(gameName)
		if err != nil {
			log.Printf("Error searching game %s", err)
			session.FollowupMessageCreate(interaction.Interaction, true, &discordgo.WebhookParams{
				Content: "Something went wrong.",
			})
		}

		if searchResult == nil || len(searchResult.Suggestions) == 0 {
			session.FollowupMessageCreate(interaction.Interaction, true, &discordgo.WebhookParams{
				Content: "Game not found.",
			})
			return
		}
		session.FollowupMessageCreate(interaction.Interaction, true, createSearchResultMessage(gameName, searchResult.Suggestions))
	}
}
