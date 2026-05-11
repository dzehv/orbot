# OrBot

A lightweight, local CLI coding assistant written in Go. OrBot uses OpenRouter to provide an autonomous agent loop capable of reading files, writing code, executing shell commands, and managing version control.

## Installation

```bash
make build
```

Configuration
Set your OpenRouter API key before running the application:

``` bash
export OPENROUTER_API_KEY="sk-or-v1-..."
```

## Usage

OrBot can be run in two modes:

1. One-shot Execution
Pass the instruction as an argument. The agent will execute the task and exit.

``` bash
./orbot "find all usages of processAgentTurn and show them to me"
```

## Interactive REPL

Start the binary without arguments to enter an interactive loop.

``` bash
./orbot
```

Type exit or quit to terminate the session.
