package avatar

import (
	"os"
)

// Config – настройки проекта, которые можно переопределить при использовании как библиотеки.
type Config struct {
	ImageOutWidth    int
	ImageOutHeight   int
	ImageOutFontSize int
	ImageOutFontPath string

	ErrorBgColor   string
	ErrorTextColor string

	SuccessBgColor   string
	SuccessTextColor string

	AvatarWidth     int
	AvatarHeight    int
	AvatarFontSize  int
	AvatarTextColor string

	DarkColor  string
	LightColor string

	DirPermission0755  os.FileMode
	FilePermission0644 os.FileMode

	SaveAvatarToPath      string
	MaxTextTruncateLength int
}

// NewDefaultConfig возвращает конфигурацию со значениями по умолчанию.
func NewDefaultConfig() *Config {
	return &Config{
		ImageOutWidth:    400,
		ImageOutHeight:   300,
		ImageOutFontSize: 20,
		ImageOutFontPath: "fonts/ShareTechMono.ttf",

		ErrorBgColor:   "#ffffff",
		ErrorTextColor: "#e21613",

		SuccessBgColor:   "#ffffff",
		SuccessTextColor: "#000000",

		AvatarWidth:     300,
		AvatarHeight:    300,
		AvatarFontSize:  45,
		AvatarTextColor: "#ffffff",

		DarkColor:  "#000000",
		LightColor: "#ffffff",

		DirPermission0755:  0755,
		FilePermission0644: 0644,

		SaveAvatarToPath:      "uploads",
		MaxTextTruncateLength: 2,
	}
}

var AppConfig *Config

// LoadConfig загружает конфигурацию, если передан путь, иначе использует значения по умолчанию
func LoadConfig(path string) error {
	if path == "" {
		AppConfig = NewDefaultConfig()
		return nil
	}

	// TODO: загрузка из JSON файла, если нужно
	AppConfig = NewDefaultConfig()
	return nil
}
