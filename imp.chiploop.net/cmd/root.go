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

	"gopheractivity/packages/panel"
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

	fmt.Println("llogin Server is tring to run at:", viper.GetString("Servername")+":"+strconv.Itoa(viper.GetInt("Port")))
	router := router.New()
	router.NotFound = panel.D404

	router.GET("/", panel.Index_page_get)
	router.GET("/EJ", panel.EJ_page_get)
	router.GET("/covid", panel.Covid_page_get)
	router.GET("/TGD", panel.TGD_page_get)
	router.GET("/McMillian", panel.McMillian_page_get)
	router.GET("/why", panel.Why_page_get)
	router.GET("/Refrence", panel.Reference_page_get)

	// open web server listen servername:port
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
