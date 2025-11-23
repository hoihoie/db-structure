package app

import "eCommerce/config"

type App struct {
	config *config.Config
}

func NewApp(config *config.Config) *App {
	a := &App{
		config: config,
	}
	return a
}
