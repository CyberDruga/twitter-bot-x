package main

import (
	"iter"
	"slices"
)

// INFO: Twitter webhook messages
type TokenResponse struct {
	ResponseToken string `json:"response_token"`
}

type WebhookMessage struct {
	Data Data `json:"data"`
}

type Data struct {
	EventType string  `json:"event_type"`
	Tag       string  `json:"tag"`
	Payload   Payload `json:"payload"`
}

type Payload struct {
	Id string `json:"id"`
}

// INFO: Config file

type Config struct {
	ConsumerKey    string `toml:"consumer_key"`
	ConsumerSecret string `toml:"consumer_secret"`
	Rules          Rules  `toml:"rule"`
}

type Rules []Rule

func (r Rules) RulesFromTag(tag string) iter.Seq[Rule] {
	return func(yield func(Rule) bool) {
		for _, rule := range r {
			if slices.Contains(rule.Tags, tag) {
				if !yield(rule) {
					break
				}
			}
		}
	}
}

var config Config

type Rule struct {
	WebhookUrl string   `toml:"webhook_url"`
	Tags       []string `toml:"tags"`
	Message    string   `toml:"message"`
}
