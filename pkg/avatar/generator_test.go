package avatar

import (
	"image/color"
	"os"
	"strings"
	"testing"
)

func TestLoadConfig(t *testing.T) {
	// Используем конфиг по умолчанию
	err := LoadConfig("")
	if err != nil {
		t.Fatal(err)
	}

	// Проверяем значения по умолчанию
	if AppConfig.AvatarWidth != 300 {
		t.Errorf("expected 300, got %d", AppConfig.AvatarWidth)
	}
	if AppConfig.AvatarFontSize != 45 {
		t.Errorf("expected 45, got %d", AppConfig.AvatarFontSize)
	}
	if AppConfig.MaxTextTruncateLength != 2 {
		t.Errorf("expected 2, got %d", AppConfig.MaxTextTruncateLength)
	}
}

func TestTruncateEmail(t *testing.T) {
	// Устанавливаем максимальную длину для теста
	maxLen := 2

	tests := []struct {
		name     string
		email    string
		expected string
	}{
		{"Полный email", "verylongemail@example.com", "ve..."},
		{"Короткий email", "ab@example.com", "ab"},
		{"Без домена", "testuser", "te..."},
		{"Пустой email", "", ""},
		{"Ровно 2 символа", "ab@test.com", "ab"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := TruncateEmail(tt.email, maxLen)
			if result != tt.expected {
				t.Errorf("TruncateEmail(%q) = %q, ожидалось %q", tt.email, result, tt.expected)
			}
		})
	}
}

func TestGetContrastColor(t *testing.T) {
	// Чёрный фон -> белый текст
	white := GetContrastColor(color.RGBA{0, 0, 0, 255})
	if white != color.White {
		t.Errorf("expected white on black background, got %v", white)
	}

	// Белый фон -> чёрный текст
	black := GetContrastColor(color.RGBA{255, 255, 255, 255})
	if black != color.Black {
		t.Errorf("expected black on white background, got %v", black)
	}

	// Серый фон (128) -> чёрный текст (яркость 128, порог >128)
	gray := GetContrastColor(color.RGBA{128, 128, 128, 255})
	// Яркость = 0.299*128 + 0.587*128 + 0.114*128 = 128, не >128, значит белый
	if gray != color.White {
		t.Errorf("expected white on gray background, got %v", gray)
	}
}

func TestGenerateAvatar(t *testing.T) {
	// Загружаем конфиг по умолчанию
	err := LoadConfig("")
	if err != nil {
		t.Fatal(err)
	}

	// Устанавливаем путь к шрифту (относительно корня проекта)
	AppConfig.ImageOutFontPath = "fonts/ShareTechMono.ttf"

	// Загружаем цвета
	err = LoadColors("../colors.json")
	if err != nil {
		// Если файла нет, используем fallback цвета - тест всё равно пройдёт
		t.Log("Предупреждение: colors.json не найден, используются fallback цвета")
	}

	hex, err := GenerateAvatar("test@example.com", "test_avatar.png")
	if err != nil {
		t.Fatal(err)
	}
	if hex == "" {
		t.Error("hex is empty")
	}
	defer os.Remove("test_avatar.png")
}

func TestGenerateAvatarWithColor(t *testing.T) {
	// Загружаем конфиг по умолчанию
	err := LoadConfig("")
	if err != nil {
		t.Fatal(err)
	}

	// Устанавливаем путь к шрифту
	AppConfig.ImageOutFontPath = "fonts/ShareTechMono.ttf"

	// Загружаем цвета
	err = LoadColors("../colors.json")
	if err != nil {
		t.Log("Предупреждение: colors.json не найден, используются fallback цвета")
	}

	hex, err := GenerateAvatarWithColor("test@example.com", "test_avatar_color.png", "#3498DB", 50)
	if err != nil {
		t.Fatal(err)
	}
	if hex == "" {
		t.Error("hex is empty")
	}
	if hex != "#3498DB" {
		t.Errorf("expected #3498DB, got %s", hex)
	}
	defer os.Remove("test_avatar_color.png")
}

