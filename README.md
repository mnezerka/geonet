# GeoNet

GeoNet is a library for generating net from multiple gps tracks.

[![Go](https://github.com/mnezerka/geonet/actions/workflows/go.yml/badge.svg?branch=master)](https://github.com/mnezerka/geonet/actions/workflows/go.yml)


## Overview

Demostration on set of four GPS tracks located int the same area:

<img src="doc/images/overview_tracks.svg" width="800px"/>

All tracks processed nad merged into one network (numbers attached to each
segment denote which tracks where merged):

<img src="doc/images/overview_geonet.svg" width="800px"/>

Overview of the processing flow:

```mermaid
%%{init: {'theme':'forest'}}%%
flowchart TD
  Read[Read tracks from filesystem] --> Match[Match points and edges]
  Read --> Interpolation[Interpolate each track before matching]
  Interpolation --> Match
  Match --> Geonet[(Net in memory)]

  Load[Load net from filesystem] --> Geonet
  Geonet --> Simplify
  Geonet --> Save[Save net to filesystem]

  Simplify --> Export
  Geonet --> Export
  Export --> Geojson
  Export --> Json
  Export --> SVG
```

## Usage

Generate geonet from gpx files in `data` directory. Save net in data.geonet
```bash
geonet net data/*gpx --interpolate --save > data.geonet
```

Load net from file and generate html page:
```bash
geonet net --load data.geonet --simplify --export > data.json
```

### Matching

Algorithm for building the network:
- for each track
  - for each point of track
    - look for existing point which is nearby
    - if such point exists, reuse it, else register as new point
    - create edge for each newly registered point

#### Distance-based matching

Use `--match-max-dist meters` flag to configure the matching algorithm. Setting
distance in meters affects searching of existing points which are nearby.

* the bigger the value → less points in net, but details are lost
* the smaller the value → more points in net, more details, but tracks are not merged properly

#### Direction-aware matching

By default the nearest-point search also takes the current direction of travel
into account. The direction is derived from the last two resolved track points.
Candidates that are ahead of the track are preferred over equally-close (or even
slightly closer) candidates that are behind or sideways.

This is controlled by `--match-dir-weight`:

| value | effect |
|---|---|
| `0.0` | pure distance — identical to the original behaviour |
| `0.5` | mild bias; a behind-candidate is penalised ×1.5 |
| `1.0` | balanced *(default)*; a behind-candidate is penalised ×2 |
| `2.0` | strong bias; a behind-candidate is penalised ×3 |

The penalty formula applied to each candidate's raw distance is:

```
score = distance × (1 + weight × (1 − cos(Δθ)) / 2)
```

where `Δθ` is the angle between the direction of travel and the bearing toward
the candidate. Direction is unavailable for the first two points of every
track, in which case the algorithm falls back to pure distance matching.

```bash
# default balanced direction preference
./geonet net files --match-max-dist 50 --match-dir-weight 1.0

# disable direction weighting (pure distance)
./geonet net files --match-max-dist 50 --match-dir-weight 0

# strong direction preference
./geonet net files --match-max-dist 50 --match-dir-weight 2.0
```

Source tracks:

<img src="doc/images/matching_tracks.svg" width="800px"/>

Matching distance 1 meter:

```bash
./geonet net files --match-max-dist 1
```

<img src="doc/images/matching_1.svg" width="800px"/>

Matching distance 5 meters:

```bash
./geonet net files --match-max-dist 5
```

<img src="doc/images/matching_5.svg" width="800px"/>

Matching distance 10 meters:

```bash
./geonet net files --match-max-dist 10
```

<img src="doc/images/matching_10.svg" width="800px"/>

Matching distance 50 meters:

```bash
./geonet net files --match-max-dist 50
```

<img src="doc/images/matching_50.svg" width="800px"/>


### Interpolation

Interpolation is an optional preprocessing step that adjusts track points before the track is integrated into the network.

```bash
geonet net files --interpolate --int-dist 10
```

Source track:

<img src="doc/images/interpolation_track.svg" width="800px"/>

Track after interpolation to 10 meters:

```bash
geonet net files --interpolate --int-dist 10
```

<img src="doc/images/interpolation_10.svg" width="800px"/>

Track after interpolation to 30 meters:

```bash
geonet net files --interpolate --int-dist 30
```

<img src="doc/images/interpolation_30.svg" width="800px"/>

### Simplify

Simplification analyzes the track and removes unnecessary points based on the
selected accuracy in meters, using the Douglas-Peucker algorithm. Use flag
`--simplify` to enable simplification. Use flag `--sim-min-dist number` to
set the accuracy in meters.

Note: be aware that matching is mandatory part of network building and affects distancies
between points. Use `--match-max-dist 1` to avoid impac of matching algorithm to minimum.

Source track:

<img src="doc/images/simplify_track.svg" width="800px"/>

Track after simplification to 10 meters:

```bash
geonet net files --match-max-dist 1 --simplify --sim-min-dist 10
```

<img src="doc/images/simplify_10.svg" width="800px"/>

Track after simplification to 50 meters:

```bash
geonet net files --match-max-dist 1 --simplify --sim-min-dist 50
```
<img src="doc/images/simplify_50.svg" width="800px"/>



