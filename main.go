package main

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"sync"

	"charm.land/log/v2"
	"github.com/BurntSushi/toml"
)

func panicIfErr(err any) {
	if err != nil {
		panic(err)
	}
}

var m sync.Mutex

func Webhook(w http.ResponseWriter, r *http.Request) {

	defer func() {
		if err := recover(); err != nil {
			log.Error("Event panicked, but recovered!",
				"Error", err)
		}
	}()

	switch r.Method {

	case "POST":
		m.Lock()
		defer m.Unlock()

		defer r.Body.Close()

		log.Info("Event received. Validating...")

		// INFO: validation
		var data []byte
		if tmp, err := io.ReadAll(r.Body); err != nil {
			log.Error("couldn't read from body", "error", err)
			http.Error(w, err.Error(), 500)
			return
		} else {
			data = tmp
		}

		var signature string
		if tmp, ok := r.Header["X-Twitter-Webhooks-Signature"]; !ok || len(tmp) < 1 {
			log.Error("Headers didn't have webhooks signature")
			log.Debug("", "header", r.Header)
			http.Error(w, "Headers didn't have webhooks signature", 500)
			return
		} else {
			signature = tmp[0]
		}

		var hash = hmac.New(sha256.New, []byte(config.ConsumerSecret))

		if _, err := hash.Write(data); err != nil {
			log.Error("couldn't verify authenticity", "error", err)
			http.Error(w, err.Error(), 500)
			return
		}

		var sum = fmt.Sprintf("sha256=%s", base64.StdEncoding.EncodeToString(hash.Sum(nil)))

		if !hmac.Equal([]byte(signature), []byte(sum)) {
			http.Error(w, "Unauthorized", 401)
			log.Error("Unauthorized")
		}

		log.Debug("Parsing POST",
			"headers", r.Header,
			"data", string(data))

		log.Info("Event validated!")
		// INFO: Validation end

		var event WebhookMessage

		if err := json.Unmarshal(data, &event); err != nil {
			log.Error("Couldn't unmarshal event data", "error", err)
			http.Error(w, err.Error(), 500)
			return
		}

		for rule := range config.Rules.RulesFromTag(event.Data.Tag) {
			var message = fmt.Sprintf("%s\nhttps://fixupx.com/i/status/%s", rule.Message, event.Data.Payload.Id)

			log.Info("Executing rule",
				"tag", event.Data.Tag,
				"message", message)

			SendWebhookMessage(rule.WebhookUrl, message)
		}

		log.Info("Event ended with no problems")
		fmt.Fprint(w, "OK!")

	default: // GET method
		log.Info("Authenticating...")
		r.ParseForm()

		log.Debug("Parsing GET", "r.Form", r.Form)
		var crc = r.Form["crc_token"]

		var hash = hmac.New(sha256.New, []byte(config.ConsumerSecret))

		if _, err := hash.Write([]byte(crc[0])); err != nil {
			log.Error("couldn't sign the crc_token ", "error", err)
			http.Error(w, err.Error(), 500)
			return
		}

		var result = base64.StdEncoding.EncodeToString(hash.Sum(nil))

		var response = TokenResponse{
			ResponseToken: fmt.Sprintf("sha256=%s", result),
		}

		var data, err = json.Marshal(response)
		if err != nil {
			log.Error("couldn't marshal the response into json", "error", err)
			http.Error(w, err.Error(), 500)
			return
		}

		log.Debug("Replying", "json", string(data)[:15]+"...")

		fmt.Fprint(w, string(data))

		log.Info("Authenticated")

	}
}

func main() {

	log.Debug("Debug mode")

	var _, err = toml.DecodeFile("./config.toml", &config)

	panicIfErr(err)

	if config.ConsumerKey == "" || config.ConsumerSecret == "" {
		panic("conumer_key and/or consumer_secret is empty")
	}

	http.HandleFunc("/twitter-webhook", Webhook)

	log.Info("Server starting...")

	log.Fatal(http.ListenAndServe(":8080", nil))

}
