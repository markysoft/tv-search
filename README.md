# tv-search

Search Tvheadend's EPG by programme title and schedule one-off recordings. Go +
templ + uber fx + Datastar v1 + Bulma.

## Layout

    cmd/web/main.go                  fx wiring, mux, lifecycle
    internal/config/config.go        env: TVH_URL, LISTEN, TVH_DVR_CONFIG
    internal/tvh/client.go           Tvheadend JSON API client
    internal/search/service.go       query building, caching, scheduling
    internal/web/handlers.go         Datastar SSE handlers
    internal/web/components/         templ UI (Bulma layout)

## Run

1. go mod init tv-search go get github.com/a-h/templ
   github.com/starfederation/datastar-go go.uber.org/fx
2. go install github.com/a-h/templ/cmd/templ@latest
3. templ generate # writes *_templ.go next to the .templ files
4. Run `go run ./cmd/web`; set `TVH_URL=http://tvh-host:9981` to override the default `http://192.168.0.233:9981`.
5. open http://localhost:8080

## Styling

Bulma 1.x from the jsDelivr CDN (no build step, no local CSS). There is no local
stylesheet any more; everything is Bulma classes. To self-host, drop the
downloaded `bulma.min.css` into an embedded `static/` dir and point the `<link>`
at it.

The search input uses a `fas fa-search` icon, which needs Font Awesome — the CDN
link for it is not included, so the icon simply won't show. Add

    <link rel="stylesheet" href="https://cdn.jsdelivr.net/npm/@fortawesome/fontawesome-free@6/css/all.min.css"/>

to `<head>` if you want it, or delete the `<span class="icon is-left">` block.

Bulma is light-only; for dark mode add the `bulma-prefers-dark` stylesheet after
the main one, or switch to `@media (prefers-color-scheme: dark)` overrides.

## Endpoints used

    GET  /api/epg/events/grid?limit=100&filter=[{"field":"title","type":"string","value":"…"}]
    GET  /api/dvr/config/grid
    POST /api/dvr/entry/create_by_event   (form: config_uuid, event_id)

## Verify with curl before trusting the code

    curl -s 'http://tvh-host:9981/api/epg/events/grid?limit=3&filter=%5B%7B%22field%22%3A%22title%22%2C%22type%22%3A%22string%22%2C%22value%22%3A%22news%22%7D%5D' | head -c 600
    curl -s 'http://tvh-host:9981/api/dvr/config/grid' | head -c 600
    curl -sv -X POST 'http://tvh-host:9981/api/dvr/entry/create_by_event' \
      -d 'config_uuid=<full-uuid>' -d 'event_id=<eventId>'
