package main

import (
	"encoding/binary"
	"fmt"
	"time"
)

// ICCProfile holds parsed ICC profile header data
type ICCProfile struct {
	ProfileSize      uint32 `json:"profile_size"`
	PreferredCMM     string `json:"preferred_cmm_type"`
	ProfileVersion   string `json:"profile_version"`
	DeviceClass      string `json:"profile_device_class"`
	ColorSpace       string `json:"color_space"`
	ConnectionSpace  string `json:"connection_space"`
	ProfileDate      string `json:"profile_date"`
	ICCSignature     string `json:"icc_signature"`
	PrimaryPlatform  string `json:"primary_platform"`
	DeviceManufacturer string `json:"device_manufacturer"`
	DeviceModel      string `json:"device_model"`
	RenderingIntent  string `json:"rendering_intent"`
	ProfileCreator   string `json:"profile_creator"`

	// Parsed from tag table
	Description string `json:"description,omitempty"`
	Copyright   string `json:"copyright,omitempty"`
}

func ParseICCProfile(data []byte) *ICCProfile {
	if len(data) < 128 {
		return nil
	}

	icc := &ICCProfile{}

	icc.ProfileSize = binary.BigEndian.Uint32(data[0:4])
	icc.PreferredCMM = cleanTag(data[4:8])
	icc.ProfileVersion = parseICCVersion(data[8:12])
	icc.DeviceClass = decodeDeviceClass(data[12:16])
	icc.ColorSpace = cleanTag(data[16:20])
	icc.ConnectionSpace = cleanTag(data[20:24])
	icc.ProfileDate = parseICCDate(data[24:36])
	icc.ICCSignature = cleanTag(data[36:40])
	icc.PrimaryPlatform = decodePlatform(data[40:44])
	// bytes 44-47: profile flags
	icc.DeviceManufacturer = decodeMfr(data[48:52])
	icc.DeviceModel = cleanTag(data[52:56])
	// bytes 56-63: device attributes
	icc.RenderingIntent = decodeRenderingIntent(binary.BigEndian.Uint32(data[64:68]))
	// bytes 68-79: PCS illuminant (XYZ)
	icc.ProfileCreator = decodeMfr(data[80:84])

	// Parse tag table for description and copyright
	if len(data) >= 132 {
		tagCount := binary.BigEndian.Uint32(data[128:132])
		parseICCTags(data, tagCount, icc)
	}

	return icc
}

func parseICCVersion(data []byte) string {
	major := data[0]
	minor := (data[1] >> 4) & 0x0F
	bugfix := data[1] & 0x0F
	if bugfix > 0 {
		return fmt.Sprintf("%d.%d.%d", major, minor, bugfix)
	}
	return fmt.Sprintf("%d.%d.0", major, minor)
}

func parseICCDate(data []byte) string {
	if len(data) < 12 {
		return ""
	}
	year := binary.BigEndian.Uint16(data[0:2])
	month := binary.BigEndian.Uint16(data[2:4])
	day := binary.BigEndian.Uint16(data[4:6])
	hour := binary.BigEndian.Uint16(data[6:8])
	minute := binary.BigEndian.Uint16(data[8:10])
	second := binary.BigEndian.Uint16(data[10:12])

	if year == 0 && month == 0 {
		return ""
	}

	t := time.Date(int(year), time.Month(month), int(day), int(hour), int(minute), int(second), 0, time.UTC)
	return t.Format(time.RFC3339)
}

func decodeDeviceClass(data []byte) string {
	tag := cleanTag(data)
	switch tag {
	case "scnr":
		return "Input Device profile"
	case "mntr":
		return "Display Device profile"
	case "prtr":
		return "Output Device profile"
	case "link":
		return "DeviceLink profile"
	case "spac":
		return "ColorSpace profile"
	case "abst":
		return "Abstract profile"
	case "nmcl":
		return "NamedColor profile"
	default:
		return tag
	}
}

func decodePlatform(data []byte) string {
	tag := cleanTag(data)
	switch tag {
	case "APPL":
		return "Apple"
	case "MSFT":
		return "Microsoft"
	case "SGI ":
		return "Silicon Graphics"
	case "SUNW":
		return "Sun Microsystems"
	default:
		if tag == "\x00\x00\x00\x00" || tag == "" {
			return "Unspecified"
		}
		return tag
	}
}

