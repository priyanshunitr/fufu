// Seed fictional profiles through the local development API. No direct DB writes.
package main

import (
	"bytes"
	"embed"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"log"
	"mime/multipart"
	"net"
	"net/http"
	"net/mail"
	"net/url"
	"strings"
	"time"
)

//go:embed profiles.json photos/*.png
var fixtures embed.FS

type profile struct {
	Slug, Name, Birthday, Gender, Bio, Prompt, Intention string
	Interests, Communities                               []string
	LikesTarget                                          bool `json:"likes_target"`
}

type member struct {
	ID          string
	DisplayName string `json:"display_name"`
	Onboarded   bool
}

type api struct {
	base   string
	client *http.Client
}

func (a api) send(method, path, token, contentType string, body io.Reader, out any) error {
	req, err := http.NewRequest(method, a.base+"/api/v1"+path, body)
	if err != nil {
		return err
	}
	if token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
	}
	req.Header.Set("Content-Type", contentType)
	res, err := a.client.Do(req)
	if err != nil {
		return err
	}
	defer res.Body.Close()
	if res.StatusCode < 200 || res.StatusCode >= 300 {
		msg, _ := io.ReadAll(io.LimitReader(res.Body, 1024))
		return fmt.Errorf("%s %s: HTTP %d: %s", method, path, res.StatusCode, strings.TrimSpace(string(msg)))
	}
	if out != nil {
		return json.NewDecoder(res.Body).Decode(out)
	}
	_, err = io.Copy(io.Discard, res.Body)
	return err
}

func (a api) json(method, path, token string, body, out any) error {
	var reader io.Reader
	if body != nil {
		b, err := json.Marshal(body)
		if err != nil {
			return err
		}
		reader = bytes.NewReader(b)
	}
	return a.send(method, path, token, "application/json", reader, out)
}

func (a api) login(email string) (string, member, error) {
	var session struct{ Token string }
	var me member
	err := a.json("POST", "/auth/local-sign-in", "", map[string]string{"email": email, "client": "native"}, &session)
	if err == nil {
		err = a.json("GET", "/me", session.Token, nil, &me)
	}
	return session.Token, me, err
}

func (a api) seed(p profile, communities map[string]string) (string, member, error) {
	token, me, err := a.login("demo." + p.Slug + "@example.test")
	if err != nil {
		return "", me, err
	}
	if !me.Onboarded {
		if err := a.json("POST", "/me/onboarding", token, map[string]any{"display_name": p.Name, "birth_date": p.Birthday, "accept_rules": true}, &me); err != nil {
			return "", me, err
		}
	}
	if err := a.json("PATCH", "/me/community-profile", token, map[string]any{"display_name": p.Name, "bio": p.Bio, "interests": p.Interests}, nil); err != nil {
		return "", me, err
	}
	for _, slug := range p.Communities {
		id, ok := communities[slug]
		if !ok {
			return "", me, fmt.Errorf("community %q is missing; run migrations first", slug)
		}
		if err := a.json("PUT", "/communities/"+id+"/membership", token, nil, nil); err != nil {
			return "", me, err
		}
	}
	var photos struct{ Items []struct{ ID string } }
	if err := a.json("GET", "/me/photos", token, nil, &photos); err != nil {
		return "", me, err
	}
	if len(photos.Items) == 0 {
		data, err := fixtures.ReadFile("photos/" + p.Slug + ".png")
		if err != nil {
			return "", me, err
		}
		var body bytes.Buffer
		writer := multipart.NewWriter(&body)
		part, err := writer.CreateFormFile("photo", p.Slug+".png")
		if err != nil {
			return "", me, err
		}
		if _, err := part.Write(data); err != nil {
			return "", me, err
		}
		if err := writer.Close(); err != nil {
			return "", me, err
		}
		if err := a.send("POST", "/me/photos", token, writer.FormDataContentType(), &body, nil); err != nil {
			return "", me, err
		}
	}
	err = a.json("PUT", "/me/dating-profile", token, map[string]any{
		"bio": p.Bio, "prompt": p.Prompt, "gender": p.Gender,
		"interested_in": []string{"man", "woman", "nonbinary"}, "min_age": 18, "max_age": 120,
		"intention": p.Intention, "discoverable": true, "show_communities": true,
	}, nil)
	return token, me, err
}

