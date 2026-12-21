package tts

import (
	"bytes"
	"context"
	"crypto/rand"
	"encoding/binary"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"math/bits"
	"net/http"
	"net/url"
	"strings"
	"sync"
	"time"

	"github.com/google/uuid"
	"github.com/gorilla/websocket"
)

const (
	edgeTrustedToken = "6A5AA1D4EAFF4E9FB37E23D68491D6F4"
	edgeWSSBase      = "wss://speech.platform.bing.com/consumer/speech/synthesize/readaloud/edge/v1"
	edgeVoiceListURL = "https://speech.platform.bing.com/consumer/speech/synthesize/readaloud/voices/list?trustedclienttoken=" + edgeTrustedToken
	winEpochOffset   = 11644473600.0
)

var (
	skewMu  sync.RWMutex
	skewSec float64
)

// --- Exact Edge-TTS v2 Sec-MS-GEC (CS64 + modified SHA-256) ---

var (
	sha256Initial = [8]uint32{
		0x6A09E667, 0xBB67AE85, 0x3C6EF372, 0xA54FF53A,
		0x510E527F, 0x9B05688C, 0x1F83D9AB, 0x5BE0CD19,
	}
	sha256State = [8]uint32{
		0xFD9FBEA2, 0x91243CE7, 0xBE499094, 0xCD2E1E0A,
		0x6C006F49, 0x04BD35AB, 0xFEB0A7E4, 0x03EFFBD2,
	}
	sha256Schedule = [14]uint32{
		0xEB24BF9E, 0x1558691F, 0xA0C09EE2, 0x0CFA32BA,
		0xA622EE8C, 0xD1DD9491, 0xC0DD25A0, 0xF9E70AB6,
		0xF0C31573, 0x7058CE4E, 0x7188E606, 0x00E5AB33,
		0xD258B060, 0x72766564,
	}
	sha256RoundConstants = [64]uint32{
		0x428A2F98, 0x71374491, 0xB5C0FBCF, 0xE9B5DBA5, 0x3956C25B, 0x59F111F1, 0x923F82A4, 0xAB1C5ED5,
		0xD807AA98, 0x12835B01, 0x243185BE, 0x550C7DC3, 0x72BE5D74, 0x80DEB1FE, 0x9BDC06A7, 0xC19BF174,
		0xE49B69C1, 0xEFBE4786, 0x0FC19DC6, 0x240CA1CC, 0x2DE92C6F, 0x4A7484AA, 0x5CB0A9DC, 0x76F988DA,
		0x983E5152, 0xA831C66D, 0xB00327C8, 0xBF597FC7, 0xC6E00BF3, 0xD5A79147, 0x06CA6351, 0x14292967,
		0x27B70A85, 0x2E1B2138, 0x4D2C6DFC, 0x53380D13, 0x650A7354, 0x766A0ABB, 0x81C2C92E, 0x92722C85,
		0xA2BFE8A1, 0xA81A664B, 0xC24B8B70, 0xC76C51A3, 0xD192E819, 0xD6990624, 0xF40E3585, 0x106AA070,
		0x19A4C116, 0x1E376C08, 0x2748774C, 0x34B0BCB5, 0x391C0CB3, 0x4ED8AA4A, 0x5B9CCA4F, 0x682E6FF3,
		0x748F82EE, 0x78A5636F, 0x84C87814, 0x8CC70208, 0x90BEFFFA, 0xA4506CEB, 0xBEF9A3F7, 0xC67178F2,
	}
	cs64Coefficients = [14][2]uint32{
		{0xE82E91B1, 0xB32700D0}, {0x44DE24C6, 0x88DFF51D},
		{0x3BEB65BC, 0x29514038}, {0xC89C5933, 0xB328CBDF},
		{0x8D1EC211, 0xD405B4D5}, {0x314EF5D5, 0x26E55F3C},
		{0xE92491B1, 0x607801C6}, {0xF0A5B9D5, 0x82B2C1FB},
		{0x06064CF3, 0xFA51A3DA}, {0xDA79FA60, 0x207CC464},
		{0xBED20560, 0x3C3C74F3}, {0x89F9C9F8, 0xD2D14B61},
		{0x35FA38C6, 0xBB04A2C1}, {0xCB49E3C6, 0xC5626167},
	}
)

