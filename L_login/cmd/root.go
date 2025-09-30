package cmd

import (
	"fmt"
	"log"
	"net/http"
	"os"

	"strconv"
	"time"

	"github.com/fasthttp/router"
	"github.com/spf13/cobra"
	"github.com/spf13/viper"
	"github.com/valyala/fasthttp"

	"L_login/packages/mongodb"
	"L_login/packages/panel"
)

var cfgFile string
var v bool

func runServer() {
	if v {
		versionPrint()
		os.Exit(0)
	}

	fmt.Println("config file:" + cfgFile)
	if cfgFile != "" {
		viper.SetConfigFile(cfgFile)
		viper.SetConfigType("toml")
	} else {
		viper.SetConfigFile("./llogin.config")
		viper.SetConfigType("toml")
	}
	err := viper.ReadInConfig()

	if err != nil {
		fmt.Println("Can't read config:", err)
		os.Exit(1)
	}

	mongodb.Mongodb_INIT(viper.GetString("mongoDB.User"), viper.GetString("mongoDB.Password"), viper.GetString("mongoDB.Host"), viper.GetInt("mongoDB.Port"), viper.GetString("mongoDB.Database"))
	panel.INIT()

	fmt.Println("llogin Server is tring to run at:", viper.GetString("Servername")+":"+strconv.Itoa(viper.GetInt("Port")))
	router := router.New()
	router.NotFound = panel.D404

	// craapi
	// router.POST("/api/newuseremailcheck", panel.NewUserEmailCheckPost)
	// router.POST("/api/newusernamecheck", panel.NewUserNameCheckPost)
	// router.POST("/api/login", panel.Api_Login)
	// router.POST("/api/emailauth", panel.Api_Email_Auth)
	router.GET("/register", panel.Register_page_get)
	router.POST("/register", panel.Register_page_post)

	// 启动web服务器，监听 servername:port
	server := &fasthttp.Server{
		Handler:      router.Handler,
		ReadTimeout:  time.Duration(viper.GetInt("ReadTimeout")) * time.Second,
		WriteTimeout: time.Duration(viper.GetInt("WriteTimeout")) * time.Second,
		Concurrency:  256 * 1024,
	}
	log.Fatal(server.ListenAndServe(viper.GetString("Servername") + ":" + strconv.Itoa(viper.GetInt("Port"))))
	err = http.ListenAndServe(viper.GetString("Servername")+":"+strconv.Itoa(viper.GetInt("Port")), nil)
	if err != nil {
		fmt.Println("HTTP SERVER failed,err:", err)
		return
	}
}

var rootCmd = &cobra.Command{
	Use:   "llogin",
	Short: "a login system",
	Long: `
	`,
	Run: func(cmd *cobra.Command, args []string) {
		runServer()
	},
}

func init() {
	cobra.OnInitialize(initConfig)
	rootCmd.Flags().StringVarP(&cfgFile, "config", "c", "./llogin.config", "config file")
	rootCmd.Flags().BoolVarP(&v, "version", "v", false, "version")
	viper.SetDefault("Servername", "")
	viper.SetDefault("Port", "2000")
}

func initConfig() {
}

func Execute() {
	if err := rootCmd.Execute(); err != nil {
		fmt.Println(err)
		os.Exit(1)
	}
}
