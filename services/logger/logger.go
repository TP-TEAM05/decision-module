package logger

import (
	"log"

	"github.com/getsentry/sentry-go"
)

func Init() {
	err := sentry.Init(sentry.ClientOptions{
		Dsn:              "https://ed7ade70b687541208f96cfdb8e8d87a@o4508080703864832.ingest.de.sentry.io/4508080891035728",
		TracesSampleRate: 1.0,
	})
	if err != nil {
		log.Fatalf("sentry.Init: %s", err)
	}
}
