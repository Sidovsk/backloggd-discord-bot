package services

import (
	"Sidovsk/backloggd-discord-bot/src/commands"
	"Sidovsk/backloggd-discord-bot/src/config"
	"log"
	"strings"

	"github.com/bwmarrin/discordgo"
)

var (
	botCommands = []discordgo.ApplicationCommand{
		{
			Name:        "game",
			Type:        discordgo.ChatApplicationCommand,
			Description: "Displays a game's information",
			Options: []*discordgo.ApplicationCommandOption{
				{
					Type:        discordgo.ApplicationCommandOptionString,
					Name:        "name",
					Description: "Game name",
					Required:    true,
				},
				{
					Type:        discordgo.ApplicationCommandOptionString,
					Name:        "year",
					Description: "Game year",
					Required:    false,
				},
			},
		},
		{
			Name:        "search",
			Type:        discordgo.ChatApplicationCommand,
			Description: "Displays search result",
			Options: []*discordgo.ApplicationCommandOption{
				{
					Type:        discordgo.ApplicationCommandOptionString,
					Name:        "name",
					Description: "Game name",
					Required:    true,
				},
			},
		},
		{
			Name:        "user",
			Type:        discordgo.ChatApplicationCommand,
			Description: "Displays a user's information",
			Options: []*discordgo.ApplicationCommandOption{
				{
					Type:        discordgo.ApplicationCommandOptionString,
					Name:        "account",
					Description: "Backloggd account name",
					Required:    true,
				},
			},
		},
		{
			Name:        "follow",
			Type:        discordgo.ChatApplicationCommand,
			Description: "Follow Backloggd account on this channel",
			Options: []*discordgo.ApplicationCommandOption{
				{
					Type:        discordgo.ApplicationCommandOptionString,
					Name:        "account",
					Description: "Backloggd account name",
					Required:    true,
				},
			},
		},
	}
	botCommandHandlers = map[string]func(s *discordgo.Session, i *discordgo.InteractionCreate){
		"game":   commands.FindGame,
		"search": commands.SearchGames,
		"user":   commands.FindUserInfo,
	}
	botComponentHandlers = map[string]func(s *discordgo.Session, i *discordgo.InteractionCreate, param string){
		"fetchDetail": commands.FindDetails,
	}
)

type DiscordBot struct {
	AppId      string
	session    *discordgo.Session
	commandIds map[string]string
}

func (bot *DiscordBot) Connect() {
	session, botErr := discordgo.New("Bot " + config.GetEnv[string]("BotToken"))
	if botErr != nil {
		log.Fatalf("Bot creation failed %s", botErr.Error())
	}
	session.AddHandler(func(s *discordgo.Session, r *discordgo.Ready) {
		log.Println("Discord bot running")
	})

	session.AddHandler(func(s *discordgo.Session, i *discordgo.InteractionCreate) {
		switch i.Type {
		case discordgo.InteractionApplicationCommand:
			if h, ok := botCommandHandlers[i.ApplicationCommandData().Name]; ok {
				h(s, i)
			}
		case discordgo.InteractionMessageComponent:
			customID := i.MessageComponentData().CustomID
			handlerData := strings.Split(customID, "_")
			handlerName := handlerData[0]
			param := handlerData[1]
			if h, ok := botComponentHandlers[handlerName]; ok {
				h(s, i, param)
			}
		}
	})

	bot.commandIds = make(map[string]string, len(botCommands))

	for _, cmd := range botCommands {
		log.Println(bot.AppId)
		rcmd, err := session.ApplicationCommandCreate(bot.AppId, "", &cmd)
		if err != nil {
			log.Fatalf("Cannot create slash command %q: %v", cmd.Name, err)
		}

		bot.commandIds[rcmd.ID] = rcmd.Name
	}
	connErr := session.Open()
	if connErr != nil {
		log.Fatalf("Connection to discord failed %s", connErr.Error())
	}
	bot.session = session
}

func (bot *DiscordBot) Disconnect() {
	bot.session.Close()
}
