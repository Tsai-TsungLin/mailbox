package database

import "fmt"

type Config struct {
	Host        string `mapstructure:"host"`
	Port        int    `mapstructure:"port"`
	User        string `mapstructure:"user"`
	Password    string `mapstructure:"password"`
	Name        string `mapstructure:"name"`
	SSLMode     string `mapstructure:"ssl_mode"`
	TablePrefix string `mapstructure:"table_prefix"`
	DSN         string `mapstructure:"dsn"`
}

func (c Config) toDSN() string {
	dsn := c.DSN
	if dsn == "" {
		if c.Password != "" {
			dsn = fmt.Sprintf("host=%s user=%s password=%s dbname=%s port=%d sslmode=%s TimeZone=Asia/Taipei",
				c.Host, c.User, c.Password, c.Name, c.Port, c.SSLMode)
		} else {
			dsn = fmt.Sprintf("host=%s user=%s dbname=%s port=%d sslmode=%s TimeZone=Asia/Taipei",
				c.Host, c.User, c.Name, c.Port, c.SSLMode)
		}
	}
	return dsn
}
