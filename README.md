# vestaboard-note

A Go CLI for the [Vestaboard Note](https://www.vestaboard.com/note) — the compact 3×15 split-flap display. Point it at your location, add your API token, and the daemon takes care of the rest.

Twenty subcommands. No subscriptions.

---

## Quick start

**1. Get your API token**
Open the Vestaboard mobile app → Settings → Developer → create a token.

**2. Clone and configure**
```sh
git clone https://github.com/nicoleyson/vestaboard-note.git
cd vestaboard-note
make config-init     # creates config.yaml from the example, readable only by you
```
Fill in `token`, `lat`, and `lon`. Everything else is optional. The file holds your API tokens and private calendar URLs, so `note` warns if other users can read it.

**3. Build and try it**
```sh
make build
./note weather
./note status        # preview all subcommands without sending
```
Run `make check` before committing: it runs the same formatting, vet, staticcheck, vulnerability and race-detector checks as CI.

**4. Run the daemon**
```sh
make daemon          # builds, installs, enables linger, and starts as a systemd user service
```

Or use cron if you prefer — see [Scheduling with cron](#scheduling-with-cron) below.

---

## Subcommands

| Command | What it shows | Requires |
|---|---|---|
| `weather` | Temp, conditions, color row — real observed data from nearest airport METAR station | `lat`, `lon` |
| `clock` | Day, date, and time | — |
| `calendar` | Next upcoming event from your calendar | `ical_urls` |
| `moonphase` | Lunar phase name, illumination split across color tiles | — |
| `season` | Current astronomical season with progress percentage; uses `lat` to pick the hemisphere when set | — |
| `suntime` | Next sunrise or sunset with color row | `lat`, `lon` |
| `sunscene` | Animated sky scene — sun arc and sky color shift through the day | `lat`, `lon` |
| `air` | US AQI with color row (green → hazardous) | `lat`, `lon` |
| `uv` | UV index with color scale | `lat`, `lon` |
| `rain` | Precipitation level and intensity | `lat`, `lon` |
| `pollen` | Pollen level and dominant type (grass / tree / weed) | `lat`, `lon` |
| `dewpoint` | Dew point °F, relative humidity %, and comfort label (DRY → OPPRESSIVE) | `lat`, `lon` |
| `flights` | Aircraft currently overhead — callsign, origin, altitude | `lat`, `lon` |
| `satellites` | Notable satellite overhead — ISS, GPS, Iridium — with elevation and direction | `lat`, `lon` |
| `holiday` | Today's public holiday by location (200+ countries via Nager.Date) | `lat`, `lon` |
| `countdown` | Days until a configured event | `countdowns` in config |
| `discogs` | A record from your collection matched to current weather and time of day | `discogs_username`, `discogs_token`, `lat`, `lon` |
| `tearoff` | Tear-off calendar showing today's date | — |
| `weekprogress` | Week progress bar — green tiles advance Mon–Sun, day name centered | — |
| `pattern` | Color art — stripes, checker, hearts, confetti, rainbow, and more. `pattern current` picks a seasonal or holiday-aware palette | — |
| `daemon` | Run the full schedule continuously as a background process | `timezone` in config |
| `status` | Preview all subcommands without sending anything to the board | — |
| `movie [duration]` | Pause scheduled display updates (defaults to 2 hours); use `movie off` to resume or `movie status` to check | — |

### Trivial-skip flag

`rain`, `air`, `pollen`, `dewpoint`, `flights`, `holiday`, and `satellites` support `--skip-trivial`. When the data is unremarkable (no rain, good air quality, clear skies, no holiday today), the subcommand exits without sending. The daemon uses this automatically for the appropriate jobs.

```sh
./note rain --skip-trivial      # only sends if it's actually raining
./note holiday --skip-trivial   # only sends on actual holidays
```

Every board subcommand accepts `-h` for its usage. Unknown flags and unexpected arguments are rejected with exit code 2, and the daemon logs and skips any scheduled job whose `args` do not parse.

Unknown keys in `config.yaml` (usually typos, such as `ical_url` for `ical_urls`), malformed observance dates, and invalid timezones are reported as warnings on every run; the rest of the config still applies.

---

## Daemon

The daemon runs continuously, waking up each minute to check the schedule and fire jobs at the right local time. Timezone is configured in `config.yaml` — no server timezone setup required.

> **Note**: `make daemon` automatically runs `loginctl enable-linger` so the daemon survives SSH logouts and server reboots. Without linger, systemd user services only run while you're logged in.

```sh
make daemon          # install and start as a systemd user service (Linux)
make daemon-uninstall  # stop and remove the service
```

Check status and logs:
```sh
systemctl --user status vestaboard
journalctl --user -u vestaboard -f
```

The daemon uses the built-in default schedule unless you define a `schedule` block in `config.yaml`. See [Config reference](#config-reference) for the full schema.

To deploy an update:
```sh
git pull && make build && make daemon
```

---

## Movie mode

Pause all scheduled updates for a while without changing your schedule:

```sh
note movie          # pause for 2 hours
note movie 90m      # pause for 90 minutes (Go duration syntax)
note movie status   # see when the pause ends
note movie off      # resume scheduled updates now
```

The pause is stored alongside `config.yaml`, so the daemon and cron jobs see the same state. For a phone-friendly trigger, create an iOS Shortcut that runs `ssh user@your-server 'cd /path/to/vestaboard-note && ./note movie 2h'`; create a second shortcut with `movie off` to resume early. This requires SSH access from the phone.

On a detected public holiday for your configured location, scheduled jobs and manual display commands show the holiday sign instead of their usual content. On normal days, commands work as usual. If holiday lookup fails, the requested display command runs normally.

Customize observances in `config.yaml`. Custom dates can recur every year (`MM-DD`) or apply to one year (`YYYY-MM-DD`); exclusions match holiday names case-insensitively, including built-in observances and public holidays:

```yaml
holiday_observances:
  - name: FAMILY DAY
    date: "06-14"
  - name: REUNION
    date: "2027-08-21"

holiday_exclude:
  - "Groundhog"
  - "Columbus"
```

---

## Scheduling with cron

The repo includes `crontab.template` with a recommended schedule as an alternative to the daemon. Install it with:

```sh
make cron            # install the schedule, replacing any earlier copy
make cron-init       # install only if no schedule is installed yet
make cron-uninstall  # remove the vestaboard block from your crontab
```

You can override the install path:
```sh
make cron NOTE_BIN=/usr/local/bin/note
make cron VESTABOARD_DIR=/custom/path
```

Entries are merged into your user crontab inside `# BEGIN VESTABOARD` / `# END VESTABOARD` markers. The rest of your crontab is left untouched. Works on both macOS and Linux.

The crontab schedule fires jobs at hardcoded hours and expects the server clock to be set to your local timezone. The daemon is easier for most setups since timezone is handled in `config.yaml`.

**Clock mode** — if you want the board cycling all day as a live clock:
```cron
* * * * *    cd $VESTABOARD_DIR && ./note clock
*/15 * * * * cd $VESTABOARD_DIR && ./note sunscene
*/30 * * * * cd $VESTABOARD_DIR && ./note weather
0 * * * *    cd $VESTABOARD_DIR && ./note calendar
```

The Vestaboard rate limit is 1 message per 15 seconds. `clock` every minute is the fastest practical cadence without hitting it.

---

## Shell completion

```sh
note completion bash >> ~/.bash_profile
note completion zsh  >> ~/.zshrc
note completion fish > ~/.config/fish/completions/note.fish
```

Reload your shell. Tab-completes subcommand names and `pattern` variants.

---

## Config reference

```yaml
token: YOUR_TOKEN_HERE      # required — from Vestaboard app → Settings → Developer
lat: 45.5051                # your latitude
lon: -122.6750              # your longitude

# calendar: one or more iCal secret URLs
# Google Calendar → gear → Settings → your calendar → Secret address in iCal format
ical_urls:
  - https://calendar.google.com/calendar/ical/you%40gmail.com/private-abc123/basic.ics

# countdown: named dates to count down (or back) to
countdowns:
  - label: VACATION
    date: "2027-07-04T00:00:00Z"

# discogs: your collection username and API token
# discogs.com → Settings → Developers → Generate token
discogs_username: yourname
discogs_token: YOUR_DISCOGS_TOKEN

# daemon: timezone and schedule
# timezone must be a valid IANA name — https://en.wikipedia.org/wiki/List_of_tz_database_time_zones
# If omitted, the system local timezone is used.
timezone: America/Los_Angeles

# schedule: optional — if omitted, the built-in default schedule is used.
# repeat_minutes + until_hour: repeat every N minutes from hour through until_hour.
# args: flags passed to the subcommand (e.g. --skip-trivial).
schedule:
  - command: weather
    hour: 8
    minute: 0
    repeat_minutes: 30
    until_hour: 19
  - command: uv
    hour: 9
    args: [--skip-trivial]
  # see config.yaml.example for the full default schedule
```

Set `VESTABOARD_CONFIG=/path/to/config.yaml` to use a config file outside the default location.

---

## APIs used

Everything is free. Most require no account.

| Subcommand | Source |
|---|---|
| weather | [aviationweather.gov](https://aviationweather.gov/) METAR (no key) |
| air, uv, rain, pollen, dewpoint | [Open-Meteo](https://open-meteo.com/) (no key) |
| suntime, sunscene | [sunrise-sunset.org](https://sunrise-sunset.org/api) (no key) |
| flights | [OpenSky Network](https://opensky-network.org/) (no key) |
| satellites | [Satlas](https://satlas.app/) (no key) |
| holiday | [Nager.Date](https://date.nager.at/) + [Nominatim](https://nominatim.org/) (no key) |
| calendar | iCal secret URL (your Google/iCloud/Outlook calendar) |
| discogs | [Discogs API](https://www.discogs.com/developers) (free token) |
| moonphase, season, countdown, tearoff, clock, pattern | local math only |
