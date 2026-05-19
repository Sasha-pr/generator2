package avatar

import (
	"encoding/json"
	"fmt"
	"image"
	"image/color"
	"image/png"
	"math/rand"
	"os"
	"strings"
	"time"

	"github.com/golang/freetype"
)

type ColorInfo struct {
	Name string `json:"name"`
	Hex  string `json:"hex"`
	R    int    `json:"r"`
	G    int    `json:"g"`
	B    int    `json:"b"`
}

var colorsList []ColorInfo

func LoadColors(path string) error {
	file, err := os.Open(path)
	if err != nil {
		colorsList = getFallbackColors()
		return fmt.Errorf("не удалось загрузить файл цветов (%s), используются стандартные цвета: %w", path, err)
	}
	defer file.Close()

	err = json.NewDecoder(file).Decode(&colorsList)
	if err != nil {
		colorsList = getFallbackColors()
		return fmt.Errorf("ошибка парсинга файла цветов (%s), используются стандартные цвета: %w", path, err)
	}

	if len(colorsList) == 0 {
		colorsList = getFallbackColors()
		return fmt.Errorf("файл цветов (%s) пуст, используются стандартные цвета", path)
	}

	return nil
}

func getFallbackColors() []ColorInfo {
	return []ColorInfo{
		{Name: "Красный", Hex: "#E74C3C", R: 231, G: 76, B: 60},
		{Name: "Синий", Hex: "#3498DB", R: 52, G: 152, B: 219},
		{Name: "Зелёный", Hex: "#2ECC71", R: 46, G: 204, B: 113},
		{Name: "Оранжевый", Hex: "#F39C12", R: 243, G: 156, B: 18},
		{Name: "Фиолетовый", Hex: "#9B59B6", R: 155, G: 89, B: 182},
		{Name: "Тёмно-синий", Hex: "#34495E", R: 52, G: 73, B: 94},
	}
}

func init() {
	rand.Seed(time.Now().UnixNano())
}

func GetRandomColor() ColorInfo {
	return colorsList[rand.Intn(len(colorsList))]
}

func GetAllColors() []ColorInfo {
	return colorsList
}

func GetColorByHex(hexColor string) (*ColorInfo, error) {
	for _, color := range colorsList {
		if strings.EqualFold(color.Hex, hexColor) {
			return &color, nil
		}
	}
	return nil, fmt.Errorf("цвет с HEX %s не найден", hexColor)
}

func GetContrastColor(bgColor color.RGBA) color.Color {
	brightness := 0.299*float64(bgColor.R) + 0.587*float64(bgColor.G) + 0.114*float64(bgColor.B)
	if brightness > 128 {
		return color.Black
	}
	return color.White
}

func TruncateEmail(email string, maxLen int) string {
	if email == "" {
		return ""
	}

	atIndex := strings.Index(email, "@")
	if atIndex == -1 {
		if len(email) <= maxLen {
			return email
		}
		return email[:maxLen] + "..."
	}

	localPart := email[:atIndex]
	if len(localPart) <= maxLen {
		return localPart
	}
	return localPart[:maxLen] + "..."
}

