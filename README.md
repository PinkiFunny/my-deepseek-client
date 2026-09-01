# my-deepseek-client

Лёгкое нативное приложение-обёртка для [DeepSeek](https://chat.deepseek.com) на Go. Позволяет использовать веб-версию DeepSeek в отдельном окне без браузера.

## Особенности

- 🚀 **Лёгкость** — использует системный WebView (WebKitGTK), а не тяжёлый Chromium
- 🔒 **Сохранение сессии** — cookies и localStorage хранятся локально
- 🖥️ **Системный трей** — быстрый доступ к приложению
**(в работе)- 🧹 **Очистка данных** — возможность выйти из аккаунта и удалить все данные 
**(в работе) - 🎨 **Своя иконка** — отображается в трее и на панели задач
- 📦 **Кроссплатформенность** — работает на Linux и Windows

## 📋 Требования

- Go 1.21 или новее
- GCC (для CGO)
- WebKitGTK (на Linux)

### Установка зависимостей

arch Linux:
sudo pacman -S webkit2gtk-4.1 gtk3 base-devel

Ubuntu/Debian:
sudo apt install libwebkit2gtk-4.1-dev libgtk-3-dev build-essential

Fedora:
sudo dnf install webkit2gtk4.1-devel gtk3-devel gcc

***🚀 Установка***

Сборка из исходников

# Клонируйте репозиторий
git clone https://github.com/yourusername/deepseek-client.git
cd deepseek-client

# Установите зависимости
go mod download

# Соберите
go build -o deepseek-client

# Запустите
./deepseek-client

Для Windows:
Установите MinGW-w64
Убедитесь, что WebView2 Runtime установлен (обычно предустановлен в Windows 10/11)


go build -ldflags="-H windowsgui" -o deepseek-client.exe

## 📖 Использование

После запуска откроется окно с веб-версией DeepSeek. Вы можете:

Войти в свой аккаунт (email, телефон, Google, Apple)
Свернуть приложение в трей (значок в системном трее)
Выйти из аккаунта через меню трея (очистит все данные)
Закрыть приложение через меню трея
Горячие клавиши

Ctrl+Alt+D — показать/скрыть окно (если реализовано)

## 📁 Структура проекта

deepseek-client/
├── main.go          # Основной код приложения "\n"
├── go.mod           # Зависимости Go "\n'
├── go.sum           # Контрольные суммы зависимостей "\n"
├── deepseek.png     # Иконка приложения "\n"
└── README.md        # Этот файл
