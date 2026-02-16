# Claude API Go CLI

Minimal Go CLI that sends one request to the Claude API, receives the response, and prints the text to the console.

## Requirements

- Go 1.22+
- [Anthropic](https://www.anthropic.com/) account and API key

## Setup

Install dependencies:

```bash
go mod tidy
```

Or pin the SDK version:

```bash
go get -u github.com/anthropics/anthropic-sdk-go@v1.22.1
```

## Run

Set your API key (never commit it):

**Windows (PowerShell):**

```powershell
##ANTHROPIC_API_KEY = "your-api-key"
go run .
```

**Windows (CMD):**

```cmd
set ANTHROPIC_API_KEY=your-api-key
go run .
```

**Linux / macOS:**

```bash
export ANTHROPIC_API_KEY=your-api-key
go run .
```

Build and run the binary:

```bash
go build -o main.exe .
.\main.exe
```

## Режимы ввода промпта

**Без аргументов (интерактивный режим):** при запуске `go run .` или `.\main.exe` без аргументов программа выводит «Введите промпт:» и ждёт ввод с клавиатуры. Пустая строка не принимается — запрос повторяется, пока не будет введён непустой текст.

**С аргументами:** передайте вопрос в командной строке:

```bash
go run . "Explain recursion in one sentence"
```