const (
	sha256Adjustment       uint32 = 0xC9DC06A7
	sha256Sigma0Adjustment uint32 = 0x059C0B80
	sha256Sigma1Adjustment uint32 = 0x000B92C0
	cs64Factor             uint32 = 0x82893933
	cs64Adjustment0        uint32 = 0xF2F90B1A
	cs64Adjustment1        uint32 = 0x0B1A0000
)

func rol16(v uint32) uint32 {
	return (v << 16) | (v >> 16)
}

func sigma0(v uint32) uint32 {
	return bits.RotateLeft32(v, -7) ^ bits.RotateLeft32(v, -18) ^ (v >> 3)
}

func sigma1(v uint32) uint32 {
	return bits.RotateLeft32(v, -17) ^ bits.RotateLeft32(v, -19) ^ (v >> 10)
}

func sha256Rounds(state [8]uint32, words *[64]uint32, firstRound int) [8]uint32 {
	a, b, c, d, e, f, g, h := state[0], state[1], state[2], state[3], state[4], state[5], state[6], state[7]
	consts := sha256RoundConstants
	if firstRound == 14 {
		consts[14] = sha256Adjustment
	}
	for i := firstRound; i < 64; i++ {
		s1 := bits.RotateLeft32(e, -6) ^ bits.RotateLeft32(e, -11) ^ bits.RotateLeft32(e, -25)
		ch := g ^ (e & (f ^ g))
		t1 := h + s1 + ch + consts[i] + words[i]
		s0 := bits.RotateLeft32(a, -2) ^ bits.RotateLeft32(a, -13) ^ bits.RotateLeft32(a, -22)
		maj := (a & b) | (c & (a | b))
		t2 := s0 + maj
		h = g
		g = f
		f = e
		e = d + t1
		d = c
		c = b
		b = a
		a = t1 + t2
	}
	return [8]uint32{a, b, c, d, e, f, g, h}
}

func expandSHA256Schedule(words *[64]uint32, firstWord int) {
	for i := firstWord; i < 64; i++ {
		words[i] = sigma1(words[i-2]) + words[i-7] + sigma0(words[i-15]) + words[i-16]
	}
}

func sha256TokenInit(prefix []byte) [8]uint32 {
	var words [64]uint32
	words[14] = uint32(prefix[0])<<16 | uint32(prefix[1])<<8 | uint32(prefix[2])
	words[15] = binary.BigEndian.Uint32(prefix[3:7])

	for i := 16; i < 30; i++ {
		v := sha256Schedule[i-16]
		if i-2 >= 14 {
			if i == 16 {
				v += sigma1(words[i-2]) ^ sha256Sigma1Adjustment
			} else {
				v += sigma1(words[i-2])
			}
		}
		if i-7 >= 14 {
			v += words[i-7]
		}
		if i-15 >= 14 {
			if i == 29 {
				v += sigma0(words[i-15]) ^ sha256Sigma0Adjustment
			} else {
				v += sigma0(words[i-15])
			}
		}
		words[i] = v
	}
	words[30] = sigma1(words[28]) + words[23] + sigma0(words[15]) + words[14] + sha256Adjustment - sha256RoundConstants[14]
	expandSHA256Schedule(&words, 31)
	working := sha256Rounds(sha256State, &words, 14)
	var out [8]uint32
	for i := range 8 {
		out[i] = sha256Initial[i] + working[i]
	}
	return out
}

