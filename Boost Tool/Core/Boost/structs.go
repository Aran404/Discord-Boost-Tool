package boost

import (
	tls_client "github.com/bogdanfinn/tls-client"
)

type Config struct {
	License        string `json:"license"`
	Proxyless      bool   `json:"proxyless"`
	APIKey         string `json:"apiKey"`
	Fingerprinting struct {
		UserAgent     string `json:"userAgent"`
		ChromeVersion string `json:"chromeVersion"`
		ClientTimeout int    `json:"clientTimeout"`
	} `json:"fingerprinting"`
	Watermark struct {
		Nickname string `json:"nickname"`
		Bio      string `json:"bio"`
	} `json:"watermark"`
}

type Instance struct {
	Client                        tls_client.HttpClient
	Token                         string
	UserAgent                     string
	Invite                        string
	ChromeVersion                 string
	GuildId, ChannelId            string
	BuildNumber                   string
	SuperProperties               string
	ContextProperties             string
	RqData, RqToken, SiteKey, Url string
	BoostIds                      []string
	Nickname, Bio, Pfp            string
}

type ServerInfo struct {
	Code      string      `json:"code"`
	Type      int         `json:"type"`
	ExpiresAt interface{} `json:"expires_at"`
	Guild     struct {
		ID                       string      `json:"id"`
		Name                     string      `json:"name"`
		Splash                   interface{} `json:"splash"`
		Banner                   string      `json:"banner"`
		Description              interface{} `json:"description"`
		Icon                     string      `json:"icon"`
		Features                 []string    `json:"features"`
		VerificationLevel        int         `json:"verification_level"`
		VanityURLCode            string      `json:"vanity_url_code"`
		PremiumSubscriptionCount int         `json:"premium_subscription_count"`
		Nsfw                     bool        `json:"nsfw"`
		NsfwLevel                int         `json:"nsfw_level"`
	} `json:"guild"`
	Channel struct {
		ID   string `json:"id"`
		Name string `json:"name"`
		Type int    `json:"type"`
	} `json:"channel"`
	ApproximateMemberCount   int `json:"approximate_member_count"`
	ApproximatePresenceCount int `json:"approximate_presence_count"`
}

type CaptchaOnJoin struct {
	CaptchaKey     []string `json:"captcha_key"`
	CaptchaSitekey string   `json:"captcha_sitekey"`
	CaptchaService string   `json:"captcha_service"`
	CaptchaRqdata  string   `json:"captcha_rqdata"`
	CaptchaRqtoken string   `json:"captcha_rqtoken"`
}

type CheckBoostsResponse []struct {
	ID                       string      `json:"id"`
	SubscriptionID           string      `json:"subscription_id"`
	PremiumGuildSubscription interface{} `json:"premium_guild_subscription"`
	Canceled                 bool        `json:"canceled"`
	CooldownEndsAt           interface{} `json:"cooldown_ends_at"`
}
