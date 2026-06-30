package config

import (
	"fmt"
	"os"

	"github.com/gin-gonic/gin"
	"gopkg.in/yaml.v3"
)

type Config struct {
	App    AppConfig    `yaml:"app"`
	MySQL  MySQLConfig  `yaml:"mysql"`
	Redis  RedisConfig  `yaml:"redis"`
	Wechat WechatConfig `yaml:"wechat"`
	SMS    SMSConfig    `yaml:"sms"`
	OSS    OSSConfig    `yaml:"oss"`
	Pouch  PouchConfig  `yaml:"pouch"`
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
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("read config: %w", err)
	}
	var c Config
	if err := yaml.Unmarshal(data, &c); err != nil {
		return nil, fmt.Errorf("parse config: %w", err)
	}
	return &c, nil
}
