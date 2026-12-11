# colorlog

Простой логгер с цветовым оформлением для небольших проектов. Предназначен исключительно для ручного
просмотра логов, поэтому его вывод не загромождён никакой информацией, кроме самой необходимой. В начале
каждого дня в лог выводится дата, в каждой строке с сообщением добавляется только время. Сообщения разного
приоритета выделяются разными цветами, дополнительно цветом выделяются даты и времена сообщений.

## Установка

```bash
go get github.com/alklimenko/colorlog
```

```go
import "github.com/alklimenko/colorlog"
```

## Пример 1: пакетные функции

```go
colorlog.Debugf("Debug message %d", 1)
colorlog.Infof("Info message %s", "2")
colorlog.Warnf("Warning message %s", "2")
colorlog.Error("Error message")
colorlog.Fatal("Fatal message")
```

## Пример 2: вывод в файл

```go
outLog, err := os.OpenFile("out.log", os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0o666)
if err != nil {
    panic(err)
}
defer outLog.Close()

colorlog.WithOut(outLog)

colorlog.Infof("Info message %s", "2")
colorlog.Error("Error message")
```

## Пример 3: отдельный логгер со своими настройками

```go
cfg := &colorlog.Config{
    Date:  colorlog.TextBold + colorlog.TextLightBlue,
    Time:  colorlog.TextLightCyan,
    Fatal: colorlog.TextBold + colorlog.TextLightMagenta,
    Error: colorlog.TextBold + colorlog.TextLightRed,
    Warn:  colorlog.TextBold + colorlog.TextLightYellow,
    Info:  colorlog.TextLightGreen,
    Debug: colorlog.TextGray,
}

log := colorlog.New().WithOut(outLog).WithConfig(cfg)
log.Info("Info message")
log.Debug("Debug message")

colorlog.Info("Сообщение через логгер по умолчанию")
```

`WithConfig` копирует конфиг: дальнейшие изменения `cfg` не влияют на логгер, а логгер не изменяет
переданную структуру.

## Уровни логирования

По умолчанию пишутся все сообщения (`LogLevelDebug`). Уровень задаётся для конкретного логгера или
для логгера по умолчанию:

```go
log := colorlog.New().WithLogLevel(colorlog.LogLevelWarn)
log.Debug("не будет выведено")
log.Info("не будет выведено")
log.Warn("будет выведено")
log.Error("будет выведено")
log.Fatal("будет выведено всегда")
```

Доступные уровни: `LogLevelDebug`, `LogLevelInfo`, `LogLevelWarn`, `LogLevelError`, `LogLevelFatal`.

`Fatal` и `Fatalf` **не завершают программу** (в отличие от `log.Fatal` из стандартной библиотеки).

## Маскирование

Маски заменяются звёздочками в тексте сообщений:

```go
log := colorlog.New().WithMask("s3cr3t").WithMask("token-value")
log.Infof("password=%s token=%s", "s3cr3t", "token-value")
// password=**...** token=**...**
```

Более длинные маски обрабатываются раньше коротких, пустые маски игнорируются.

## Дублирование в stdout

```go
log := colorlog.New().WithOut(file).WithDoubleLogInStd(true)
```

## Ротация логов

```go
rot := rotator.NewBuilder().
    WithStrategy(rotator.StrategySize).
    WithSize(1 * 1024 * 1024).
    WithCount(5).
    WithDirname("logs").
    WithFilePrefix("app_").
    WithExt(".log").
    Build()
defer rot.Close()

log := colorlog.New().WithOut(rot)
```

Поддерживаемые стратегии:

- `StrategyNone` — без ротации (по умолчанию);
- `StrategySize` — ротация при превышении `WithSize`;
- `StrategyPeriod` — ротация, когда текущий файл открыт дольше `WithPeriod`.

`WithCount` задаёт суммарное количество файлов, включая текущий. Каталог из `WithDirname`
создаётся автоматически при первой записи. Файлы называются `<prefix><NN><ext>`, например
`app_00.log`.

`Rotator` реализует `io.Writer` и `io.Closer`, безопасен для конкурентного использования.
Период отсчитывается от момента открытия текущего файла. После `Close` запись возвращает
`rotator.ErrClosed`.

## Потокобезопасность

Все методы `ColorLog` и `Rotator` можно вызывать из нескольких горутин одновременно. Пакетные
функции используют общий логгер по умолчанию и также безопасны.

## Замечания

- Логгер всегда выводит ANSI-коды, даже если writer — файл. Это осознанное решение: логи
  предназначены для ручного просмотра, а не для машинной обработки.
- `WithOut(nil)` переключает вывод на `os.Stderr`.
- Логгер не закрывает переданный writer; для `Rotator` вызывайте `Close` самостоятельно.

## Лицензия

MIT. См. [LICENSE](LICENSE).
