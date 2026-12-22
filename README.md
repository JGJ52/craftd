# craftd

[![License: MIT](https://img.shields.io/badge/License-MIT-red.svg)](https://mit-license.org)
![Works On: My Machine](https://img.shields.io/badge/works_on-my_machine-red)
![Time](https://hackatime.hackclub.com/api/v1/badge/U0922GMGGTU/JGJ52/craftd?color=red)

## Mirrors
[![Forgejo](https://img.shields.io/badge/Forgejo-git.jgj52.dev-f54927)](https://git.jgj52.dev/JGJ52/craftd)
[![GitHub](https://img.shields.io/badge/GitHub-github.com-181717)](https://github.com/JGJ52/craftd)

## What it is
craftd is a lightweight "minecraft server" for minecraft 1.21.2-26.3\
that verifies if you're joining it with an online account\
and then kicks you off with a custom message

## What it is for
If your project needs to connect something with someone's minecraft account, then\
you can include some code in the kick message\
and have them type it elsewhere, verifying it's them

## How to use it
In your go project:
```shell
go get git.jgj52.dev/JGJ52/craftd
```
then
```go
craftd.Init(craftd.Config{
	Disconnect: func(player craftd.Player) []byte {
		return craftd.TextNBT("hello")
	},
})
```
You set host and port with the ``CRAFTD_HOST`` and the ``CRAFTD_PORT`` environment variables

**or if you just want to try it** (linux)

1. Download the right binary from the [releases page](https://git.jgj52.dev/JGJ52/craftd/releases)
2. Make it executable with ``chmod +x``
3. Run it