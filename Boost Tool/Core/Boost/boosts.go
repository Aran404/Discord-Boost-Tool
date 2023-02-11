package boost

import (
	"encoding/json"
	"fmt"
	"strings"

	http "github.com/bogdanfinn/fhttp"
)

func (in *Instance) CheckBoosts() (int, error) {
	var Response CheckBoostsResponse
	req, err := http.NewRequest("GET", "https://discord.com/api/v9/users/@me/guilds/premium/subscription-slots", nil)

	if err != nil {
		return -1, err
	}

	in.AddHeaders(false, map[string]string{
		`authority`:            `discord.com`,
		`accept`:               `*/*`,
		`accept-language`:      `en-US,en`,
		`authorization`:        in.Token,
		`content-type`:         `application/json`,
		`dnt`:                  `1`,
		`origin`:               `https://discord.com`,
		`sec-ch-ua`:            `"Not?A_Brand";v="8", "Chromium";v="` + in.ChromeVersion + `", "Google Chrome";v="` + in.ChromeVersion + `"`,
		`sec-ch-ua-mobile`:     `?0`,
		`sec-ch-ua-platform`:   `"macOS"`,
		`sec-fetch-dest`:       `empty`,
		`sec-fetch-mode`:       `cors`,
		`sec-fetch-site`:       `same-origin`,
		`user-agent`:           in.UserAgent,
		`x-context-properties`: in.ContextProperties,
		`x-debug-options`:      `bugReporterEnabled`,
		`x-discord-locale`:     `en-US`,
		`x-super-properties`:   in.SuperProperties,
	}, req)

	resp, err := in.Client.Do(req)

	if err != nil {
		return -1, err
	}

	if !Ok(resp.StatusCode) {
		return -1, fmt.Errorf("could not get boost ids, Status Code: %v", resp.StatusCode)
	}

	json.NewDecoder(resp.Body).Decode(&Response)

	for _, boost := range Response {
		if !boost.Canceled || boost.CooldownEndsAt == "null" {
			in.BoostIds = append(in.BoostIds, boost.ID)
		}
	}

	return len(in.BoostIds), nil
}

func (in *Instance) BoostServer() error {
	var Data = strings.NewReader(fmt.Sprintf(`{"user_premium_guild_subscription_slot_ids":["%v","%v"]}`, in.BoostIds[0], in.BoostIds[1]))
	req, err := http.NewRequest("PUT", "https://discord.com/api/v9/guilds/"+in.GuildId+"/premium/subscriptions", Data)

	if err != nil {
		return err
	}

	in.AddHeaders(false, map[string]string{
		`authority`:            `discord.com`,
		`accept`:               `*/*`,
		`accept-language`:      `en-US,en`,
		`authorization`:        in.Token,
		`content-type`:         `application/json`,
		`dnt`:                  `1`,
		`origin`:               `https://discord.com`,
		`sec-ch-ua`:            `"Not?A_Brand";v="8", "Chromium";v="` + in.ChromeVersion + `", "Google Chrome";v="` + in.ChromeVersion + `"`,
		`sec-ch-ua-mobile`:     `?0`,
		`sec-ch-ua-platform`:   `"macOS"`,
		`sec-fetch-dest`:       `empty`,
		`sec-fetch-mode`:       `cors`,
		`sec-fetch-site`:       `same-origin`,
		`user-agent`:           in.UserAgent,
		`x-context-properties`: in.ContextProperties,
		`x-debug-options`:      `bugReporterEnabled`,
		`x-discord-locale`:     `en-US`,
		`x-super-properties`:   in.SuperProperties,
	}, req)

	resp, err := in.Client.Do(req)

	if err != nil {
		return err
	}

	if !Ok(resp.StatusCode) {
		return fmt.Errorf("could not boost server, Status Code: %v", resp.StatusCode)
	}

	return nil
}