func run(base, targetEmail string) error {
	u, err := url.Parse(base)
	if err != nil {
		return err
	}
	host := u.Hostname()
	ip := net.ParseIP(host)
	if (u.Scheme != "http" && u.Scheme != "https") || (host != "localhost" && (ip == nil || !ip.IsLoopback())) || u.User != nil || u.RawQuery != "" || u.Fragment != "" || (u.Path != "" && u.Path != "/") {
		return errors.New("-api must be a loopback HTTP origin, for example http://127.0.0.1:8080")
	}
	targetEmail = strings.ToLower(strings.TrimSpace(targetEmail))
	address, err := mail.ParseAddress(targetEmail)
	if err != nil || address.Address != targetEmail || !strings.HasSuffix(targetEmail, "@example.test") || strings.HasPrefix(targetEmail, "demo.") {
		return errors.New("-target-email must be a synthetic @example.test account, outside the reserved demo.* namespace")
	}
	a := api{strings.TrimRight(base, "/"), &http.Client{Timeout: 30 * time.Second, CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}}
	var options struct {
		Mode              string `json:"mode"`
		EmailCodeRequired *bool  `json:"email_code_required"`
	}
	if err := a.json("GET", "/auth/options", "", nil, &options); err != nil {
		return err
	}
	if options.Mode != "local" || options.EmailCodeRequired == nil || *options.EmailCodeRequired {
		return errors.New("seeding requires the development-only local sign-in endpoint")
	}
	targetToken, target, err := a.login(targetEmail)
	if err != nil {
		return err
	}
	defer a.json("POST", "/auth/logout", targetToken, nil, nil)
	var dating struct{ Discoverable bool }
	if !target.Onboarded {
		return errors.New("finish onboarding for the target account in the app first")
	}
	if err := a.json("GET", "/me/dating-profile", targetToken, nil, &dating); err != nil {
		return err
	}
	if !dating.Discoverable {
		return errors.New("enable discovery for the target account first (photo and dating bio required)")
	}
	var catalog struct{ Items []struct{ ID, Slug string } }
	if err := a.json("GET", "/communities", targetToken, nil, &catalog); err != nil {
		return err
	}
	communities := map[string]string{}
	for _, c := range catalog.Items {
		communities[c.Slug] = c.ID
	}
	data, err := fixtures.ReadFile("profiles.json")
	if err != nil {
		return err
	}
	var profiles []profile
	if err := json.Unmarshal(data, &profiles); err != nil {
		return err
	}
	for _, p := range profiles {
		token, me, err := a.seed(p, communities)
		if err != nil {
			return fmt.Errorf("%s: %w", p.Name, err)
		}
		defer a.json("POST", "/auth/logout", token, nil, nil)
		fmt.Printf("Prepared %s (demo.%s@example.test)\n", p.Name, p.Slug)
		if p.LikesTarget {
			// The API still enforces reciprocal preferences and existing block/unmatch state.
			var result struct {
				MatchID *string `json:"match_id"`
			}
			if err := a.json("POST", "/dating-actions", token, map[string]string{"target_id": target.ID, "action": "like"}, &result); err != nil {
				return fmt.Errorf("%s could not like the target (check preferences, blocks and previous decisions): %w", p.Name, err)
			}
			if result.MatchID == nil {
				fmt.Printf("  Incoming like ready for %s. Swipe right to match.\n", target.DisplayName)
			} else {
				fmt.Printf("  %s already has an active match with %s.\n", target.DisplayName, me.DisplayName)
			}
		}
	}
	var deck struct{ Items []member }
	if err := a.json("GET", "/discovery", targetToken, nil, &deck); err != nil {
		return err
	}
	fmt.Printf("\n%s now has %d cards in the current discovery page. Existing decisions and matches were kept.\n", target.DisplayName, len(deck.Items))
	return nil
}

func main() {
	base := flag.String("api", "http://127.0.0.1:8080", "Local development API origin")
	target := flag.String("target-email", "", "Onboarded @example.test account that should receive demo likes")
	flag.Parse()
	if err := run(*base, *target); err != nil {
		log.Fatal(err)
	}
}
