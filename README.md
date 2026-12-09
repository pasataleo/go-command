# go-command

A Go library for building CLI applications with subcommands, flags, environment variables, dependency injection, and auto-generated help.

## Installation

```sh
go get github.com/pasataleo/go-command
```

## Quick start

```go
package main

import (
    "fmt"
    "os"

    "github.com/pasataleo/go-command/pkg/command"
)

func main() {
    cmds := command.Build("myapp", map[string]interface{}{
        "": "My CLI tool",
        "greet": &command.Command{
            Description: "Greet someone",
            Config: &struct {
                Name string `flag:"name" default:"world" usage:"Who to greet"`
            }{},
            Command: func(args []string) error {
                fmt.Println("Hello!")
                return nil
            },
        },
    }, command.Version("0.1.0"))

    if err := cmds.Execute(os.Args[1:]); err != nil {
        if err = cmds.FormatErrors(err); err != nil {
            fmt.Fprintln(os.Stderr, err)
        }
        os.Exit(1)
    }
}
```

## Defining commands

Commands are defined as a `map[string]interface{}` tree. The empty key `""` defines the command at the current level; all other keys define subcommands.

### String shortcut

A plain string creates a description-only command (used for groups that just show help):

```go
command.Build("app", map[string]interface{}{
    "": "My CLI tool",
})
```

### Function shortcut

A `func([]string) error` is used directly as the command handler:

```go
command.Build("app", map[string]interface{}{
    "": func(args []string) error {
        fmt.Println("Hello!")
        return nil
    },
})
```

### Command struct

Use `command.Command` for full control over config, description, and visibility:

```go
command.Build("app", map[string]interface{}{
    "": &command.Command{
        Description: "A greeting tool",
        Config:      cfg,
        Command:     func(args []string) error { return nil },
        Hidden:      true,
    },
})
```

### Interface-based commands

Implement `Executable`, `Describable`, and/or `Hidden` on a struct:

```go
type myCommand struct {
    Name string `flag:"name" default:"world"`
}

func (c *myCommand) Execute(args []string) error { return nil }
func (c *myCommand) Description() string         { return "My command" }
```

Implement `WithChildren` to nest subcommands inside a struct rather than in the raw map:

```go
type dbCommands struct{}

func (d *dbCommands) Description() string { return "Database commands" }

func (d *dbCommands) Children() map[string]interface{} {
    return map[string]interface{}{
        "migrate": func(args []string) error { return nil },
        "seed":    func(args []string) error { return nil },
    }
}

command.Build("app", map[string]interface{}{
    "":   "My CLI tool",
    "db": &dbCommands{},
})
```

### Positional arguments

A config field tagged `arg` takes a positional argument, through go-config's `args` source. The tag gives its index, and the name shown in help is the field's name in kebab-case unless the tag gives one after a `;`, as `arg:"0;source"`. Flags can go between arguments:

```go
type copyCommand struct {
    Src   string `arg:"0" required:"src" usage:"file to copy"`
    Dst   string `arg:"1" required:"dst" usage:"where to copy it"`
    Force bool   `flag:"force"`
}
```

`app copy a.txt --force b.txt` sets `Src` and `Dst`. Arguments follow go-config's rules: an argument is optional unless it's `required`, `default` fills an optional one, a slice as the last argument takes the rest, and a word that won't convert to the field's type is an error.

An argument no field takes is rejected with an `UnexpectedArgument` error, as an unknown flag is, and when the command has subcommands `FormatErrors` suggests the closest: `app db migrat` prints `did you mean: migrate?`. A command that takes arguments beyond its fields implements `WithUnclaimedArguments`, naming them for help, and gets them in `Execute`:

```go
type run struct {
    Target string `arg:"0" required:"target"`
}

func (r *run) UnclaimedArguments() string { return "args" }

func (r *run) Execute(args []string) error {
    // app run web -v x: Target is "web", args is ["-v", "x"]
}
```

A `Command` sets the same through its `UnclaimedArguments` field. A bare `func([]string) error` takes every argument, since it has no fields to take them, and is shown as `[args...]`.