func (in *Instance) Watermark() error {
	var Data = strings.NewReader(`{"nick":"` + in.Nickname + `"}`)
	req, err := http.NewRequest("PATCH", "https://discord.com/api/v9/guilds/"+in.GuildId+"/members/@me", Data)

	if err != nil {
		return err
	}

	in.AddHeaders(false, map[string]string{
		`authority`:            `discord.com`,
		`accept`:               `*/*`,
		`accept-language`:      `en-US,en`,
		`authorization`:        in.Token,
		`content-type`:         `application/json`,
		`dnt`:                  `1`,
		`origin`:               `https://discord.com`,
		`sec-ch-ua`:            `"Not?A_Brand";v="8", "Chromium";v="` + in.ChromeVersion + `", "Google Chrome";v="` + in.ChromeVersion + `"`,
		`sec-ch-ua-mobile`:     `?0`,
		`sec-ch-ua-platform`:   `"macOS"`,
		`sec-fetch-dest`:       `empty`,
		`sec-fetch-mode`:       `cors`,
		`sec-fetch-site`:       `same-origin`,
		`user-agent`:           in.UserAgent,
		`x-context-properties`: in.ContextProperties,
		`x-debug-options`:      `bugReporterEnabled`,
		`x-discord-locale`:     `en-US`,
		`x-super-properties`:   in.SuperProperties,
	}, req)

	_, err = in.Client.Do(req)

	if err != nil {
		return err
	}

	Data = strings.NewReader(`{"bio":"` + in.Bio + `"}`)
	req, err = http.NewRequest("PATCH", "https://discord.com/api/v9/users/@me/profile", Data)

	if err != nil {
		return err
	}

	in.AddHeaders(false, map[string]string{
		`authority`:            `discord.com`,
		`accept`:               `*/*`,
		`accept-language`:      `en-US,en`,
		`authorization`:        in.Token,
		`content-type`:         `application/json`,
		`dnt`:                  `1`,
		`origin`:               `https://discord.com`,
		`sec-ch-ua`:            `"Not?A_Brand";v="8", "Chromium";v="` + in.ChromeVersion + `", "Google Chrome";v="` + in.ChromeVersion + `"`,
		`sec-ch-ua-mobile`:     `?0`,
		`sec-ch-ua-platform`:   `"macOS"`,
		`sec-fetch-dest`:       `empty`,
		`sec-fetch-mode`:       `cors`,
		`sec-fetch-site`:       `same-origin`,
		`user-agent`:           in.UserAgent,
		`x-context-properties`: in.ContextProperties,
		`x-debug-options`:      `bugReporterEnabled`,
		`x-discord-locale`:     `en-US`,
		`x-super-properties`:   in.SuperProperties,
	}, req)

	_, err = in.Client.Do(req)

	if err != nil {
		return err
	}

	Data = strings.NewReader(`{"avatar":"` + in.Pfp + `"}`)
	req, err = http.NewRequest("PATCH", "https://discord.com/api/v9/users/@me", Data)

	if err != nil {
		return err
	}

	in.AddHeaders(false, map[string]string{
		`authority`:            `discord.com`,
		`accept`:               `*/*`,
		`accept-language`:      `en-US,en`,
		`authorization`:        in.Token,
		`content-type`:         `application/json`,
		`dnt`:                  `1`,
		`origin`:               `https://discord.com`,
		`sec-ch-ua`:            `"Not?A_Brand";v="8", "Chromium";v="` + in.ChromeVersion + `", "Google Chrome";v="` + in.ChromeVersion + `"`,
		`sec-ch-ua-mobile`:     `?0`,
		`sec-ch-ua-platform`:   `"macOS"`,
		`sec-fetch-dest`:       `empty`,
		`sec-fetch-mode`:       `cors`,
		`sec-fetch-site`:       `same-origin`,
		`user-agent`:           in.UserAgent,
		`x-context-properties`: in.ContextProperties,
		`x-debug-options`:      `bugReporterEnabled`,
		`x-discord-locale`:     `en-US`,
		`x-super-properties`:   in.SuperProperties,
	}, req)

	_, err = in.Client.Do(req)

	if err != nil {
		return err
	}

	return nil
}