func tokenSHA256Digest(data []byte) [32]byte {
	length := uint64(57 + len(data))
	padZeroCount := int((55 - int64(length)) % 64)
	if padZeroCount < 0 {
		padZeroCount += 64
	}
	padded := make([]byte, 0, len(data)-7+1+padZeroCount+8)
	padded = append(padded, data[7:]...)
	padded = append(padded, 0x80)
	padded = append(padded, make([]byte, padZeroCount)...)
	var lenBuf [8]byte
	binary.BigEndian.PutUint64(lenBuf[:], length*8)
	padded = append(padded, lenBuf[:]...)

	state := sha256TokenInit(data[:7])
	for off := 0; off < len(padded); off += 64 {
		var words [64]uint32
		for i := range 16 {
			words[i] = binary.BigEndian.Uint32(padded[off+i*4 : off+(i+1)*4])
		}
		expandSHA256Schedule(&words, 16)
		working := sha256Rounds(state, &words, 0)
		for i := range 8 {
			state[i] += working[i]
		}
	}
	var digest [32]byte
	for i := range 8 {
		binary.BigEndian.PutUint32(digest[i*4:(i+1)*4], state[i])
	}
	return digest
}

func wordsLE4Even(data []byte) []uint32 {
	pad := (4 - (len(data) % 4)) % 4
	buf := make([]byte, len(data)+pad)
	copy(buf, data)
	count := len(buf) / 4
	words := make([]uint32, count)
	for i := range count {
		words[i] = binary.LittleEndian.Uint32(buf[i*4 : (i+1)*4])
	}
	if len(words)%2 != 0 {
		words = append(words, 0)
	}
	return words
}

func cs64Digest(data []byte, digest [32]byte) (uint32, uint32) {
	keyA := binary.LittleEndian.Uint32(digest[0:4]) | 1
	keyB := binary.LittleEndian.Uint32(digest[4:8]) | 1
	factors := [2]uint32{keyA * cs64Factor, keyB * cs64Factor}

	terms := make([]uint32, 0, 32)
	offsets := make([]uint32, 0, 32)
	for i, c := range cs64Coefficients {
		terms = append(terms, c[0]*factors[i%2])
		offsets = append(offsets, c[1])
	}

	prefixed := make([]byte, 1+len(data))
	copy(prefixed[1:], data)
	for i, w := range wordsLE4Even(prefixed) {
		var term, offset uint32
		if i%2 == 0 {
			term = w * keyA
			offset = rol16(w) * 0xEF0569FB
		} else {
			term = w * keyB
			offset = rol16(w) * 0xC31713DB
		}
		if i == 0 {
			term += cs64Adjustment0 * factors[0]
			offset += cs64Adjustment1
		}
		terms = append(terms, term)
		offsets = append(offsets, offset)
	}

	var swapAcc, swapLast, state, acc uint32
	for i := 0; i < len(terms); i += 2 {
		x, y := terms[i], terms[i+1]
		t := rol16(offsets[i] + x)
		q := t * 0x76F50F34
		swapAcc += rol16(q)*0xC3EFEA97 + q
		t = rol16(offsets[i+1] + y)
		q = t * 0x1881CE3C
		swapLast = rol16(q)*0x35BD1EC9 + q
		swapAcc += swapLast

		state = state*keyA + x
		state = rol16(state) * 0xCF98B111
		state = rol16(state) * 0x87085B9F
		state = rol16(state) * 0x12CEB96D
		state = rol16(state) * 0x257E1D83
		acc += state
		t = state*keyB + y
		t = rol16(t) * 0xA27416F5
		t = rol16(t) * 0xD38396FF
		state = rol16(rol16(t)*0x7C932B89) * 0xBFA49F69
		acc += state
	}
	return swapLast ^ state, swapAcc ^ acc
}

// GenerateSecMSGECV2 computes the exact v2 Sec-MS-GEC token ("<16 hex>-<64 hex>").
func GenerateSecMSGECV2(nowUnix float64) string {
	skewMu.RLock()
	adj := skewSec
	skewMu.RUnlock()

	ticks := nowUnix + adj + winEpochOffset
	ticks -= float64(int64(ticks) % 300)
	winTicks := int64(ticks) * 10_000_000
	data := []byte(fmt.Sprintf("%d%s", winTicks, edgeTrustedToken))

	digest := tokenSHA256Digest(data)
	w0, w1 := cs64Digest(data, digest)
	var csBuf [8]byte
	binary.LittleEndian.PutUint32(csBuf[0:4], w0)
	binary.LittleEndian.PutUint32(csBuf[4:8], w1)
	return strings.ToUpper(hex.EncodeToString(csBuf[:])) + "-" + strings.ToUpper(hex.EncodeToString(digest[:]))
}