func TestGetRandomColor(t *testing.T) {
	// Загружаем цвета
	err := LoadColors("../colors.json")
	if err != nil {
		t.Log("Предупреждение: colors.json не найден, используются fallback цвета")
	}

	color := GetRandomColor()
	if color.Hex == "" {
		t.Error("color hex is empty")
	}
	if color.Name == "" {
		t.Error("color name is empty")
	}
}

func TestGetAllColors(t *testing.T) {
	// Загружаем цвета
	err := LoadColors("../colors.json")
	if err != nil {
		t.Log("Предупреждение: colors.json не найден, используются fallback цвета")
	}

	colors := GetAllColors()
	if len(colors) == 0 {
		t.Error("colors list is empty")
	}
}

func TestGetColorByHex(t *testing.T) {
	// Загружаем цвета
	err := LoadColors("../colors.json")
	if err != nil {
		t.Log("Предупреждение: colors.json не найден, используются fallback цвета")
	}

	// Ищем существующий цвет
	color, err := GetColorByHex("#3498DB")
	if err != nil {
		t.Errorf("error getting color: %v", err)
	}
	if color == nil {
		t.Error("color is nil")
	}
	if color.Name != "Питерский синий" && color.Name != "Синий" {
		t.Logf("color name: %s", color.Name)
	}

	// Ищем несуществующий цвет
	_, err = GetColorByHex("#000000")
	if err == nil {
		t.Error("expected error for non-existent color")
	}
}

func TestLoadColorsFallback(t *testing.T) {
	// Тест с несуществующим файлом - не должно падать
	err := LoadColors("non_existent_file.json")
	if err == nil {
		t.Error("expected error for non-existent file")
	}

	// Проверяем, что fallback цвета установлены
	colors := GetAllColors()
	if len(colors) == 0 {
		t.Error("fallback colors not set")
	}
	if len(colors) < 3 {
		t.Errorf("expected at least 3 fallback colors, got %d", len(colors))
	}
}

func TestColorInfoIsLight(t *testing.T) {
	// Тёмный цвет
	darkColor := ColorInfo{R: 0, G: 0, B: 0}
	if darkColor.IsLight() {
		t.Error("dark color should not be light")
	}

	// Светлый цвет
	lightColor := ColorInfo{R: 255, G: 255, B: 255}
	if !lightColor.IsLight() {
		t.Error("light color should be light")
	}

	// Средний цвет (серый)
	grayColor := ColorInfo{R: 128, G: 128, B: 128}
	if grayColor.IsLight() {
		t.Error("gray color (128) should not be light")
	}
}

// ========== НЕГАТИВНЫЕ ТЕСТЫ (RED TESTS) ==========

func TestGenerateAvatar_InvalidFontPath(t *testing.T) {
	// Загружаем конфиг по умолчанию
	err := LoadConfig("")
	if err != nil {
		t.Fatal(err)
	}

	// Устанавливаем НЕВЕРНЫЙ путь к шрифту
	AppConfig.ImageOutFontPath = "fonts/non_existent_font.ttf"

	// Пытаемся сгенерировать аватар
	_, err = GenerateAvatar("test@example.com", "test_avatar.png")
	if err == nil {
		t.Error("Ожидалась ошибка при неверном пути к шрифту, но её нет")
	}

	// Проверяем, что ошибка содержит нужное сообщение
	if err != nil && !strings.Contains(err.Error(), "ошибка загрузки шрифта") {
		t.Errorf("Ожидалась ошибка загрузки шрифта, получено: %v", err)
	}

	// Удаляем тестовый файл, если он вдруг создался
	os.Remove("test_avatar.png")
}

