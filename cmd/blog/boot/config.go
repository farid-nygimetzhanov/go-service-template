package boot

import (
	"fmt"
	"go-service-template/config"
	"go-service-template/pkg/cfgutil"
	"go-service-template/pkg/colorutil"
	"os"
	"sync"
)

var (
	cfg  config.Config
	once sync.Once
)

// InitConfig загружает и возвращает конфигурацию приложения (singleton конфигурации)
func InitConfig() *config.Config {
	once.Do(func() {
		fmt.Println(colorutil.Yellow("Loading configs..."))

		err := cfgutil.LoadConfig(&cfg)
		if err != nil {
			fmt.Println(colorutil.Fata(err.Error()))
			os.Exit(1)
		}

		fmt.Println(colorutil.Green("Configs loaded successfully!"))
	})

	return &cfg
}