func randomHex(nBytes int) string {
	b := make([]byte, nBytes)
	_, _ = rand.Read(b)
	return strings.ToUpper(hex.EncodeToString(b))
}

type edgeMetadataPayload struct {
	Metadata []struct {
		Type string `json:"Type"`
		Data struct {
			Offset   int64 `json:"Offset"`
			Duration int64 `json:"Duration"`
			Text     struct {
				Text string `json:"Text"`
			} `json:"text"`
		} `json:"Data"`
	} `json:"Metadata"`
}

// FetchEdgeVoices queries Microsoft's live free Edge voice catalog and returns structured VoiceOptions.
func FetchEdgeVoices(ctx context.Context, proxyURL string) ([]VoiceOption, error) {
	chromiumVer := "143.0.3650.75"
	major := "143"
	u := fmt.Sprintf("%s&Sec-MS-GEC=%s&Sec-MS-GEC-Version=2-%s",
		edgeVoiceListURL, GenerateSecMSGECV2(float64(time.Now().Unix())), chromiumVer)

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, u, nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("Authority", "speech.platform.bing.com")
	req.Header.Set("User-Agent", fmt.Sprintf("Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/%s.0.0.0 Safari/537.36 Edg/%s.0.0.0", major, major))
	req.Header.Set("Accept", "*/*")
	req.Header.Set("Cookie", "muid="+randomHex(16)+";")

	tr := &http.Transport{}
	if p := strings.TrimSpace(proxyURL); p != "" {
		if pu, pErr := url.Parse(p); pErr == nil {
			tr.Proxy = http.ProxyURL(pu)
		}
	}
	client := &http.Client{Timeout: 15 * time.Second, Transport: tr}
	resp, err := client.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("fetch voices HTTP %d", resp.StatusCode)
	}

	var raw []struct {
		ShortName string `json:"ShortName"`
		Gender    string `json:"Gender"`
		Locale    string `json:"Locale"`
		VoiceTag  struct {
			VoicePersonalities []string `json:"VoicePersonalities"`
			ContentCategories  []string `json:"ContentCategories"`
		} `json:"VoiceTag"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&raw); err != nil {
		return nil, err
	}

	presets := make(map[string]VoiceOption)
	for _, p := range DefaultVoices() {
		presets[p.ID] = p
	}

	out := make([]VoiceOption, 0, len(raw))
	for _, r := range raw {
		loc := r.Locale
		if !strings.HasPrefix(loc, "zh-") && !strings.HasPrefix(loc, "en-") && !strings.HasPrefix(loc, "ja-") && !strings.HasPrefix(loc, "ko-") {
			continue
		}
		if preset, ok := presets[r.ShortName]; ok {
			out = append(out, preset)
			continue
		}
		styleTag := strings.Join(r.VoiceTag.VoicePersonalities, " / ")
		if styleTag == "" {
			styleTag = strings.Join(r.VoiceTag.ContentCategories, " / ")
		}
		out = append(out, VoiceOption{
			ID:       r.ShortName,
			Name:     friendlyEdgeVoiceLabel(r.ShortName, loc, r.Gender, styleTag),
			Language: loc,
			Gender:   r.Gender,
			Style:    styleTag,
			Provider: "edge",
		})
	}
	return out, nil
}

func friendlyEdgeVoiceLabel(shortName, locale, gender, style string) string {
	g := "女"
	if strings.EqualFold(gender, "Male") {
		g = "男"
	}
	short := strings.TrimSuffix(shortName, "Neural")
	parts := strings.Split(short, "-")
	charName := parts[len(parts)-1]
	if style != "" {
		return fmt.Sprintf("%s (%s · %s)", charName, locale, g)
	}
	return fmt.Sprintf("%s (%s · %s)", charName, locale, g)
}

func synthesizeEdgeNative(ctx context.Context, text string, opts SynthesizeOptions) ([]byte, []SubtitleCue, error) {
	chromiumVer := strings.TrimSpace(opts.EdgeChromiumVersion)
	if chromiumVer == "" {
		chromiumVer = "143.0.3650.75"
	}
	audio, cues, respDate, err := dialAndStreamEdge(ctx, text, opts, chromiumVer)
	if err != nil && respDate != "" {
		if serverTime, parseErr := http.ParseTime(respDate); parseErr == nil {
			skewMu.Lock()
			skewSec = float64(serverTime.Unix() - time.Now().Unix())
			skewMu.Unlock()
			audio, cues, _, err = dialAndStreamEdge(ctx, text, opts, chromiumVer)
		}
	}
	return audio, cues, err
}

func dialAndStreamEdge(ctx context.Context, text string, opts SynthesizeOptions, chromiumVer string) ([]byte, []SubtitleCue, string, error) {
	major := strings.SplitN(chromiumVer, ".", 2)[0]
	connID := strings.ReplaceAll(uuid.NewString(), "-", "")
	secGEC := GenerateSecMSGECV2(float64(time.Now().Unix()))
	secGECVer := fmt.Sprintf("2-%s", chromiumVer)

	wsURL := fmt.Sprintf("%s?TrustedClientToken=%s&Sec-MS-GEC=%s&Sec-MS-GEC-Version=%s&ConnectionId=%s",
		edgeWSSBase, edgeTrustedToken, secGEC, secGECVer, connID)

	headers := http.Header{}
	headers.Set("Pragma", "no-cache")
	headers.Set("Cache-Control", "no-cache")
	headers.Set("Origin", "chrome-extension://jdiccldimpdaibmpdkjnbmckianbfold")
	headers.Set("Accept-Encoding", "gzip, deflate, br, zstd")
	headers.Set("Accept-Language", "en-US,en;q=0.9")
	headers.Set("User-Agent", fmt.Sprintf("Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/%s.0.0.0 Safari/537.36 Edg/%s.0.0.0", major, major))
	headers.Set("Cookie", "muid="+randomHex(16)+";")

	dialer := websocket.Dialer{
		HandshakeTimeout: 15 * time.Second,
	}
	if p := strings.TrimSpace(opts.ProxyURL); p != "" {
		if pu, err := url.Parse(p); err == nil {
			dialer.Proxy = http.ProxyURL(pu)
		}
	}

	conn, resp, err := dialer.DialContext(ctx, wsURL, headers)
	if err != nil {
		dateHdr := ""
		statusStr := ""
		if resp != nil {
			dateHdr = resp.Header.Get("Date")
			statusStr = fmt.Sprintf(" (HTTP %d)", resp.StatusCode)
		}
		return nil, nil, dateHdr, fmt.Errorf("Edge-TTS 握手失败%s: %w", statusStr, err)
	}
	defer conn.Close()

	ts := time.Now().UTC().Format("Mon Jan 02 2006 15:04:05 GMT+0000 (Coordinated Universal Time)")
	configMsg := fmt.Sprintf("X-Timestamp:%s\r\nContent-Type:application/json; charset=utf-8\r\nPath:speech.config\r\n\r\n{\"context\":{\"synthesis\":{\"audio\":{\"metadataoptions\":{\"sentenceBoundaryEnabled\":\"false\",\"wordBoundaryEnabled\":\"true\"},\"outputFormat\":\"audio-24khz-48kbitrate-mono-mp3\"}}}}", ts)
	if err := conn.WriteMessage(websocket.TextMessage, []byte(configMsg)); err != nil {
		return nil, nil, "", err
	}

	voice := strings.TrimSpace(opts.Voice)
	if voice == "" {
		voice = "zh-CN-XiaoxiaoNeural"
	}
	rate := strings.TrimSpace(opts.Rate)
	if rate == "" {
		rate = "+0%"
	}
	pitch := strings.TrimSpace(opts.Pitch)
	if pitch == "" {
		pitch = "+0Hz"
	}

	reqID := strings.ReplaceAll(uuid.NewString(), "-", "")
	escaped := escapeXML(text)
	ssml := fmt.Sprintf("<speak version='1.0' xmlns='http://www.w3.org/2001/10/synthesis' xml:lang='en-US'><voice name='%s'><prosody pitch='%s' rate='%s' volume='+0%%'>%s</prosody></voice></speak>",
		voice, pitch, rate, escaped)
	ssmlMsg := fmt.Sprintf("X-RequestId:%s\r\nContent-Type:application/ssml+xml\r\nX-Timestamp:%sZ\r\nPath:ssml\r\n\r\n%s", reqID, ts, ssml)
	if err := conn.WriteMessage(websocket.TextMessage, []byte(ssmlMsg)); err != nil {
		return nil, nil, "", err
	}

	var audioBuf bytes.Buffer
	var rawWords []SubtitleCue

	_ = conn.SetReadDeadline(time.Now().Add(45 * time.Second))
	for {
		msgType, data, err := conn.ReadMessage()
		if err != nil {
			if audioBuf.Len() > 0 {
				break
			}
			return nil, nil, "", fmt.Errorf("Edge-TTS 读取流失败: %w", err)
		}
		if msgType == websocket.BinaryMessage {
			if len(data) < 2 {
				continue
			}
			hdrLen := int(binary.BigEndian.Uint16(data[:2]))
			if 2+hdrLen < len(data) {
				hdr := string(data[2 : 2+hdrLen])
				if strings.Contains(hdr, "Path:audio") {
					audioBuf.Write(data[2+hdrLen:])
				}
			}
		} else if msgType == websocket.TextMessage {
			s := string(data)
			if strings.Contains(s, "Path:turn.end") {
				break
			}
			if strings.Contains(s, "Path:audio.metadata") {
				if idx := strings.Index(s, "\r\n\r\n"); idx != -1 {
					var meta edgeMetadataPayload
					if json.Unmarshal([]byte(s[idx+4:]), &meta) == nil {
						for _, m := range meta.Metadata {
							if m.Type == "WordBoundary" || m.Type == "SentenceBoundary" {
								start := float64(m.Data.Offset) / 10_000_000.0
								end := float64(m.Data.Offset+m.Data.Duration) / 10_000_000.0
								if word := strings.TrimSpace(m.Data.Text.Text); word != "" {
									rawWords = append(rawWords, SubtitleCue{
										StartSec: start,
										EndSec:   end,
										Text:     word,
									})
								}
							}
						}
					}
				}
			}
		}
	}

	if audioBuf.Len() == 0 {
		return nil, nil, "", errors.New("Edge-TTS 未返回音频数据")
	}
	return audioBuf.Bytes(), mergeWordBoundaries(rawWords), "", nil
}

func mergeWordBoundaries(words []SubtitleCue) []SubtitleCue {
	if len(words) == 0 {
		return nil
	}
	var out []SubtitleCue
	var curText strings.Builder
	curStart := words[0].StartSec
	curEnd := words[0].EndSec

	flush := func() {
		t := strings.TrimSpace(curText.String())
		curText.Reset()
		if t != "" {
			out = append(out, SubtitleCue{StartSec: curStart, EndSec: curEnd, Text: t})
		}
	}

	for i, w := range words {
		if curText.Len() == 0 {
			curStart = w.StartSec
		}
		gap := w.StartSec - curEnd
		if curText.Len() > 0 && (gap > 0.35 || len([]rune(curText.String())) >= 13) {
			flush()
			curStart = w.StartSec
		}
		if curText.Len() > 0 && isASCIIWord(w.Text) {
			curText.WriteByte(' ')
		}
		curText.WriteString(w.Text)
		curEnd = w.EndSec
		if i == len(words)-1 {
			flush()
		}
	}
	return out
}

func isASCIIWord(s string) bool {
	if s == "" {
		return false
	}
	r := s[0]
	return (r >= 'a' && r <= 'z') || (r >= 'A' && r <= 'Z') || (r >= '0' && r <= '9')
}

func escapeXML(s string) string {
	r := strings.NewReplacer(
		"&", "&amp;",
		"<", "&lt;",
		">", "&gt;",
		"\"", "&quot;",
		"'", "&apos;",
	)
	return r.Replace(s)
}
