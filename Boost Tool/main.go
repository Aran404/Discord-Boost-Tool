package main

import (
	auth "BoostBot/Core/Auth"
	joiner "BoostBot/Core/Boost"
	captcha "BoostBot/Core/CapSolver"
	client "BoostBot/Core/Client"
	utils "BoostBot/Core/Utils"
	"strconv"
	"strings"
	"sync"
)

var (
	Boosts     int
	Config     joiner.Config
	name       = "Boost Tool V3"
	ownerid    = "LCDmGSlZxE"
	version    = "1.0"
	Tokens     []string
	Proxies    *utils.Iterator
	Wg         sync.WaitGroup
	Invite     string
	AmtToBoost string
)

func init() {
	utils.Clear()

	Config = utils.LoadConfig("./config.json")

	auth.Api(name, ownerid, version)
	auth.Init()
	auth.License(Config.License)

	if !Config.Proxyless {
		Proxies = utils.NewFromFile("Data/proxies.txt")
	}

	Config.Fingerprinting.ChromeVersion = strings.Split(Config.Fingerprinting.ChromeVersion, ".")[0]
}

func createThread(proxy, token, invite string) {
	tlsClient, err := client.NewTlsClient(proxy, Config.Fingerprinting.ChromeVersion, true, 60)

	if err != nil {
		utils.LogError("%v", err)
		return
	}

	if strings.Contains(token, ":") {
		token = strings.Split(token, ":")[2]
	}

	in := joiner.Instance{
		UserAgent:     Config.Fingerprinting.UserAgent,
		ChromeVersion: Config.Fingerprinting.ChromeVersion,
		Client:        tlsClient,
		Token:         token,
		Invite:        invite,
		Nickname:      Config.Watermark.Nickname,
		Bio:           Config.Watermark.Bio,
		Pfp:           "",
	}

	err = in.GetSession()

	if err != nil {
		utils.LogError("%v", err)
		return
	}

	statusCode, err := in.GetInvite()

	if err != nil {
		utils.LogError("%v", err)
		return
	}

	switch statusCode {
	case 403:
		utils.LogError("Locked Token: %v", in.Token)
		utils.DeleteLine("Data/tokens.txt", in.Token)
		return
	case 401:
		utils.LogError("Invalid Token: %v", in.Token)
		utils.DeleteLine("Data/tokens.txt", in.Token)
		return
	case 429:
		utils.LogError("Rate Limited Token: %v", in.Token)
		return
	}

	statusCode, err = in.JoinServer()

	if err != nil {
		utils.LogError("%v", err)
		return
	}

	switch statusCode {
	case 405:
		utils.LogInfo("Captcha On Join: %v", in.Token)
		Solver := captcha.NewSolver(Config.APIKey, in.UserAgent, in.SiteKey, in.Url, in.RqData)

		if err != nil {
			utils.LogError("%v", err)
			return
		}

		solution := Solver.CapsolverSolve()

		if solution == "" {
			return
		}

		status, err := in.SubmitCaptcha(solution)

		if err != nil {
			utils.LogError("%v", err)
			return
		}

		if status == 200 {
			utils.LogSuccess("Joined Server: %v", in.Token)
		} else {
			utils.LogError("Could Not Join, Token: %v", in.Token)
			return
		}

	case 403:
		utils.LogError("Locked Token: %v", in.Token)
		utils.DeleteLine("Data/tokens.txt", in.Token)
		return
	case 401:
		utils.LogError("Invalid Token: %v", in.Token)
		utils.DeleteLine("Data/tokens.txt", in.Token)
		return
	case 429:
		utils.LogError("Rate Limited Token: %v", in.Token)
		return
	case 200, 201, 204:
		utils.LogSuccess("Joined Server: %v", in.Token)
	}

	amount, err := in.CheckBoosts()

	if err != nil {
		utils.LogError("%v", err)
		return
	}

	if amount <= 0 {
		utils.LogError("No Boosts: %v", in.Token)
		return
	}

	err = in.BoostServer()

	if err != nil {
		utils.DeleteLine("Data/tokens.txt", in.Token)
		utils.LogError("%v", err)
		return
	} else {
		utils.LogSuccess("Boosted Server: %v", in.Token)
		utils.DeleteLine("Data/tokens.txt", in.Token)
		Boosts += 2
	}

	err = in.Watermark()

	if err != nil {
		utils.LogError("%v", err)
	}
}

func main() {
	for {
		utils.Clear()

		Tokens = utils.Readlines("Data/tokens.txt")

		utils.Title("Aran ^| Boost Tool | Boost Stock: %d", len(Tokens)*2)

		Invite = utils.LogInput("%v", "What server do you want to boost")
		AmtToBoost = utils.LogInput("%v", "How many times do you want to boost")

		if strings.Contains(Invite, ".gg/") {
			Invite = strings.Split(Invite, ".gg/")[1]
		} else if strings.Contains(Invite, "invite/") {
			Invite = strings.Split(Invite, "invite/")[1]
		}

		utils.Clear()

		Parsed, _ := strconv.Atoi(AmtToBoost)

		guard := make(chan struct{}, Parsed/2)

		for i := 0; i < Parsed/2; i++ {
			guard <- struct{}{}
			Wg.Add(1)

			var Proxy string

			if !Config.Proxyless {
				Proxy = Proxies.Next()
			} else {
				Proxy = ""
			}

			go func(i int) {
				token := Tokens[i]
				createThread(Proxy, token, Invite)
				Wg.Done()
				<-guard
			}(i)
		}

		Wg.Wait()

		utils.LogSuccess("Boosted %v/%v", Boosts, AmtToBoost)

		utils.LogInput("%v", "Click Enter To Continue")
	}
}