func GenerateAvatar(email string, outputPath string, customSize ...int) (string, error) {
	size := AppConfig.AvatarWidth
	if len(customSize) > 0 && customSize[0] > 0 {
		size = customSize[0]
	}

	fontBytes, err := os.ReadFile(AppConfig.ImageOutFontPath)
	if err != nil {
		return "", fmt.Errorf("ошибка загрузки шрифта: %w", err)
	}

	f, err := freetype.ParseFont(fontBytes)
	if err != nil {
		return "", fmt.Errorf("ошибка парсинга шрифта: %w", err)
	}

	bgColorInfo := GetRandomColor()
	bgColor := color.RGBA{
		R: uint8(bgColorInfo.R),
		G: uint8(bgColorInfo.G),
		B: uint8(bgColorInfo.B),
		A: 255,
	}

	textColor := GetContrastColor(bgColor)

	img := image.NewRGBA(image.Rect(0, 0, size, size))
	for y := 0; y < size; y++ {
		for x := 0; x < size; x++ {
			img.Set(x, y, bgColor)
		}
	}

	var letter string
	if len(email) > 0 {
		letter = strings.ToUpper(string(email[0]))
	} else {
		letter = "?"
	}

	c := freetype.NewContext()
	c.SetDPI(72)
	c.SetFont(f)
	c.SetFontSize(float64(AppConfig.AvatarFontSize))
	c.SetClip(img.Bounds())
	c.SetDst(img)
	c.SetSrc(image.NewUniform(textColor))

	x := size/2 - AppConfig.AvatarFontSize/3
	y := size/2 + AppConfig.AvatarFontSize/3

	point := freetype.Pt(x, y)
	_, err = c.DrawString(letter, point)
	if err != nil {
		return "", fmt.Errorf("ошибка отрисовки текста: %w", err)
	}

	outFile, err := os.Create(outputPath)
	if err != nil {
		return "", fmt.Errorf("ошибка создания файла: %w", err)
	}
	defer outFile.Close()

	err = png.Encode(outFile, img)
	if err != nil {
		return "", fmt.Errorf("ошибка кодирования PNG: %w", err)
	}

	return bgColorInfo.Hex, nil
}

func (c *ColorInfo) IsLight() bool {
	brightness := 0.299*float64(c.R) + 0.587*float64(c.G) + 0.114*float64(c.B)
	return brightness > 128
}

func GenerateAvatarWithColor(email, outputPath, hexColor string, fontSize int, customSize ...int) (string, error) {
	size := AppConfig.AvatarWidth
	if len(customSize) > 0 && customSize[0] > 0 {
		size = customSize[0]
	}

	if fontSize <= 0 {
		fontSize = AppConfig.AvatarFontSize
	}

	fontBytes, err := os.ReadFile(AppConfig.ImageOutFontPath)
	if err != nil {
		return "", fmt.Errorf("ошибка загрузки шрифта: %w", err)
	}

	f, err := freetype.ParseFont(fontBytes)
	if err != nil {
		return "", fmt.Errorf("ошибка парсинга шрифта: %w", err)
	}

	bgColorInfo, err := GetColorByHex(hexColor)
	if err != nil {
		return "", err
	}

	bgColor := color.RGBA{
		R: uint8(bgColorInfo.R),
		G: uint8(bgColorInfo.G),
		B: uint8(bgColorInfo.B),
		A: 255,
	}

	textColor := GetContrastColor(bgColor)

	img := image.NewRGBA(image.Rect(0, 0, size, size))
	for y := 0; y < size; y++ {
		for x := 0; x < size; x++ {
			img.Set(x, y, bgColor)
		}
	}

	var letter string
	if len(email) > 0 {
		letter = strings.ToUpper(string(email[0]))
	} else {
		letter = "?"
	}

	c := freetype.NewContext()
	c.SetDPI(72)
	c.SetFont(f)
	c.SetFontSize(float64(fontSize))
	c.SetClip(img.Bounds())
	c.SetDst(img)
	c.SetSrc(image.NewUniform(textColor))

	x := size/2 - fontSize/3
	y := size/2 + fontSize/3

	point := freetype.Pt(x, y)
	_, err = c.DrawString(letter, point)
	if err != nil {
		return "", fmt.Errorf("ошибка отрисовки текста: %w", err)
	}

	outFile, err := os.Create(outputPath)
	if err != nil {
		return "", fmt.Errorf("ошибка создания файла: %w", err)
	}
	defer outFile.Close()

	err = png.Encode(outFile, img)
	if err != nil {
		return "", fmt.Errorf("ошибка кодирования PNG: %w", err)
	}

	return bgColorInfo.Hex, nil
}
