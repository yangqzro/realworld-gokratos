package main

import (
	"flag"
	"realworld-gokratos/internal/conf"
	"realworld-gokratos/internal/data"

	"github.com/go-kratos/kratos/v2/config"
	"github.com/go-kratos/kratos/v2/config/file"
)

var (
	confFile = flag.String("conf", "../../configs", "config path, eg: -conf config.yaml")
)

func main() {
	flag.Parse()

	c := config.New(
		config.WithSource(
			file.NewSource(*confFile),
		),
	)
	defer c.Close()

	if err := c.Load(); err != nil {
		panic(err)
	}

	var bc conf.Bootstrap
	if err := c.Scan(&bc); err != nil {
		panic(err)
	}

	engine, err := data.NewDBEngine(bc.Data)
	if err != nil {
		panic(err)
	}
	if err := data.InitDB(engine); err != nil {
		panic(err)
	}
}
