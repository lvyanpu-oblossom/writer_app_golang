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

	// 优先从环境变量读取配置文件路径
	if envConfigFile := os.Getenv("CONFIG_FILE"); envConfigFile != "" {
		*configFile = envConfigFile
	}

	// 检查配置文件是否存在
	if _, err := os.Stat(*configFile); os.IsNotExist(err) {
		// 尝试几个常见的配置文件位置
		possibleConfigFiles := []string{
			"/code/etc/writer.yaml", // 函数计算环境可能的路径
			"etc/writer.yaml",
			"./etc/writer.yaml",
		}

		for _, cf := range possibleConfigFiles {
			if _, err := os.Stat(cf); err == nil {
				*configFile = cf
				break
			}
		}
	}

	var c config.Config
	conf.MustLoad(*configFile, &c)

	// 从环境变量覆盖数据库配置（适用于阿里云函数计算）
	overrideConfigFromEnv(&c)

	server := rest.MustNewServer(c.RestConf, rest.WithCors("*"))
	defer server.Stop()

	ctx, err := svc.NewServiceContext(c)
	if err != nil {
		panic(err)
	}
	handler.RegisterHandlers(server, ctx)

	// 打印路由
	fmt.Println("Routes:")
	for _, route := range server.Routes() {
		fmt.Printf("%s %s\n", route.Method, route.Path)
	}

	fmt.Printf("Starting server at %s:%d...\n", c.Host, c.Port)

	// 自动发布
	// util.AutoPublishMain()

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
