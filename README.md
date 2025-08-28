# goCalendar 🗓️

Minimalistic CLI calendar with reminders. Cross-platform notifications (Windows/macOS), JSON storage, and a simple plugin-like architecture where the CLI is the control unit and features (like calendar) are attached as modules.

## ✨ Features

- Interactive CLI with autocomplete
- Events: add, list, rename, remove
- Reminders: schedule OS notifications
- JSON persistence
- Cross-platform notifications (Windows/macOS)

## 🧭 High-level architecture

The CLI is the main control unit. It wires user commands to domain packages (like Calendar) and infrastructure (Storage, Scheduler, Logger).

```mermaid
flowchart LR
  subgraph User
    U["Terminal 🖥️"]
  end
  U --> CLI["CLI (cmd)"]
  CLI --> CAL["Calendar (domain)"]
  CAL <--> STORE["Storage (JSON)"]
  CAL --> SCHED["Notification Scheduler"]
  SCHED --> OSN["OS Notification (platform-specific)"]
  CLI --> LOG["Logger"]
```

- CLI (`cmd`): parses input, validates, calls Calendar methods, logs actions
- Calendar (`calendar`): domain logic, returns contextual errors (no internal logging)
- Scheduler (`notification-scheduler`): serializes reminder scheduling in a single goroutine
- Reminder (`reminder`): holds message, time, and send logic (platform delegation)
- Storage (`storage`): JSON read/write
- Logger (`logger`): structured file logging to `app.log`

## 🗂️ Project layout (key parts)

```
calendar/              # domain logic (Calendar)
cmd/                   # interactive CLI (control unit)
notification-scheduler # reminder scheduling
reminder/              # reminder model + platform notify (win/mac)
storage/               # JSON storage (Store interface)
logger/                # file logger to app.log
main.go                # wiring: logger, storage, scheduler, calendar, CLI
```

## 🧑‍💻 Usage

Run the app (requires Go):

```bash
go run .
```

You’ll get an interactive prompt:

```
> help
```

### Commands

```
add <name> <YYYY-MM-DD or date/time>   # add event
rm <name>                               # remove event
rename <old-name> <new-name>            # rename event
list                                    # list events as JSON
setrem <event-name> <message> <delay>   # 10s | 1m | 1h | 1d
rmrem <event-name>                      # remove reminder
clear | help | exit
```

Examples:

```bash
add "Meeting" 2025-01-01
setrem "Meeting" "Prepare slides" 30m
```

## 🔔 Notifications

- Windows: PowerShell + BurntToast (`New-BurntToastNotification`)
- macOS: AppleScript (`osascript display notification`)
- Others: currently no-op (can be extended)

Notifications are scheduled by the `notification-scheduler` via `time.AfterFunc`. After restart, pending reminders are restored from JSON into the scheduler.

## 💾 Storage

- Default file: `./calendar.json`
- Plain JSON of events keyed by ID (IDs internal; CLI operates by name)

## 🧱 Errors & Logging

- Calendar methods return contextual errors (`fmt.Errorf("...: %w", err)`).
- CLI logs executed command and errors to `app.log` via `logger`.

## 🛠️ Build & Run

```bash
go build -o goCalendar
./goCalendar
```

## ✅ Testing

Run tests (with race detector recommended):

```bash
go test ./...
go test -race ./...
```

## 🚧 Concurrency notes (future-proofing)

- Scheduler owns timer creation; other packages interact via `Queue(...)` only.
- If CLI and other goroutines mutate events concurrently, guard `calendarEvents` with a mutex (not required in the current single-threaded CLI flow).

## 📌 Roadmap ideas

- Atomic file writes in storage (tmp + rename)
- Graceful shutdown (signals → stop scheduler → save)
- Cancel reminders via scheduler API
- More tests (reminders and restore path)

---

Made with Go 💙. Contributions and ideas are welcome!
