package main

import (
	"Sidovsk/backloggd-discord-bot/src/config"
	"Sidovsk/backloggd-discord-bot/src/services"
	"os"
	"os/signal"
	"syscall"
)

func main() {
	config.LoadEnv()

	bot := services.DiscordBot{AppId: config.GetEnv[string]("BotAppId")}
	bot.Connect()
	defer bot.Disconnect()

	sc := make(chan os.Signal, 1)
	signal.Notify(sc, syscall.SIGINT, syscall.SIGTERM, os.Interrupt)
	<-sc
}
