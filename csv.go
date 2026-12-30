package main

import (
	"bytes"
	"encoding/csv"
	"errors"
	"fmt"
	"io"
	"math"
	"strconv"
	"strings"
	"unicode"
)

// Alias order gives lap-relative channels priority over session totals.
var csvChannels = map[string][]string{
	"distance": {"lapdistance", "distancelap", "lapdist", "distance", "normalizedcarposition", "normalizedlapdistance", "lapdistancepct", "lapdistancepercent", "splineposition"},
	"time":     {"laptime", "currentlaptime", "timelap", "time", "sessiontime", "elapsedtime", "timestamp"},
	"speed":    {"groundspeed", "vehiclespeed", "carspeed", "speed", "gpsspeed", "speedkph", "speedkmh"},
	"brake":    {"brakepedalposition", "brakepedal", "brakepos", "brakeposition", "brakeinput", "brake", "brakes"},
	"throttle": {"throttlepedalposition", "throttlepedal", "throttlepos", "throttleposition", "throttleinput", "throttle", "acceleratorpedal", "accelerator", "gas"},
	"x":        {"x", "worldpositionx", "positionx", "worldx", "posx"},
	"z":        {"z", "worldpositionz", "positionz", "worldz", "posz"},
	"steer":    {"steer", "steering", "steeringangle", "steeringwheelangle"},
	"fuel":     {"fuellevel", "fuel", "fuelremaining"},
	"fl":       {"flc", "coretempfl"}, "fr": {"frc", "coretempfr"}, "rl": {"rlc", "coretemprl"}, "rr": {"rrc", "coretemprr"},
	"grip": {"grip", "surfacegrip"}, "gear": {"gear", "currentgear"}, "rpm": {"rpm", "enginerpm", "enginespeed"},
	"lat": {"latg", "lateralacceleration", "gforcelat"}, "long": {"longg", "longitudinalacceleration", "gforcelong"},
}

type csvChannel struct {
	idx   int
	unit  string
	scale float64
}