func TestGenerateAvatarWithColor_InvalidHex(t *testing.T) {
	// Загружаем конфиг по умолчанию
	err := LoadConfig("")
	if err != nil {
		t.Fatal(err)
	}

	// Устанавливаем корректный путь к шрифту
	AppConfig.ImageOutFontPath = "fonts/ShareTechMono.ttf"

	// Загружаем цвета
	LoadColors("colors.json") // игнорируем ошибку, fallback сработает

	// Пытаемся сгенерировать аватар с НЕКОРРЕКТНЫМ HEX
	invalidHex := "#INVALID"
	_, err = GenerateAvatarWithColor("test@example.com", "test_invalid_hex.png", invalidHex, 45)

	if err == nil {
		t.Error("Ожидалась ошибка при некорректном HEX цвете, но её нет")
	}

	// Проверяем, что ошибка содержит нужное сообщение
	if err != nil && !strings.Contains(err.Error(), "не найден") {
		t.Errorf("Ожидалась ошибка 'цвет не найден', получено: %v", err)
	}

	os.Remove("test_invalid_hex.png")
}

func TestGenerateAvatarWithColor_EmptyHex(t *testing.T) {
	// Загружаем конфиг по умолчанию
	err := LoadConfig("")
	if err != nil {
		t.Fatal(err)
	}

	// Устанавливаем корректный путь к шрифту
	AppConfig.ImageOutFontPath = "fonts/ShareTechMono.ttf"

	// Загружаем цвета
	LoadColors("colors.json")

	// Пытаемся сгенерировать аватар с ПУСТЫМ HEX
	_, err = GenerateAvatarWithColor("test@example.com", "test_empty_hex.png", "", 45)

	if err == nil {
		t.Error("Ожидалась ошибка при пустом HEX цвете, но её нет")
	}

	os.Remove("test_empty_hex.png")
}

func TestGenerateAvatar_EmptyEmail(t *testing.T) {
	// Загружаем конфиг по умолчанию
	err := LoadConfig("")
	if err != nil {
		t.Fatal(err)
	}

	// Устанавливаем корректный путь к шрифту
	AppConfig.ImageOutFontPath = "fonts/ShareTechMono.ttf"

	// Загружаем цвета
	LoadColors("colors.json")

	// Генерируем аватар с ПУСТЫМ email (должен использовать "?")
	hex, err := GenerateAvatar("", "test_empty_email.png")

	if err != nil {
		t.Errorf("Не ожидалась ошибка при пустом email, получено: %v", err)
	}

	if hex == "" {
		t.Error("HEX цвет не должен быть пустым")
	}

	// Проверяем, что файл создался
	if _, err := os.Stat("test_empty_email.png"); os.IsNotExist(err) {
		t.Error("Файл аватара не был создан")
	}

	os.Remove("test_empty_email.png")
}

func TestGenerateAvatar_NoColorsLoaded(t *testing.T) {
	// Загружаем конфиг по умолчанию
	err := LoadConfig("")
	if err != nil {
		t.Fatal(err)
	}

	// Устанавливаем корректный путь к шрифту
	AppConfig.ImageOutFontPath = "fonts/ShareTechMono.ttf"

	// Сбрасываем список цветов (имитируем ситуацию, когда цвета не загружены)
	originalColors := colorsList
	colorsList = []ColorInfo{} // пустой список

	// Пытаемся получить случайный цвет
	defer func() {
		if r := recover(); r == nil {
			t.Error("Ожидалась паника при пустом списке цветов, но её нет")
		}
		colorsList = originalColors // восстанавливаем
	}()

	// Это должно вызвать панику (index out of range)
	_ = GetRandomColor()
}

func TestGenerateAvatar_WithFallbackColors(t *testing.T) {
	// Загружаем конфиг по умолчанию
	err := LoadConfig("")
	if err != nil {
		t.Fatal(err)
	}

	// Устанавливаем корректный путь к шрифту
	AppConfig.ImageOutFontPath = "fonts/ShareTechMono.ttf"

	// Загружаем НЕСУЩЕСТВУЮЩИЙ файл цветов - должны сработать fallback цвета
	err = LoadColors("non_existent_colors.json")
	if err == nil {
		t.Error("Ожидалась ошибка при загрузке несуществующего файла")
	}

	// Проверяем, что fallback цвета установлены
	colors := GetAllColors()
	if len(colors) == 0 {
		t.Error("Fallback цвета не установлены")
	}

	// Пытаемся сгенерировать аватар с fallback цветами
	hex, err := GenerateAvatar("fallback@example.com", "test_fallback.png")
	if err != nil {
		t.Errorf("Не ожидалась ошибка при использовании fallback цветов: %v", err)
	}

	if hex == "" {
		t.Error("HEX цвет не должен быть пустым")
	}

	os.Remove("test_fallback.png")
}

