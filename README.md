# Route user agent
This is a traefik middleware plugin that I created to serve content based on user agent.
I guess "route" isn't a very good name at the moment since I don't route anything but perhaps this will change in the future.

## Usage
Example yaml-config:
```yaml
http:
  middlewares:
    rua:
      plugin:
        route-user-agent:
          UserAgentRoutes:
            - regex: "(?i)curl"
              file: "/etc/traefik/static/rua-curl.txt"
            - regex: "(?i)wget"
              file: "/etc/traefik/static/rua-wget.txt"

  routers:
      whoami:
        service: whoami
        entrypoints:
          - "web"
          - "websecure"
        rule: "Host(`whoami.example.com`)"
      middlewares:
        - rua
```
Sending a request to `whoami.example.com` will route to the whoami-service unless user agent matches one of the regexes in the list.
If user agent matches one of the regexes it will send a response with the content of the file.
If the file is unable to be read by traefik the middleware will call `next.ServeHTTP()` and in my case the whoami-service would be served. (Haven't decided if this is a bug or feature yet)

If there are multiple matches the first match in the list will be served (or call `next.ServeHTTP()` if file can't be read)
