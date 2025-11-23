package main

import (
	"flag"
	"fmt"
	"os"
	"strconv"

	"writer_service_golang/internal/config"
	"writer_service_golang/internal/handler"
	"writer_service_golang/internal/svc"

	"github.com/zeromicro/go-zero/core/conf"
	"github.com/zeromicro/go-zero/rest"
)

var configFile = flag.String("f", "etc/writer.yaml", "the config file")

func main() {
	flag.Parse()

	var c config.Config
	conf.MustLoad(*configFile, &c)

	server := rest.MustNewServer(c.RestConf)
	defer server.Stop()

	// 从环境变量覆盖数据库配置（适用于阿里云函数计算）
	overrideConfigFromEnv(&c)

	ctx, err := svc.NewServiceContext(c)
	if err != nil {
		panic(err)
	}
	handler.RegisterHandlers(server, ctx)

	fmt.Printf("Starting server at %s:%d...\n", c.Host, c.Port)
	server.Start()
}

// 从环境变量中覆盖数据库配置
func overrideConfigFromEnv(c *config.Config) {
	if host := os.Getenv("MYSQL_HOST"); host != "" {
		c.MySQLConf.Host = host
	}
	if port := os.Getenv("MYSQL_PORT"); port != "" {
		portInt, err := strconv.Atoi(port)
		if err != nil {
			panic(err)
		}
		c.MySQLConf.Port = portInt
	}
	if user := os.Getenv("MYSQL_USER"); user != "" {
		c.MySQLConf.User = user
	}
	if password := os.Getenv("MYSQL_PASSWORD"); password != "" {
		c.MySQLConf.Password = password
	}
	if dbName := os.Getenv("MYSQL_DATABASE"); dbName != "" {
		c.MySQLConf.Database = dbName
	}
}