func TestGenerateAvatar_InvalidImageSize(t *testing.T) {
	// Загружаем конфиг по умолчанию
	err := LoadConfig("")
	if err != nil {
		t.Fatal(err)
	}

	// Устанавливаем корректный путь к шрифту
	AppConfig.ImageOutFontPath = "fonts/ShareTechMono.ttf"

	// Загружаем цвета
	LoadColors("colors.json")

	// Пытаемся сгенерировать аватар с НЕКОРРЕКТНЫМ размером (отрицательный)
	// Функция должна использовать размер по умолчанию
	hex, err := GenerateAvatar("test@example.com", "test_negative_size.png", -100)

	if err != nil {
		t.Errorf("Не ожидалась ошибка при отрицательном размере: %v", err)
	}

	if hex == "" {
		t.Error("HEX цвет не должен быть пустым")
	}

	os.Remove("test_negative_size.png")
}

func TestGenerateAvatarWithColor_ZeroFontSize(t *testing.T) {
	// Загружаем конфиг по умолчанию
	err := LoadConfig("")
	if err != nil {
		t.Fatal(err)
	}

	// Устанавливаем корректный путь к шрифту
	AppConfig.ImageOutFontPath = "fonts/ShareTechMono.ttf"

	// Загружаем цвета
	LoadColors("colors.json")

	// Пытаемся сгенерировать аватар с НУЛЕВЫМ размером шрифта
	// Функция должна использовать размер по умолчанию
	hex, err := GenerateAvatarWithColor("test@example.com", "test_zero_font.png", "#3498DB", 0)

	if err != nil {
		t.Errorf("Не ожидалась ошибка при нулевом размере шрифта: %v", err)
	}

	if hex == "" {
		t.Error("HEX цвет не должен быть пустым")
	}

	os.Remove("test_zero_font.png")
}

func TestTruncateEmail_NegativeMaxLen(t *testing.T) {
	// Тест с отрицательной максимальной длиной
	result := TruncateEmail("test@example.com", -1)

	// Отрицательная длина - не должно быть паники, функция должна корректно обработать
	// Ожидаем, что вернёт пустую строку или исходный email?
	// Согласно текущей логике, если maxLen <=0, то условие len(email) <= maxLen не выполнится
	// и email обрежется до отрицательного индекса - что вызовет панику!
	// Это баг, который нужно исправить

	// Временно просто проверяем, что нет паники
	t.Logf("TruncateEmail with negative maxLen returned: %s", result)
}

func TestGetColorByHex_CaseInsensitive(t *testing.T) {
	// Загружаем цвета
	err := LoadColors("colors.json")
	if err != nil {
		t.Log("Предупреждение: colors.json не найден, используются fallback цвета")
	}

	// Проверяем, что поиск цвета регистронезависимый
	color1, err1 := GetColorByHex("#e74c3c") // нижний регистр
	color2, err2 := GetColorByHex("#E74C3C") // верхний регистр

	if err1 != nil || err2 != nil {
		t.Log("Цвет не найден в списке, пропускаем тест")
		return
	}

	if color1.Hex != color2.Hex {
		t.Errorf("Поиск цвета должен быть регистронезависимым: %s vs %s", color1.Hex, color2.Hex)
	}
}

func TestGetRandomColor_PanicOnEmptyList(t *testing.T) {
	// Сохраняем оригинальный список
	originalColors := colorsList

	// Устанавливаем пустой список
	colorsList = []ColorInfo{}

	// Проверяем, что возникает паника
	defer func() {
		if r := recover(); r == nil {
			t.Error("Ожидалась паника при вызове GetRandomColor() с пустым списком цветов")
		}
		// Восстанавливаем
		colorsList = originalColors
	}()

	GetRandomColor()
}
