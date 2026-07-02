package config

import (
	"fmt"
	"os"
	"strconv"
	"strings"

	"github.com/gin-gonic/gin"
	"gopkg.in/yaml.v3"
)

type Config struct {
	App      AppConfig    `yaml:"app"`
	MySQL    MySQLConfig  `yaml:"mysql"`
	Redis    RedisConfig  `yaml:"redis"`
	Wechat   WechatConfig `yaml:"wechat"`
	SMS      SMSConfig    `yaml:"sms"`
	OSS      OSSConfig    `yaml:"oss"`
	Pouch    PouchConfig  `yaml:"pouch"`
	SignSecret string // 从环境变量加载
}

type AppConfig struct {
	Name        string `yaml:"name"`
	Env         string `yaml:"env"`
	Port        string `yaml:"port"`
	JWTSecret   string `yaml:"jwt_secret"`
	JWTTTLHours int    `yaml:"jwt_ttl_hours"`
}

func (a AppConfig) GinMode() string {
	if a.Env == "prod" {
		return gin.ReleaseMode
	}
	return gin.DebugMode
}

type MySQLConfig struct {
	Host         string `yaml:"host"`
	Port         int    `yaml:"port"`
	Username     string `yaml:"username"`
	Password     string `yaml:"password"`
	Database     string `yaml:"database"`
	Charset      string `yaml:"charset"`
	MaxIdleConns int    `yaml:"max_idle_conns"`
	MaxOpenConns int    `yaml:"max_open_conns"`
}

type RedisConfig struct {
	Host     string `yaml:"host"`
	Port     int    `yaml:"port"`
	Password string `yaml:"password"`
	DB       int    `yaml:"db"`
}

type WechatConfig struct {
	MPAppID     string `yaml:"mp_app_id"`
	MPAppSecret string `yaml:"mp_app_secret"`
	OPAppID     string `yaml:"op_app_id"`
	OPAppSecret string `yaml:"op_app_secret"`
}

type SMSConfig struct {
	Provider             string `yaml:"provider"`
	AccessKeyID          string `yaml:"access_key_id"`
	AccessKeySecret      string `yaml:"access_key_secret"`
	SignName             string `yaml:"sign_name"`
	TemplateCode         string `yaml:"template_code"`
	CodeTTLMinutes       int    `yaml:"code_ttl_minutes"`
	CodeSendIntervalSecs int    `yaml:"code_send_interval_seconds"`
}

type OSSConfig struct {
	Provider        string `yaml:"provider"`
	Endpoint        string `yaml:"endpoint"`
	Bucket          string `yaml:"bucket"`
	AccessKeyID     string `yaml:"access_key_id"`
	AccessKeySecret string `yaml:"access_key_secret"`
}

type PouchConfig struct {
	NewUserFreeQuota  int `yaml:"new_user_free_quota"`
	InviteRewardQuota int `yaml:"invite_reward_quota"`
	AdRewardQuota     int `yaml:"ad_reward_quota"`
}

func Load(path string) (*Config, error) {
	var c Config

	// Try to load from file first
	if data, err := os.ReadFile(path); err == nil {
		if err := yaml.Unmarshal(data, &c); err != nil {
			return nil, fmt.Errorf("parse config: %w", err)
		}
	}

	// Override with environment variables
	c.overrideFromEnv()

	return &c, nil
}

func (c *Config) overrideFromEnv() {
	// App
	if v := os.Getenv("APP_ENV"); v != "" {
		c.App.Env = v
	}
	if v := os.Getenv("APP_PORT"); v != "" {
		c.App.Port = v
	}
	if v := os.Getenv("APP_JWT_SECRET"); v != "" {
		c.App.JWTSecret = v
	}
	if v := os.Getenv("APP_SIGN_SECRET"); v != "" {
		c.SignSecret = v
	}

	// MySQL
	if v := os.Getenv("DB_HOST"); v != "" {
		c.MySQL.Host = v
	}
	if v := os.Getenv("DB_PORT"); v != "" {
		if port, err := strconv.Atoi(v); err == nil {
			c.MySQL.Port = port
		}
	}
	if v := os.Getenv("DB_USER"); v != "" {
		c.MySQL.Username = v
	}
	if v := os.Getenv("DB_PASSWORD"); v != "" {
		c.MySQL.Password = v
	}
	if v := os.Getenv("DB_NAME"); v != "" {
		c.MySQL.Database = v
	}
	if v := os.Getenv("DB_CHARSET"); v != "" {
		c.MySQL.Charset = v
	}

	// Redis
	if v := os.Getenv("REDIS_ADDR"); v != "" {
		parts := strings.Split(v, ":")
		if len(parts) == 2 {
			c.Redis.Host = parts[0]
			if port, err := strconv.Atoi(parts[1]); err == nil {
				c.Redis.Port = port
			}
		}
	}
	if v := os.Getenv("REDIS_PASSWORD"); v != "" {
		c.Redis.Password = v
	}
	if v := os.Getenv("REDIS_DB"); v != "" {
		if db, err := strconv.Atoi(v); err == nil {
			c.Redis.DB = db
		}
	}

	// WeChat
	if v := os.Getenv("WECHAT_MP_APPID"); v != "" {
		c.Wechat.MPAppID = v
	}
	if v := os.Getenv("WECHAT_MP_SECRET"); v != "" {
		c.Wechat.MPAppSecret = v
	}
	if v := os.Getenv("WECHAT_H5_APPID"); v != "" {
		c.Wechat.OPAppID = v
	}
	if v := os.Getenv("WECHAT_H5_SECRET"); v != "" {
		c.Wechat.OPAppSecret = v
	}

	// SMS
	if v := os.Getenv("SMS_ACCESS_KEY"); v != "" {
		c.SMS.AccessKeyID = v
	}
	if v := os.Getenv("SMS_SECRET"); v != "" {
		c.SMS.AccessKeySecret = v
	}
	if v := os.Getenv("SMS_SIGN_NAME"); v != "" {
		c.SMS.SignName = v
	}
	if v := os.Getenv("SMS_TEMPLATE_CODE"); v != "" {
		c.SMS.TemplateCode = v
	}

	// OSS
	if v := os.Getenv("OSS_ENDPOINT"); v != "" {
		c.OSS.Endpoint = v
	}
	if v := os.Getenv("OSS_ACCESS_KEY"); v != "" {
		c.OSS.AccessKeyID = v
	}
	if v := os.Getenv("OSS_SECRET"); v != "" {
		c.OSS.AccessKeySecret = v
	}
	if v := os.Getenv("OSS_BUCKET"); v != "" {
		c.OSS.Bucket = v
	}

	// Set defaults
	if c.App.Port == "" {
		c.App.Port = "18080"
	}
	if c.App.JWTTTLHours == 0 {
		c.App.JWTTTLHours = 72
	}
	if c.SMS.CodeTTLMinutes == 0 {
		c.SMS.CodeTTLMinutes = 5
	}
	if c.SMS.CodeSendIntervalSecs == 0 {
		c.SMS.CodeSendIntervalSecs = 60
	}
	if c.Pouch.NewUserFreeQuota == 0 {
		c.Pouch.NewUserFreeQuota = 3
	}
	if c.Pouch.InviteRewardQuota == 0 {
		c.Pouch.InviteRewardQuota = 2
	}
	if c.Pouch.AdRewardQuota == 0 {
		c.Pouch.AdRewardQuota = 1
	}
}
