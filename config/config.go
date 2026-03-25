package config

import (
	"github.com/spf13/viper"
	"log"
)

var Conf Config

const (
	AliasUsername = "username"
	AliasPassword = "password"
	AliasToken    = "token"
	AliasResult   = "result"
	AliasBalance  = "balance"
	AliasCookie   = "cookie"
	AliasItemID   = "item_id"
	AliasOrderSN  = "order_sn"

	ModeChr = "chr"
	ModeSbb = "sbb"
	ModeGyt = "gyt"
)

type Config struct {
	User struct {
		GrpcAddr        string `mapstructure:"grpc_addr"`
		Grpc2Addr       string `mapstructure:"grpc2_addr"`
		TicketID        int    `mapstructure:"ticket_id"`
		PocketPA        string `mapstructure:"pocket_pa"`
		FeishuAppID     string `mapstructure:"feishu_app_id"`
		FeishuAppSecret string `mapstructure:"feishu_app_secret"`
		ChrTableToken   string `mapstructure:"chr_table_token"`
		GytTableToken   string `mapstructure:"gyt_table_token"`
		SbbTableToken   string `mapstructure:"sbb_table_token"`
	} `mapstructure:"user"`
	Alias    map[string]string `mapstructure:"alias"`
	Reserved struct {
		Mode              string `mapstructure:"mode"`
		SheetID           string `mapstructure:"sheet_id"`
		TableToken        string `mapstructure:"table_token"`
		TenantAccessToken string `mapstructure:"tenant_access_token"`
	} `mapstructure:"reserved"`
}

func init() {
	viper.SetConfigName("config")
	viper.SetConfigType("toml")
	viper.AddConfigPath("$HOME/.chl")
	viper.AddConfigPath("..")

	if err := viper.ReadInConfig(); err != nil {
		log.Fatalf("Error reading config file, %s", err)
	}
	if err := viper.Unmarshal(&Conf); err != nil {
		log.Fatalf("Unable to decode into struct, %v", err)
	}
}

func setConfig(key, value string) error {
	viper.Set(key, value)
	if err := viper.WriteConfig(); err != nil {
		return err
	}
	if err := viper.Unmarshal(&Conf); err != nil {
		return err
	}
	return nil
}

func SetFeishuTenantAccessToken(token string) error {
	return setConfig("reserved.tenant_access_token", token)
}

func SetSheetID(sheetID string) error {
	return setConfig("reserved.sheet_id", sheetID)
}

func SetMode(mode string) error {
	return setConfig("reserved.mode", mode)
}

func IsValidMode(mode string) bool {
	switch mode {
	case ModeChr, ModeSbb, ModeGyt:
		return true
	default:
		return false
	}
}

func AliasValue(key string) string {
	if Conf.Alias == nil {
		return ""
	}
	return Conf.Alias[key]
}
