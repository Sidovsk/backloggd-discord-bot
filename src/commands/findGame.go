package commands

import (
	"Sidovsk/backloggd-discord-bot/src/store"
	"fmt"
	"log"
	"math"
	"strconv"
	"strings"

	"github.com/bwmarrin/discordgo"
)

const MAX_DESCRIPTION_LENGTH = 150

func getStars(rating string) *string {
	ratingValue, err := strconv.ParseFloat(rating, 32)
	if err != nil {
		return nil
	}
	starRating := int(math.Round(ratingValue))
	stars := strings.Repeat("⭐", starRating) // TODO: add half stars
	return &stars
}

func createGameMessage(gameDetails *store.GameDetails, interaction *discordgo.InteractionCreate) *discordgo.WebhookParams {
	if gameDetails == nil {
		return &discordgo.WebhookParams{
			Content: "Game not found",
		}
	}
	var description string
	if len(gameDetails.Authors) > 0 {
		description += "*by "
		for i, author := range gameDetails.Authors {
			description += fmt.Sprintf("[%s](%s)", author.Name, author.Url)
			if i < len(gameDetails.Authors)-1 {
				description += ", "
			}
		}
		description += "*\n"
	}
	if len(gameDetails.Genres) > 0 {
		for _, genre := range gameDetails.Genres {
			description += fmt.Sprintf("`%s` ", genre.Name)
		}
		description += "\n"
	}

	if len(gameDetails.Description) > MAX_DESCRIPTION_LENGTH {
		description += fmt.Sprintf("** %s...**\n", gameDetails.Description[:MAX_DESCRIPTION_LENGTH])
	} else {
		description += fmt.Sprintf("** %s **\n", gameDetails.Description)
	}
	description += "\n"

	stars := getStars(gameDetails.Rating)
	if stars != nil {
		description += fmt.Sprintf("%s %s\n", *stars, gameDetails.Rating)
	}

	if gameDetails.PlayCount != "" {
		description += "  "
		description += fmt.Sprintf("🎮 %s", gameDetails.PlayCount)
	}

	if gameDetails.PlayingCount != "" {
		description += "  "
		description += fmt.Sprintf("▶︎ %s", gameDetails.PlayingCount)
	}

	if gameDetails.ReviewCount != "" {
		description += "  "
		description += fmt.Sprintf("📝 %s", gameDetails.ReviewCount)
	}

	var user *discordgo.MessageEmbedAuthor
	if interaction.Type == discordgo.InteractionMessageComponent {
		user = &discordgo.MessageEmbedAuthor{
			Name:    interaction.Member.DisplayName(),
			IconURL: interaction.Member.AvatarURL(""),
		}
	}
	return &discordgo.WebhookParams{
		Embeds: []*discordgo.MessageEmbed{
			{
				Title:       gameDetails.Title,
				Description: description,
				URL:         gameDetails.Url,
				Color:       0x6610f2,
				Thumbnail: &discordgo.MessageEmbedThumbnail{
					URL: gameDetails.Cover,
				},
				Author: user,
			},
		},
	}
}

func FindDetails(session *discordgo.Session, interaction *discordgo.InteractionCreate, slug string) {
	if interaction.Type == discordgo.InteractionMessageComponent {

		err := session.InteractionRespond(interaction.Interaction, &discordgo.InteractionResponse{
			Type: discordgo.InteractionResponseDeferredChannelMessageWithSource,
			Data: &discordgo.InteractionResponseData{
				Content: "Searching game in backloggd...",
			},
		})

		if err != nil {
			log.Printf("Error responding interaction %s", err)
			session.FollowupMessageCreate(interaction.Interaction, true, &discordgo.WebhookParams{
				Content: "Something went wrong.",
			})
		}
	}
	gameDetails, err := store.FetchGameDetails(slug)

	if err != nil {
		log.Printf("Error fetching game data %s", err)
		session.FollowupMessageCreate(interaction.Interaction, true, &discordgo.WebhookParams{
			Content: "Something went wrong",
		})
	}
	session.FollowupMessageCreate(interaction.Interaction, true, createGameMessage(gameDetails, interaction))
}

func FindGame(session *discordgo.Session, interaction *discordgo.InteractionCreate) {
	options := interaction.ApplicationCommandData().Options
	optionMap := make(map[string]*discordgo.ApplicationCommandInteractionDataOption, len(options))
	for _, opt := range options {
		optionMap[opt.Name] = opt
	}

	err := session.InteractionRespond(interaction.Interaction, &discordgo.InteractionResponse{
		Type: discordgo.InteractionResponseDeferredChannelMessageWithSource,
		Data: &discordgo.InteractionResponseData{
			Content: "Searching game on backloggd...",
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
		gameSlug := searchResult.Suggestions[0].Data.Slug

		if yearOpt, yearExist := optionMap["year"]; yearExist {
			gameYear := yearOpt.StringValue()
			for _, suggestion := range searchResult.Suggestions {
				if gameYear == suggestion.Data.Year {
					gameSlug = suggestion.Data.Slug
					break
				}
			}
		}
		FindDetails(session, interaction, gameSlug)
	}
}
