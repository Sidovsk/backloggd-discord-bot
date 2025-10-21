package config

import (
	"log"
	"reflect"

	"github.com/joho/godotenv"
)

type Environment struct {
	BotToken           string
	BotAppId           string
	FirebaseSdkKeyPath string
}

var environment Environment

func LoadEnv() {
	env, err := godotenv.Read()

	if err != nil {
		log.Fatalf("Error loading envs %s", err.Error())
	}
	environment = Environment{
		BotToken:           env["BOT_TOKEN"],
		BotAppId:           env["BOT_APP_ID"],
		FirebaseSdkKeyPath: env["FIREBASE_SDK_KEY_PATH"]}
}

func GetEnv[R comparable](key string) R {
	value := reflect.ValueOf(environment).FieldByName(key)
	if !value.IsValid() {
		var zero R
		return zero
	}
	return value.Interface().(R)
}
