package settings

import (
	"fmt"

	"github.com/fsnotify/fsnotify"
	"github.com/spf13/viper"
)

var Conf = new(Config) //定义一个全局的配置变量

type Config struct {
	App   AppConfig   `mapstructure:"app"`
	Log   LogConfig   `mapstructure:"log"`
	MySQL MySQLConfig `mapstructure:"mysql"`
	Redis RedisConfig `mapstructure:"redis"`
}

type AppConfig struct {
	Name string `mapstructure:"name"`
	Mode string `mapstructure:"mode"`
	Port int    `mapstructure:"port"`
	StartTime string `mapstructure:"start_time"`
	MachineID  int64  `mapstructure:"machine_id"`
}

type LogConfig struct {
	Level      string `mapstructure:"level"`
	Filename   string `mapstructure:"filename"`
	MaxSize    int    `mapstructure:"max_size"`
	MaxAge     int    `mapstructure:"max_age"`
	MaxBackups int    `mapstructure:"max_backups"`
}
type MySQLConfig struct {
	User         string `mapstructure:"user"`
	Password     string `mapstructure:"password"`
	Host         string `mapstructure:"host"`
	Port         int    `mapstructure:"port"`
	DBName       string `mapstructure:"dbname"`
	MaxOpenConns int    `mapstructure:"max_open_conns"`
	MaxIdleConns int    `mapstructure:"max_idle_conns"`
}

type RedisConfig struct {
	Host     string `mapstructure:"host"`
	Port     int    `mapstructure:"port"`
	Password string `mapstructure:"password"`
	Database int    `mapstructure:"database"`
	PoolSize int    `mapstructure:"pool_size"`
}

func InitConfig() error {

	viper.SetConfigName("config")      // 配置文件名不含扩展名
	viper.SetConfigType("yaml")        //指定配置文件类型
	viper.AddConfigPath("./conf")      //指定配置文件查找路径
	viper.AddConfigPath(".")

	if err := viper.ReadInConfig(); err != nil { //读取配置文件内容
		fmt.Println("读取配置文件失败:", err)
		return err
	}

	if err := viper.Unmarshal(Conf); err != nil { //反序列化到Conf结构体中
		fmt.Println("反序列化配置文件失败:", err)
		return err
	}

	fmt.Println("配置文件加载成功")
	
	viper.WatchConfig() //监控配置文件变化
	viper.OnConfigChange(func(e fsnotify.Event) {
		fmt.Println("配置文件发生变化:", e.Name)
		if err := viper.Unmarshal(Conf); err != nil {
			fmt.Println("反序列化配置文件失败:", err)
		}
	})

	return nil

}