- Help's usage line and the man page synopsis show the arguments after the command's path, as `app copy <src> <dst>` or `app run <target> [args...]`: `<name>` is required, `[name]` optional, and `...` marks a slice or the arguments a command takes itself. An `Arguments:` section in help, and `ARGUMENTS` in the man page, list the fields' arguments with their `usage` and `default`.
- A command's `Execute` gets only the arguments no field took, so a command without `WithUnclaimedArguments` always gets none.
- `Build` panics on arguments that can't be parsed unambiguously: a gap in the indices, two fields giving one index different names or shapes, an optional argument before a required one, or a slice that isn't last. It panics too on fields that share a flag but disagree on whether it is a boolean.
- `Command.Execute(args, config)`, which runs a command with a config the caller built, passes every argument through: the caller's config decides what its fields take.

## Config

Config structs are populated automatically from multiple sources, in priority order:

1. **Positional arguments** (`arg` tag) — see [Positional arguments](#positional-arguments)
2. **Flags** (`flag` tag) — `--name value` or `--name=value`, after the subcommand's name; a bool flag takes a value only as `--name=value`
3. **Environment variables** (`env` tag)
4. **Dependency injection** (`inject` tag)
5. **Defaults** (`default` tag)

Additional tags:

- `required:"--name"` — fail with an error if the value is not set; the tag value is included in the error message
- `oneof:"<group>"` — on required fields, makes them alternatives: exactly one name in the group must be set. Groups are global, so members can be in different structs or modules. Help and man pages show each member as `(required: one of --port, --socket)`
- `usage:"description"` — description shown in help output
- `hidden:""` — hide the field from help output

```go
type Config struct {
    Host  string `flag:"host" env:"HOST" default:"localhost" usage:"Server host"`
    Port  int    `flag:"port" env:"PORT" default:"3000" usage:"Server port"`
    Token string `env:"TOKEN" required:"TOKEN env var" hidden:""`
}
```

### Bool negation

Bool flags with a `true` default can be negated with `--no-<flag>`:

```sh
myapp --no-color
```

### Flags beyond the config

A command can accept flags its config does not declare, for flags that depend on something only known at run time. It
implements `WithUnclaimedFlags`: instead of being rejected, the flags no config field claims are handed to it, once its
config is assigned and before it runs. It returns the names it does not recognise, and those are reported as unknown
flags, with a suggestion. `WithFlagDocs` documents the flags it accepts, so help, completion and man pages list them.
A `FlagDoc` is how any flag is documented — name, type, usage, default and requirement — and for these flags the
default and requirement are documentation only, since the command applies them itself.

```go
type greet struct {
    Verbose bool `flag:"verbose"`
}

func (g *greet) FlagDocs() []command.FlagDoc {
    return []command.FlagDoc{
        {Flag: flags.Flag{Name: "name", Type: reflect.TypeFor[string]()}, Usage: "Who to greet"},
    }
}

func (g *greet) UnclaimedFlags(given map[string][]string) ([]string, error) {
    var unknown []string
    for name, values := range given {
        if name != "name" {
            unknown = append(unknown, name)
            continue
        }
        g.name = values[len(values)-1]
    }
    return unknown, nil
}
```

Every other command still rejects any flag its config does not claim. `Command` has the same as fields:
`UnclaimedFlags` and `FlagDocs`, which needs `UnclaimedFlags` to receive what it documents.

## Dependency injection

Fields tagged `inject` are populated from an `*inject.Source`, supplied once with the `Injector` option:

```go
injector := inject.New()
injector.Bind("postgres://localhost/mydb", "database-url")

cmds := command.Build("app", tree, command.Injector(injector))

type Config struct {
    DB string `inject:"database-url"`
}
```

A program that injects nothing omits the option.

### Modules

A module registered on the injector is a struct that configures itself and then binds what it built. Its own fields are populated like any other config struct, so it can carry flags and environment variables of its own:

```go
type DatabaseModule struct {
    Host string `flag:"db-host" env:"DB_HOST" default:"localhost" usage:"Database host"`
}

func (m *DatabaseModule) Install(s *inject.Source) error {
    s.Bind(openDB(m.Host), "database")
    return nil
}

injector := inject.New()
injector.Register(&DatabaseModule{})
```

Registered modules are wiring for the whole program rather than for one command, so `--db-host` is accepted by every command and documented on every help page and man page — nothing in the command tree has to point at the module for that to happen.

A module can declare positional arguments too, though a command's arguments are usually better left to the command. Like its flags, they apply to every command, so they have to fit every command's arguments: a module that names an index a command also takes reads the same word, and has to give it the same name, as `arg:"0;src"`, while an index only the module declares is added to the command's arguments and its help. `Build` panics on a module argument that leaves a gap in any command's, as `arg:"2"` does on a command that takes none.

Because the injector is what knows about the modules, `ManPageTree` needs the `Injector` option to document them; generating pages from a `Commands` built without it will describe only the commands' own config structs.

## Subcommands

Nest `map[string]interface{}` to create subcommand trees:

```go
command.Build("app", map[string]interface{}{
    "": "My CLI tool",
    "db": map[string]interface{}{
        "": "Database commands",
        "migrate": func(args []string) error { return nil },
        "seed":    func(args []string) error { return nil },
    },
})
```

Use `--` to stop subcommand routing and flag parsing: every word after it is a positional argument for the current command, even one that looks like a flag or names a built-in command such as `help`. The `--` itself isn't an argument, so `app run a -- --loud b` gives `a`, `--loud` and `b`. Only the first `--` counts: a later one is an ordinary argument.

## Built-in commands

- `help` / `--help` — auto-generated help output showing subcommands, flags, and environment variables
- `version` / `--version` — prints the version (root command only): the one the binary was built at, which `go build` stamps from version control and `go install` from the version installed, or `dev` when there is neither; `command.Version()` sets it explicitly
- `completion [bash|zsh|fish]` — prints a shell completion script to stdout
- `__man <dir>` — writes roff-format man pages to `dir` (hidden from help; see [Man pages](#man-pages))

## Shell completion

Run `myapp completion bash` (or `zsh`, `fish`) and source the output to enable tab completion. The script is a thin wrapper that calls back into the binary at runtime, so it stays in sync with your commands automatically — no need to regenerate after adding subcommands.

```sh
# bash — add to ~/.bashrc or ~/.bash_profile
source <(myapp completion bash)

# zsh — save to a directory on $fpath
myapp completion zsh > ~/.zsh/completions/_myapp

# fish — save to completions directory
myapp completion fish > ~/.config/fish/completions/myapp.fish
```

The completion mechanism works by appending `__complete <partial>` to the already-typed navigation words. The binary resolves the subcommand path using its normal routing and returns matching subcommand names and flag names for the shell to filter.

## Man pages

`ManPageTree` writes a flat directory of roff-format man pages, one per command, named with hyphen-separated paths (`myapp.1`, `myapp-db.1`, `myapp-db-migrate.1`):

```go
if err := cmds.ManPageTree("/usr/local/share/man/man1"); err != nil {
    log.Fatal(err)
}
```

Each page includes NAME, SYNOPSIS, COMMANDS, OPTIONS, and ENVIRONMENT sections derived from the command tree, struct tags, and descriptions. The hidden `__man <dir>` subcommand exposes the same functionality at runtime for local use or CI pipelines:

```sh
myapp __man ./man
```

## Options

```go
command.Build("app", tree,
    command.Version("1.0.0"),
    command.StdOut(os.Stdout),
    command.StdErr(os.Stderr),
    command.Injector(injector),
)
```

- `Version` — version string for `version` / `--version`, instead of the build version
- `StdOut` / `StdErr` — where output is written; both default to the process streams
- `Injector` — the `*inject.Source` to resolve `inject` tags against (see [Dependency injection](#dependency-injection)). Omit it and commands run against an empty injector

## Error handling

`FormatErrors` formats known error types (unknown commands/flags with "did you mean" suggestions, missing required values, conflicting `oneof` values) to stderr and returns any remaining unhandled errors:

```go
if err := cmds.Execute(os.Args[1:]); err != nil {
    if err = cmds.FormatErrors(err); err != nil {
        fmt.Fprintln(os.Stderr, err)
    }
    os.Exit(1)
}
```
