package link_test

import (
	"testing"

	"github.com/bdumitrua/application-tracker-go/internal/link"
)

func TestTrackingParametersAreRemoved(t *testing.T) {
	for name, urls := range map[string][2]string{
		"hh.ru labels": {
			"https://hh.ru/vacancy/123456?from=applicant_recommendation&hhtmFrom=main&hhtmFromLabel=rec",
			"https://hh.ru/vacancy/123456",
		},
		"utm and click ids": {
			"https://example.com/jobs/1?utm_source=tg&UTM_Medium=post&gclid=abc&fbclid=x&yclid=1&_gl=1*x",
			"https://example.com/jobs/1",
		},
		"meaningful parameters stay in order": {
			"https://www.linkedin.com/jobs/view/?currentJobId=42&trk=public&refId=r&page=2",
			"https://www.linkedin.com/jobs/view/?currentJobId=42&page=2",
		},
		"a fragment stays": {"https://example.com/a?utm_campaign=x#apply", "https://example.com/a#apply"},
		"the encoding of the rest stays": {
			"https://example.com/s?q=php%20dev&tags[]=a&utm_term=x",
			"https://example.com/s?q=php%20dev&tags[]=a",
		},
		"a page after # keeps its parameters": {
			"https://example.com/?utm_source=x#/jobs?from=search&id=5", "https://example.com/#/jobs?from=search&id=5",
		},
		"no query but a page after #": {"https://example.com/#/jobs?ref=2", "https://example.com/#/jobs?ref=2"},
		"no query":                    {"https://example.com/jobs", "https://example.com/jobs"},
	} {
		t.Run(name, func(t *testing.T) {
			if got := link.Clean(urls[0]); got != urls[1] {
				t.Fatalf("Clean = %q, want %q", got, urls[1])
			}
		})
	}
}
