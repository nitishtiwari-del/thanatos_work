# Starting code: upstream pquerna/otp at the task's base_commit. Only that commit is fetched, so later upstream
# history never reaches the agent. JDK 17 and Maven 3.9 come from the pinned base image. The original library is
# also installed as /opt/otp-reference/otp-reference, a static binary built with Go 1.27.1 (instruction section 7);
# no Go toolchain and no Go source besides the repository itself is in the image.
FROM maven:3.9.11-eclipse-temurin-17@sha256:e4a7ace3dc0d645ed97f8d9ad0b0d3f0b14fa8d150138f27f116d7105a639b82 AS source
ARG REPO=https://github.com/pquerna/otp.git
ARG COMMIT=617f8d5f3f518bae0f5c3ec14a17ca19f2a6f870
RUN set -eux; \
    apt-get update; \
    apt-get install -y --no-install-recommends git ca-certificates; \
    rm -rf /var/lib/apt/lists/*; \
    git init -q /src; \
    git -C /src fetch -q --depth 1 "$REPO" "$COMMIT"; \
    git -C /src checkout -q --detach FETCH_HEAD; \
    test "$(git -C /src rev-parse HEAD)" = "$COMMIT"; \
    test -z "$(git -C /src status --porcelain)"

# Offline Maven repository: ZXing core 3.5.3, JUnit Jupiter 5.10.2, java-otp 0.4.0, maven-surefire-plugin 3.2.5,
# the default lifecycle plugins and the JUnit console launcher 1.10.2, resolved by building a throwaway project
# with the same build setup (Java 17).
FROM maven:3.9.11-eclipse-temurin-17@sha256:e4a7ace3dc0d645ed97f8d9ad0b0d3f0b14fa8d150138f27f116d7105a639b82 AS cache
RUN set -eux; \
    printf '<settings><localRepository>/opt/m2/repository</localRepository></settings>\n' > /usr/share/maven/conf/settings.xml; \
    mkdir -p /skel/src/main/java/x /skel/src/test/java/x; \
    printf '%s\n' '<?xml version="1.0" encoding="UTF-8"?>' \
      '<project xmlns="http://maven.apache.org/POM/4.0.0" xmlns:xsi="http://www.w3.org/2001/XMLSchema-instance" xsi:schemaLocation="http://maven.apache.org/POM/4.0.0 http://maven.apache.org/xsd/maven-4.0.0.xsd">' \
      '<modelVersion>4.0.0</modelVersion><groupId>offline.cache</groupId><artifactId>skeleton</artifactId><version>1.0-SNAPSHOT</version><packaging>jar</packaging>' \
      '<properties><maven.compiler.release>17</maven.compiler.release><project.build.sourceEncoding>UTF-8</project.build.sourceEncoding></properties>' \
      '<dependencies>' \
      '<dependency><groupId>com.google.zxing</groupId><artifactId>core</artifactId><version>3.5.3</version></dependency>' \
      '<dependency><groupId>org.junit.jupiter</groupId><artifactId>junit-jupiter</artifactId><version>5.10.2</version><scope>test</scope></dependency>' \
      '<dependency><groupId>com.eatthepath</groupId><artifactId>java-otp</artifactId><version>0.4.0</version><scope>test</scope></dependency>' \
      '</dependencies>' \
      '<build><plugins><plugin><groupId>org.apache.maven.plugins</groupId><artifactId>maven-surefire-plugin</artifactId><version>3.2.5</version></plugin></plugins></build>' \
      '</project>' > /skel/pom.xml; \
    printf 'package x;\n\npublic final class A {\n    public static int one() {\n        return com.google.zxing.BarcodeFormat.QR_CODE.ordinal() >= 0 ? 1 : 0;\n    }\n}\n' > /skel/src/main/java/x/A.java; \
    printf 'package x;\n\nimport static org.junit.jupiter.api.Assertions.assertEquals;\n\nimport org.junit.jupiter.api.Test;\n\nclass ATest {\n    @Test\n    void one() {\n        assertEquals(1, A.one());\n    }\n}\n' > /skel/src/test/java/x/ATest.java; \
    cd /skel; \
    mvn -B -q clean install; \
    mvn -B -q dependency:get -Dartifact=org.junit.platform:junit-platform-console-standalone:1.10.2; \
    rm -rf /skel /opt/m2/repository/offline

# The runnable reference: the original library at the same commit behind a small JSON-lines driver, built with
# Go 1.27.1. Only the binary leaves this stage.
FROM golang:1.27.1-bookworm@sha256:8d48e12ec56735e9358640898b9d9b9fcca110612ed8a5567438c0a1baa24e66 AS reference
COPY --from=source /src/ /build/otp/
COPY <<'EOF' /build/driver/go.mod
module otp-reference

go 1.23

require github.com/pquerna/otp v0.0.0

require github.com/boombuler/barcode v1.0.1-0.20190219062509-6c824513bacc // indirect

replace github.com/pquerna/otp => /build/otp
EOF
COPY <<'EOF' /build/driver/go.sum
github.com/boombuler/barcode v1.0.1-0.20190219062509-6c824513bacc h1:biVzkmvwrH8WK8raXaxBx6fRVTlJILwEwQGL1I/ByEI=
github.com/boombuler/barcode v1.0.1-0.20190219062509-6c824513bacc/go.mod h1:paBWMcWSl3LHKBqUq+rly7CNSldXjb2rDl3JlRe0mD8=
github.com/davecgh/go-spew v1.1.0/go.mod h1:J7Y8YcW2NihsgmVo/mv3lAwl/skON4iLHjSsI+c5H38=
github.com/pmezard/go-difflib v1.0.0/go.mod h1:iKH77koFhYxTK1pcRnkKkqfTogsbg7gZNVY4sRDYZ/4=
github.com/stretchr/objx v0.1.0/go.mod h1:HFkY916IF+rwdDfMAkV7OtwuqBVzrE8GR6GFx+wExME=
github.com/stretchr/testify v1.3.0/go.mod h1:M5WIy9Dh21IEIfnGCwXGc5bZfKNJtfHm1UVUgZn+9EI=
EOF
COPY <<'GOSRC' /build/driver/main.go
// otp-reference: the original pquerna/otp library (base_commit 617f8d5) behind a JSON-lines interface, so its
// observable results can be compared with a port. Each request is one JSON object per line on standard input (or
// the single command-line argument); each response is one JSON object per line on standard output.
package main

import (
	"bufio"
	"encoding/base32"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"image"
	"image/color"
	"image/png"
	"io"
	"os"
	"strconv"
	"strings"
	"time"

	"github.com/pquerna/otp"
	"github.com/pquerna/otp/hotp"
	"github.com/pquerna/otp/totp"
)

type request struct {
	Op string `json:"op"`

	URL    string `json:"url"`
	Width  int    `json:"width"`
	Height int    `json:"height"`
	PNG    string `json:"png"`

	Secret    string `json:"secret"`
	Passcode  string `json:"passcode"`
	Counter   string `json:"counter"`
	Unix      int64  `json:"unix"`
	Nanos     int64  `json:"nanos"`
	Period    string `json:"period"`
	Skew      uint   `json:"skew"`
	Digits    string `json:"digits"`
	Algorithm string `json:"algorithm"`
	Encoder   string `json:"encoder"`
	Custom    *bool  `json:"custom"`

	Issuer      string  `json:"issuer"`
	AccountName string  `json:"accountName"`
	SecretSize  uint    `json:"secretSize"`
	SecretHex   string  `json:"secretHex"`
	Reader      *reader `json:"reader"`

	Fn       string `json:"fn"`
	Input    string `json:"input"`
	InputHex string `json:"inputHex"`

	Value  string `json:"value"`
	Format *int32 `json:"format"`
}

type reader struct {
	Hex   string `json:"hex"`
	Chunk int    `json:"chunk"`
	Error string `json:"error"`
}

// scripted serves its bytes at most chunk at a time, then the error (io.EOF when none is given).
type scripted struct {
	data  []byte
	chunk int
	err   error
}

func (s *scripted) Read(p []byte) (int, error) {
	if len(s.data) == 0 {
		return 0, s.err
	}
	n := len(p)
	if s.chunk > 0 && n > s.chunk {
		n = s.chunk
	}
	n = copy(p[:n], s.data)
	s.data = s.data[n:]
	return n, nil
}

type driverError string

func (e driverError) Error() string { return string(e) }

func parseUint(name, s string) (uint64, error) {
	if s == "" {
		return 0, nil
	}
	v, err := strconv.ParseUint(s, 10, 64)
	if err != nil {
		return 0, driverError(fmt.Sprintf("%s: not a uint64: %q", name, s))
	}
	return v, nil
}

func parseInt(name, s string) (int64, error) {
	if s == "" {
		return 0, nil
	}
	v, err := strconv.ParseInt(s, 10, 64)
	if err != nil {
		return 0, driverError(fmt.Sprintf("%s: not an int64: %q", name, s))
	}
	return v, nil
}

func algorithm(s string) (otp.Algorithm, error) {
	switch s {
	case "", "SHA1":
		return otp.AlgorithmSHA1, nil
	case "SHA256":
		return otp.AlgorithmSHA256, nil
	case "SHA512":
		return otp.AlgorithmSHA512, nil
	case "MD5":
		return otp.AlgorithmMD5, nil
	}
	return 0, driverError(fmt.Sprintf("algorithm: one of SHA1, SHA256, SHA512, MD5, got %q", s))
}

func encoder(s string) (otp.Encoder, error) {
	switch s {
	case "", "default":
		return otp.EncoderDefault, nil
	case "steam":
		return otp.EncoderSteam, nil
	}
	return "", driverError(fmt.Sprintf("encoder: \"default\" or \"steam\", got %q", s))
}

func keyFields(k *otp.Key) map[string]interface{} {
	return map[string]interface{}{
		"ok": true, "string": k.String(), "type": k.Type(), "issuer": k.Issuer(), "accountName": k.AccountName(),
		"secret": k.Secret(), "period": strconv.FormatUint(k.Period(), 10),
		"digits": strconv.FormatInt(int64(k.Digits()), 10), "algorithm": k.Algorithm().String(),
		"encoder": string(k.Encoder()), "url": k.URL(),
	}
}

func failure(err error) map[string]interface{} {
	var d driverError
	if errors.As(err, &d) {
		return map[string]interface{}{"driverError": d.Error()}
	}
	return map[string]interface{}{"ok": false, "error": err.Error()}
}

func pixels(img image.Image) ([]string, error) {
	b := img.Bounds()
	rows := make([]string, 0, b.Dy())
	for y := b.Min.Y; y < b.Max.Y; y++ {
		var row strings.Builder
		for x := b.Min.X; x < b.Max.X; x++ {
			switch color.Gray16Model.Convert(img.At(x, y)).(color.Gray16).Y {
			case 0:
				row.WriteByte('1')
			case 0xffff:
				row.WriteByte('0')
			default:
				return nil, driverError("image: a pixel is neither black nor white")
			}
		}
		rows = append(rows, row.String())
	}
	return rows, nil
}

func generateOpts(r request) (otp.Digits, otp.Algorithm, []byte, io.Reader, error) {
	d, err := parseInt("digits", r.Digits)
	if err != nil {
		return 0, 0, nil, nil, err
	}
	a, err := algorithm(r.Algorithm)
	if err != nil {
		return 0, 0, nil, nil, err
	}
	secret, err := hex.DecodeString(r.SecretHex)
	if err != nil {
		return 0, 0, nil, nil, driverError("secretHex: not hex")
	}
	var rd io.Reader
	if r.Reader != nil {
		data, err := hex.DecodeString(r.Reader.Hex)
		if err != nil {
			return 0, 0, nil, nil, driverError("reader.hex: not hex")
		}
		end := io.EOF
		if r.Reader.Error != "" {
			end = errors.New(r.Reader.Error)
		}
		rd = &scripted{data: data, chunk: r.Reader.Chunk, err: end}
	}
	return otp.Digits(d), a, secret, rd, nil
}

func handle(r request) map[string]interface{} {
	switch r.Op {
	case "key":
		k, err := otp.NewKeyFromURL(r.URL)
		if err != nil {
			return failure(err)
		}
		return keyFields(k)
	case "image":
		k, err := otp.NewKeyFromURL(r.URL)
		if err != nil {
			return failure(err)
		}
		img, err := k.Image(r.Width, r.Height)
		if err != nil {
			return failure(err)
		}
		rows, err := pixels(img)
		if err != nil {
			return failure(err)
		}
		if r.PNG != "" {
			f, err := os.Create(r.PNG)
			if err != nil {
				return failure(driverError("png: " + err.Error()))
			}
			defer f.Close()
			if err := png.Encode(f, img); err != nil {
				return failure(driverError("png: " + err.Error()))
			}
		}
		return map[string]interface{}{"ok": true, "width": img.Bounds().Dx(), "height": img.Bounds().Dy(), "rows": rows}
	case "hotp_code", "hotp_validate", "totp_code", "totp_validate":
		return codes(r)
	case "generate_hotp", "generate_totp":
		d, a, secret, rd, err := generateOpts(r)
		if err != nil {
			return failure(err)
		}
		var k *otp.Key
		if r.Op == "generate_hotp" {
			k, err = hotp.Generate(hotp.GenerateOpts{Issuer: r.Issuer, AccountName: r.AccountName,
				SecretSize: r.SecretSize, Secret: secret, Digits: d, Algorithm: a, Rand: rd})
		} else {
			p, perr := parseUint("period", r.Period)
			if perr != nil {
				return failure(perr)
			}
			k, err = totp.Generate(totp.GenerateOpts{Issuer: r.Issuer, AccountName: r.AccountName, Period: uint(p),
				SecretSize: r.SecretSize, Secret: secret, Digits: d, Algorithm: a, Rand: rd})
		}
		if err != nil {
			return failure(err)
		}
		return keyFields(k)
	case "base32":
		in := r.Input
		if r.InputHex != "" {
			b, err := hex.DecodeString(r.InputHex)
			if err != nil {
				return failure(driverError("inputHex: not hex"))
			}
			in = string(b)
		}
		noPad := base32.StdEncoding.WithPadding(base32.NoPadding)
		switch r.Fn {
		case "decode", "decodeNoPadding":
			enc := base32.StdEncoding
			if r.Fn == "decodeNoPadding" {
				enc = noPad
			}
			b, err := enc.DecodeString(in)
			if err != nil {
				return failure(err)
			}
			return map[string]interface{}{"ok": true, "hex": hex.EncodeToString(b)}
		case "encode", "encodeNoPadding":
			enc := base32.StdEncoding
			if r.Fn == "encodeNoPadding" {
				enc = noPad
			}
			return map[string]interface{}{"ok": true, "text": enc.EncodeToString([]byte(in))}
		}
		return failure(driverError("fn: decode, decodeNoPadding, encode or encodeNoPadding"))
	case "digits":
		v, err := parseInt("value", r.Value)
		if err != nil {
			return failure(err)
		}
		d := otp.Digits(v)
		out := map[string]interface{}{"ok": true, "string": d.String(), "length": d.Length()}
		if r.Format != nil {
			out["format"] = d.Format(*r.Format)
		}
		return out
	}
	return failure(driverError(fmt.Sprintf("op: unknown %q", r.Op)))
}

func codes(r request) map[string]interface{} {
	d, err := parseInt("digits", r.Digits)
	if err != nil {
		return failure(err)
	}
	a, err := algorithm(r.Algorithm)
	if err != nil {
		return failure(err)
	}
	e, err := encoder(r.Encoder)
	if err != nil {
		return failure(err)
	}
	custom := r.Custom == nil || *r.Custom
	if strings.HasPrefix(r.Op, "hotp") {
		c, err := parseUint("counter", r.Counter)
		if err != nil {
			return failure(err)
		}
		opts := hotp.ValidateOpts{Digits: otp.Digits(d), Algorithm: a, Encoder: e}
		if r.Op == "hotp_code" {
			var code string
			if custom {
				code, err = hotp.GenerateCodeCustom(r.Secret, c, opts)
			} else {
				code, err = hotp.GenerateCode(r.Secret, c)
			}
			if err != nil {
				return failure(err)
			}
			return map[string]interface{}{"ok": true, "code": code}
		}
		if !custom {
			return map[string]interface{}{"ok": true, "valid": hotp.Validate(r.Passcode, c, r.Secret)}
		}
		valid, err := hotp.ValidateCustom(r.Passcode, c, r.Secret, opts)
		if err != nil {
			return failure(err)
		}
		return map[string]interface{}{"ok": true, "valid": valid}
	}
	p, err := parseUint("period", r.Period)
	if err != nil {
		return failure(err)
	}
	t := time.Unix(r.Unix, r.Nanos).UTC()
	opts := totp.ValidateOpts{Period: uint(p), Skew: r.Skew, Digits: otp.Digits(d), Algorithm: a, Encoder: e}
	if r.Op == "totp_code" {
		var code string
		if custom {
			code, err = totp.GenerateCodeCustom(r.Secret, t, opts)
		} else {
			code, err = totp.GenerateCode(r.Secret, t)
		}
		if err != nil {
			return failure(err)
		}
		return map[string]interface{}{"ok": true, "code": code}
	}
	if !custom {
		return map[string]interface{}{"ok": false, "driverError": "totp_validate with custom false uses the current time; pass custom true"}
	}
	valid, err := totp.ValidateCustom(r.Passcode, r.Secret, t, opts)
	if err != nil {
		return failure(err)
	}
	return map[string]interface{}{"ok": true, "valid": valid}
}

func respond(w *bufio.Writer, line []byte) {
	var r request
	dec := json.NewDecoder(strings.NewReader(string(line)))
	dec.DisallowUnknownFields()
	var out map[string]interface{}
	if err := dec.Decode(&r); err != nil {
		out = map[string]interface{}{"driverError": "request: " + err.Error()}
	} else {
		out = func() (o map[string]interface{}) {
			defer func() {
				if p := recover(); p != nil {
					o = map[string]interface{}{"panic": fmt.Sprint(p)}
				}
			}()
			return handle(r)
		}()
	}
	enc := json.NewEncoder(w)
	enc.SetEscapeHTML(false)
	enc.Encode(out)
}

func main() {
	w := bufio.NewWriter(os.Stdout)
	defer w.Flush()
	if len(os.Args) > 2 || (len(os.Args) == 2 && (os.Args[1] == "-h" || os.Args[1] == "--help")) {
		fmt.Fprintln(os.Stderr, "usage: otp-reference [JSON request]   (without an argument: one JSON request per line on stdin)")
		os.Exit(2)
	}
	if len(os.Args) == 2 {
		respond(w, []byte(os.Args[1]))
		return
	}
	sc := bufio.NewScanner(os.Stdin)
	sc.Buffer(make([]byte, 1<<20), 64<<20)
	for sc.Scan() {
		if strings.TrimSpace(sc.Text()) == "" {
			continue
		}
		respond(w, sc.Bytes())
		w.Flush()
	}
}
GOSRC
RUN set -eux; \
    cd /build/driver; \
    CGO_ENABLED=0 go build -trimpath -o /out/otp-reference .; \
    /out/otp-reference '{"op":"key","url":"otpauth://totp/A:b?secret=JBSWY3DPEHPK3PXP"}' | grep -q '"ok":true'

FROM maven:3.9.11-eclipse-temurin-17@sha256:e4a7ace3dc0d645ed97f8d9ad0b0d3f0b14fa8d150138f27f116d7105a639b82 AS environment
ENV DEBIAN_FRONTEND=noninteractive PYTHONDONTWRITEBYTECODE=1 PYTHONUNBUFFERED=1
RUN set -eux; \
    apt-get update; \
    apt-get install -y --no-install-recommends python3 git curl ca-certificates bash procps tmux; \
    rm -rf /var/lib/apt/lists/*; \
    printf '<settings><localRepository>/opt/m2/repository</localRepository><offline>true</offline></settings>\n' > /usr/share/maven/conf/settings.xml
COPY --from=cache /opt/m2/ /opt/m2/
COPY --from=source /src/ /workspace/
COPY --from=reference /out/otp-reference /opt/otp-reference/otp-reference
RUN chmod -R a+rwX /opt/m2 /workspace && git config --system --add safe.directory /workspace
WORKDIR /workspace
ENTRYPOINT []
CMD ["bash"]