func decodeMfr(data []byte) string {
	tag := cleanTag(data)
	switch tag {
	case "APPL":
		return "Apple"
	case "MSFT":
		return "Microsoft"
	case "ADBE":
		return "Adobe"
	case "":
		return ""
	default:
		return tag
	}
}

func decodeRenderingIntent(v uint32) string {
	switch v {
	case 0:
		return "Perceptual"
	case 1:
		return "Media-relative colorimetric"
	case 2:
		return "Saturation"
	case 3:
		return "ICC-absolute colorimetric"
	default:
		return fmt.Sprintf("Unknown (%d)", v)
	}
}

func cleanTag(data []byte) string {
	s := string(data)
	// trim null bytes and spaces
	result := make([]byte, 0, len(s))
	for i := 0; i < len(s); i++ {
		if s[i] != 0 {
			result = append(result, s[i])
		}
	}
	return string(result)
}

func parseICCTags(data []byte, tagCount uint32, icc *ICCProfile) {
	offset := uint32(132)
	for i := uint32(0); i < tagCount; i++ {
		tagStart := offset + i*12
		if tagStart+12 > uint32(len(data)) {
			break
		}
		sig := string(data[tagStart : tagStart+4])
		tagOffset := binary.BigEndian.Uint32(data[tagStart+4 : tagStart+8])
		tagSize := binary.BigEndian.Uint32(data[tagStart+8 : tagStart+12])

		if tagOffset+tagSize > uint32(len(data)) {
			continue
		}

		tagData := data[tagOffset : tagOffset+tagSize]

		switch sig {
		case "desc":
			icc.Description = parseICCTextTag(tagData)
		case "cprt":
			icc.Copyright = parseICCTextTag(tagData)
		}
	}
}

func parseICCTextTag(data []byte) string {
	if len(data) < 8 {
		return ""
	}
	typeSig := string(data[0:4])

	switch typeSig {
	case "desc":
		// profileDescriptionType
		if len(data) < 12 {
			return ""
		}
		strLen := binary.BigEndian.Uint32(data[8:12])
		if 12+strLen > uint32(len(data)) {
			strLen = uint32(len(data)) - 12
		}
		s := data[12 : 12+strLen]
		// trim null terminator
		if len(s) > 0 && s[len(s)-1] == 0 {
			s = s[:len(s)-1]
		}
		return string(s)
	case "text":
		// textType
		if len(data) <= 8 {
			return ""
		}
		s := data[8:]
		if len(s) > 0 && s[len(s)-1] == 0 {
			s = s[:len(s)-1]
		}
		return string(s)
	case "mluc":
		// multiLocalizedUnicodeType
		return parseMLUC(data)
	default:
		return ""
	}
}

func parseMLUC(data []byte) string {
	if len(data) < 16 {
		return ""
	}
	recordCount := binary.BigEndian.Uint32(data[8:12])
	// recordSize := binary.BigEndian.Uint32(data[12:16])

	// Try to find English, fall back to first record
	bestOffset := uint32(0)
	bestLen := uint32(0)

	for i := uint32(0); i < recordCount; i++ {
		recStart := 16 + i*12
		if recStart+12 > uint32(len(data)) {
			break
		}
		lang := string(data[recStart : recStart+2])
		// country := string(data[recStart+2 : recStart+4])
		strLen := binary.BigEndian.Uint32(data[recStart+4 : recStart+8])
		strOffset := binary.BigEndian.Uint32(data[recStart+8 : recStart+12])

		if lang == "en" || bestOffset == 0 {
			bestOffset = strOffset
			bestLen = strLen
			if lang == "en" {
				break
			}
		}
	}

	if bestOffset == 0 || bestOffset+bestLen > uint32(len(data)) {
		return ""
	}

	// UTF-16BE to string
	raw := data[bestOffset : bestOffset+bestLen]
	return utf16BEToString(raw)
}

func utf16BEToString(data []byte) string {
	runes := make([]rune, 0, len(data)/2)
	for i := 0; i+1 < len(data); i += 2 {
		r := rune(binary.BigEndian.Uint16(data[i : i+2]))
		if r == 0 {
			continue
		}
		runes = append(runes, r)
	}
	return string(runes)
}