func csvKey(s string) string {
	return strings.Map(func(r rune) rune {
		if unicode.IsLetter(r) || unicode.IsDigit(r) || r == '%' {
			return unicode.ToLower(r)
		}
		return -1
	}, s)
}
func csvHeader(fields []string) map[string]csvChannel {
	cols := map[string]csvChannel{}
	for key, aliases := range csvChannels {
		found := false
		for _, alias := range aliases {
			for i, f := range fields {
				hint := ""
				if j := strings.IndexAny(f, "[("); j >= 0 {
					hint = csvKey(f[j:])
					f = f[:j]
				}
				name := csvKey(f)
				suffix, match := strings.CutPrefix(name, alias)
				if !match {
					continue
				}
				switch suffix {
				case "":
				case "m", "km", "mi", "ft", "kmh", "kph", "mph", "ms", "mps", "s", "sec", "seconds", "milliseconds", "%", "pct", "percent", "l":
					hint = suffix
				default:
					continue
				}
				if strings.HasPrefix(alias, "normalized") || alias == "splineposition" {
					hint = "ratio"
				}
				if alias == "lapdistancepct" || alias == "lapdistancepercent" {
					hint = "%"
				}
				cols[key] = csvChannel{i, hint, 1}
				found = true
				break
			}
			if found {
				break
			}
		}
	}
	return cols
}
func csvScale(k, u string, length float64) (float64, error) {
	if u == "" {
		return 1, nil
	}
	switch k {
	case "speed":
		switch u {
		case "kmh", "kph", "kmhr":
			return 1, nil
		case "mph", "mih":
			return 1.609344, nil
		case "ms", "mps":
			return 3.6, nil
		}
	case "distance":
		switch u {
		case "m", "meters", "metres":
			return 1, nil
		case "km":
			return 1000, nil
		case "mi", "miles":
			return 1609.344, nil
		case "ft":
			return .3048, nil
		case "ratio", "fraction", "01":
			return length, nil
		case "%", "pct", "percent":
			return length / 100, nil
		}
	case "time":
		switch u {
		case "s", "sec", "seconds", "second", "mmsssss", "hhmmsssss":
			return 1, nil
		case "ms", "msec", "milliseconds":
			return .001, nil
		}
	case "throttle", "brake", "grip":
		switch u {
		case "%", "pct", "percent", "0100":
			return .01, nil
		case "ratio", "fraction", "01", "1":
			return 1, nil
		}
	case "lat", "long":
		if u == "ms2" || u == "ms²" {
			return 1 / 9.80665, nil
		}
		return 1, nil
	default:
		return 1, nil
	}
	return 0, fmt.Errorf("unsupported %s unit %q", k, u)
}
func csvValue(s string, clock bool) (float64, error) {
	s = strings.TrimSpace(strings.TrimSuffix(strings.TrimSpace(s), "%"))
	s = strings.ReplaceAll(s, ",", ".")
	parts := strings.Split(s, ":")
	if len(parts) > 3 || (!clock && len(parts) > 1) {
		return 0, errors.New("invalid value")
	}
	var n float64
	for i, p := range parts {
		v, err := strconv.ParseFloat(p, 64)
		if err != nil || math.IsNaN(v) || math.IsInf(v, 0) || math.Abs(v) > 1e15 || (i > 0 && (v < 0 || v >= 60)) {
			return 0, errors.New("invalid number")
		}
		n = n*60 + v
	}
	return n, nil
}
func parseCSV(data []byte, length float64) (Lap, error) {
	if len(data) > 32<<20 || length < 20 || length > 200000 || math.IsNaN(length) {
		return nil, errors.New("expected a CSV up to 32 MiB and a track length in metres")
	}
	data = bytes.TrimPrefix(data, []byte("\xef\xbb\xbf"))
	if bytes.IndexByte(data, 0) >= 0 {
		return nil, errors.New("expected plain CSV text")
	}
	var reader *csv.Reader
	var cols map[string]csvChannel
	required := []string{"distance", "time", "speed", "brake", "throttle"}
	// Read a bounded metadata preamble. Many MoTeC exports contain arbitrary
	// numbers of fields in metadata and an unlabelled units row.
	for n := 0; n < 256 && len(data) > 0; n++ {
		row, rest, _ := bytes.Cut(data, []byte("\n"))
		data = rest
		if len(row) > 65536 {
			continue
		}
		for _, sep := range []rune{',', ';', '\t'} {
			if bytes.Count(row, []byte(string(sep))) < 4 {
				continue
			}
			r := csv.NewReader(bytes.NewReader(row))
			r.Comma = sep
			r.TrimLeadingSpace = true
			f, err := r.Read()
			if err != nil || len(f) > 1024 {
				continue
			}
			cs := csvHeader(f)
			ok := true
			for _, key := range required {
				if _, exists := cs[key]; !exists {
					ok = false
					break
				}
			}
			if ok {
				// Bound CSV parser allocation on a malformed single-line export.
				for lines := data; len(lines) > 0; {
					line, remaining, _ := bytes.Cut(lines, []byte("\n"))
					if len(line) > 65536 {
						return nil, errors.New("CSV line exceeds 64 KiB")
					}
					lines = remaining
				}
				cols = cs
				reader = csv.NewReader(bytes.NewReader(data))
				reader.Comma = sep
				reader.TrimLeadingSpace = true
				reader.FieldsPerRecord = -1
				reader.ReuseRecord = true
				break
			}
		}
		if reader != nil {
			break
		}
	}
	if reader == nil {
		return nil, errors.New("missing distance, time, speed, brake or throttle columns")
	}
	var lap Lap
	first := true
	var offset float64
	maxima := map[string]float64{}
	values := map[string]float64{}
	for row := 1; ; row++ {
		record, err := reader.Read()
		if err == io.EOF {
			break
		}
		if err != nil {
			return nil, fmt.Errorf("malformed CSV record %d", row)
		}
		if len(record) > 1024 {
			return nil, errors.New("too many columns")
		}
		if first {
			first = false
			_, err := csvValue(cell(record, cols["time"].idx), true)
			units := err != nil
			if units && csvKey(cell(record, cols["time"].idx)) == "" && csvKey(cell(record, cols["distance"].idx)) == "" {
				return nil, errors.New("missing first time and distance")
			}
			for k, c := range cols {
				s := cell(record, c.idx)
				if units && csvKey(s) != "" {
					c.unit = csvKey(s)
				}
				if !units && strings.HasSuffix(strings.TrimSpace(s), "%") {
					c.unit = "%"
				}
				c.scale, err = csvScale(k, c.unit, length)
				if err != nil {
					return nil, err
				}
				cols[k] = c
			}
			if units {
				continue
			}
		}
		for k, c := range cols {
			raw := cell(record, c.idx)
			v, err := csvValue(raw, k == "time")
			if err != nil {
				return nil, fmt.Errorf("invalid %s at data record %d", k, row)
			}
			values[k] = v * c.scale
			maxima[k] = math.Max(maxima[k], values[k])
		}
		if len(lap) == 0 && values["time"] > 2 {
			offset = values["time"]
		}
		p := Sample{D: values["distance"], T: values["time"] - offset, V: values["speed"], B: values["brake"], G: values["throttle"]}
		p.X, p.Z, p.Steer, p.Fuel, p.Grip = values["x"], values["z"], values["steer"], values["fuel"], values["grip"]
		p.Core = [4]float64{values["fl"], values["fr"], values["rl"], values["rr"]}
		p.Gear, p.RPM, p.LatG, p.LongG = int(values["gear"]), int(values["rpm"]), values["lat"], values["long"]
		if p.D > length && p.D-length <= .01 {
			p.D = length
		}
		if len(lap) > 0 {
			last := lap[len(lap)-1]
			if p.T < last.T || p.D < last.D {
				return nil, errors.New("select one lap with increasing distance and time")
			}
			if p.D == last.D {
				lap[len(lap)-1] = p
				continue
			}
		}
		if len(lap) >= 120000 {
			return nil, errors.New("too many samples")
		}
		lap = append(lap, p)
	}
	for i := range lap {
		if cols["brake"].unit == "" && maxima["brake"] > 1 {
			lap[i].B /= 100
		}
		if cols["throttle"].unit == "" && maxima["throttle"] > 1 {
			lap[i].G /= 100
		}
	}
	if !validExport("csv", length, lap) {
		return nil, errors.New("expected one full timed lap matching this track length with valid speeds and pedals")
	}
	return lap, nil
}
func cell(record []string, idx int) string {
	if idx >= len(record) {
		return ""
	}
	return record[idx]
}
