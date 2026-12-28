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
go install github.com/a-h/templ/cmd/templ@latest
1. make watch
5. open http://localhost:8080


## Endpoints used

    GET  /api/epg/events/grid?limit=100&filter=[{"field":"title","type":"string","value":"…"}]
    GET  /api/dvr/entry/grid_upcoming
    GET  /api/dvr/config/grid
    POST /api/dvr/entry/create_by_event   (form: config_uuid, event_id)

Scheduled state uses the first 50 upcoming recordings returned by Tvheadend's
default grid limit.

## Verify with curl before trusting the code

    curl -s 'http://tvh-host:9981/api/epg/events/grid?limit=3&filter=%5B%7B%22field%22%3A%22title%22%2C%22type%22%3A%22string%22%2C%22value%22%3A%22news%22%7D%5D' | head -c 600
    curl -s 'http://tvh-host:9981/api/dvr/config/grid' | head -c 600
    curl -sv -X POST 'http://tvh-host:9981/api/dvr/entry/create_by_event' \
      -d 'config_uuid=<full-uuid>' -d 'event_id=<eventId>'
