package route_user_agent

import (
	"context"
	"fmt"
	"log"
	"net/http"
	"os"
	"regexp"
)

type Config struct {
	UserAgentRoutes []map[string]string `json:"userAgentRoutes,omitempty"`
}

func CreateConfig() *Config {
	return &Config{}
}

type RouteUserAgent struct {
	userAgentRoutes []map[string]string
	next            http.Handler
	name            string
}

func New(ctx context.Context, next http.Handler, config *Config, name string) (http.Handler, error) {
	quit := false
	for index, value := range config.UserAgentRoutes {
		if _, ok := value["regex"]; !ok {
			fmt.Errorf("key 'regex' not defiend at index %d", index)
			quit = true
		}
		_, okFile := value["file"]

		if !okFile {
			fmt.Errorf("key 'file' is not defiend at index %d", index)
			quit = true
		}

		if quit {
			return nil, fmt.Errorf("Errors occured, exiting...")
		}
	}

	return &RouteUserAgent{
		userAgentRoutes: config.UserAgentRoutes,
		next:            next,
		name:            name,
	}, nil
}

func (a *RouteUserAgent) ServeHTTP(rw http.ResponseWriter, req *http.Request) {
	for _, value := range a.userAgentRoutes {
		match, err := regexp.MatchString(value["regex"], req.UserAgent())

		if err != nil {
			fmt.Errorf(err.Error())
		}

		if match {
			if file, err := os.ReadFile(value["file"]); err == nil {
				fmt.Fprint(rw, string(file))
				return
			} else {
				log.Print(err)
			}
		}

	}
	a.next.ServeHTTP(rw, req)
}
