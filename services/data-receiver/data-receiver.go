package main

import (
    "flag"
    "fmt"

    "data-receiver/internal/config"
    "data-receiver/internal/handler"
    "data-receiver/internal/svc"

    "github.com/zeromicro/go-zero/core/conf"
    "github.com/zeromicro/go-zero/rest"
)

var configFile = flag.String("f", "etc/data-receiver.yaml", "the config file")

func main() {
    flag.Parse()

    var c config.Config
    conf.MustLoad(*configFile, &c)

    server := rest.MustNewServer(c.RestConf)
    defer server.Stop()

    ctx := svc.NewServiceContext(c)
    handler.RegisterHandlers(server, ctx)

    fmt.Printf("Starting data receiver service at %s:%d...\n", c.Host, c.Port)
    server.Start()
}
