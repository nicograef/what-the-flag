//go:build integration

package contract

import (
	"bytes"
	"context"
	"encoding/json"
	"image"
	_ "image/png"
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/google/uuid"
	"golang.org/x/net/html"
	"golang.org/x/net/html/atom"

	"github.com/nicograef/what-the-flag/internal/country"
	"github.com/nicograef/what-the-flag/internal/postgres"
	"github.com/nicograef/what-the-flag/internal/quiz"
)

type started struct {
	RunID string `json:"runId"`
}

type names struct {
	De string `json:"de"`
	En string `json:"en"`
}

type item struct {
	Kind    string `json:"kind"`
	FlagKey string `json:"flagKey,omitempty"`
	Text    names  `json:"text"`
}

type question struct {
	Position int       `json:"position"`
	Type     string    `json:"type"`
	Prompt   item      `json:"prompt"`
	Options  [4]item   `json:"options"`
	Deadline time.Time `json:"deadline"`
	LimitMs  int64     `json:"limitMs"`
}

type missed struct {
	Position      int     `json:"position"`
	Type          string  `json:"type"`
	Prompt        item    `json:"prompt"`
	Options       [4]item `json:"options"`
	CorrectOption int     `json:"correctOption"`
	ChosenOption  *int    `json:"chosenOption"`
}

type result struct {
	Score     int     `json:"score"`
	EndReason string  `json:"endReason"`
	Last      *missed `json:"last"`
	// Fact and DidYouKnow are pinned by the goldens; the strict decoder only needs to accept them.
	Fact       json.RawMessage `json:"fact"`
	DidYouKnow json.RawMessage `json:"didYouKnow"`
	GlobalRank int             `json:"globalRank"`
	Best       best            `json:"best"`
	ShareID    string          `json:"shareId"`
}

type best struct {
	Score    int  `json:"score"`
	IsNew    bool `json:"isNew"`
	Previous *int `json:"previous"`
}

type me struct {
	LastName  *string `json:"lastName"`
	Best      *int    `json:"best"`
	WorldRank *int    `json:"worldRank"`
	WorldBest *int    `json:"worldBest"`
}

type shared struct {
	Name  string `json:"name"`
	Score int    `json:"score"`
}

type entry struct {
	Rank  int    `json:"rank"`
	Name  string `json:"name"`
	Score int    `json:"score"`
	Own   bool   `json:"own"`
}

type leaderboard struct {
	Top []entry `json:"top"`
}

type runState struct {
	ID        string    `json:"id"`
	Name      string    `json:"name"`
	Status    string    `json:"status"`
	Score     int       `json:"score"`
	ServerNow time.Time `json:"serverNow"`
	Question  *question `json:"question"`
	Result    *result   `json:"result"`
}

type outcome struct {
	Position      int  `json:"position"`
	Correct       bool `json:"correct"`
	TimedOut      bool `json:"timedOut"`
	ChosenOption  *int `json:"chosenOption"`
	CorrectOption int  `json:"correctOption"`
	Finished      bool `json:"finished"`
	Score         int  `json:"score"`
}

type answerBody struct {
	Position int  `json:"position"`
	Option   *int `json:"option"`
}

// decodeQuiz is decode that first fails on any JSON string equal to a pool code.
func decodeQuiz[T any](t *testing.T, resp *http.Response, status int) T {
	t.Helper()
	body, err := io.ReadAll(resp.Body)
	_ = resp.Body.Close()
	if err != nil {
		t.Fatalf("read body: %v", err)
	}
	var v any
	if err := json.Unmarshal(body, &v); err != nil {
		t.Fatalf("parse %s: %v", body, err)
	}
	codes, err := poolCodes()
	if err != nil {
		t.Fatalf("load catalogue: %v", err)
	}
	if code, ok := poolCodeIn(codes, v); ok {
		t.Fatalf("response carries pool code %q: %s", code, body)
	}
	resp.Body = io.NopCloser(bytes.NewReader(body))
	return decode[T](t, resp, status)
}

// decodeGolden is decodeQuiz that also compares the body with its golden file; edit is as for golden.
func decodeGolden[T any](t *testing.T, name string, resp *http.Response, status int, edit func(map[string]any)) T {
	t.Helper()
	body, err := io.ReadAll(resp.Body)
	_ = resp.Body.Close()
	if err != nil {
		t.Fatalf("read body: %v", err)
	}
	golden(t, name, body, edit)
	resp.Body = io.NopCloser(bytes.NewReader(body))
	return decodeQuiz[T](t, resp, status)
}

func poolCodeIn(codes map[string]bool, v any) (string, bool) {
	switch v := v.(type) {
	case string:
		return v, codes[v]
	case []any:
		for _, e := range v {
			if code, ok := poolCodeIn(codes, e); ok {
				return code, true
			}
		}
	case map[string]any:
		for _, e := range v {
			if code, ok := poolCodeIn(codes, e); ok {
				return code, true
			}
		}
	}
	return "", false
}

// poolCodes is the set of pool country codes, parsed from the embedded dataset once.
var poolCodes = sync.OnceValues(func() (map[string]bool, error) {
	cat, err := country.Load()
	if err != nil {
		return nil, err
	}
	codes := map[string]bool{}
	for _, c := range cat.Pool() {
		codes[c.Code] = true
	}
	return codes, nil
})

// correctOption reads the correct option of a run's question at position from the database.
func correctOption(t *testing.T, runID string, position int) int {
	t.Helper()
	var correct int
	err := postgres.TestPool(t).QueryRow(context.Background(), `
		SELECT correct_index FROM run_questions WHERE run_id = $1 AND position = $2`, runID, position).Scan(&correct)
	if err != nil {
		t.Fatalf("correct option of %s at %d: %v", runID, position, err)
	}
	return correct
}

// pinQuestion replaces the stored question of runID at position with a fixed question about target
// of type typ, so a golden file holds the same question on every test run. Its options are target, the correct
// option 0, then the first three of DE, FR, IT and ES that differ from target.
// prompt is the stored prompt, empty for a type without one.
func pinQuestion(t *testing.T, runID string, position int, typ, prompt, target string) {
	t.Helper()
	options := []string{target}
	for _, code := range []string{"DE", "FR", "IT", "ES"} {
		if code != target && len(options) < 4 {
			options = append(options, code)
		}
	}
	tag, err := postgres.TestPool(t).Exec(context.Background(), `
		UPDATE run_questions
		SET type = $3, target = $5, prompt = NULLIF($4, ''), options = $6, correct_index = 0
		WHERE run_id = $1 AND position = $2`, runID, position, typ, prompt, target, options)
	if err != nil || tag.RowsAffected() != 1 {
		t.Fatalf("pin question %d of %s: %v, %d rows", position, runID, err, tag.RowsAffected())
	}
}

// pinFactCard returns a golden edit hook that checks the result's did-you-know card is a fact with an https
// source, then replaces it with a fixed fact, as the run id picks which of the target's facts it shows.
func pinFactCard(t *testing.T) func(map[string]any) {
	return func(state map[string]any) {
		t.Helper()
		res, _ := state["result"].(map[string]any)
		card, _ := res["didYouKnow"].(map[string]any)
		text, _ := card["text"].(map[string]any)
		source, _ := card["source"].(map[string]any)
		de, _ := text["de"].(string)
		en, _ := text["en"].(string)
		name, _ := source["name"].(string)
		link, _ := source["url"].(string)
		if card["kind"] != "fact" || de == "" || en == "" || name == "" || !strings.HasPrefix(link, "https://") {
			t.Fatalf("didYouKnow = %v, want a fact with both texts and an https source", res["didYouKnow"])
		}
		res["didYouKnow"] = map[string]any{
			"kind":   "fact",
			"text":   map[string]any{"de": "Ein Fakt über Deutschland.", "en": "A fact about Germany."},
			"source": map[string]any{"name": "Wikidata", "url": "https://www.wikidata.org/wiki/Q183"},
		}
	}
}

// poolCountry returns the pool country with code from the embedded catalogue.
func poolCountry(t *testing.T, code string) *country.Country {
	t.Helper()
	cat, err := country.Load()
	if err != nil {
		t.Fatalf("load catalogue: %v", err)
	}
	pool := cat.Pool()
	for i := range pool {
		if pool[i].Code == code {
			return &pool[i]
		}
	}
	t.Fatalf("%s is not in the pool", code)
	return nil
}

// startFactRun calls start until quiz.PickDidYouKnow gives DE a fact card for the run, since a run missed on DE
// pins its card with pinFactCard.
func startFactRun(t *testing.T, start func() started) started {
	t.Helper()
	de := poolCountry(t, "DE")
	for range 32 {
		s := start()
		if card := quiz.PickDidYouKnow(de, quiz.RunID(uuid.MustParse(s.RunID))); card != nil && card.Fact != nil {
			return s
		}
	}
	t.Fatal("32 runs drew no fact card for DE")
	return started{}
}

func startRun(t *testing.T, c *client, body map[string]any) started {
	t.Helper()
	return decodeQuiz[started](t, c.post("/api/runs", body), http.StatusCreated)
}

func readState(t *testing.T, c *client, runID string) runState {
	t.Helper()
	return decodeQuiz[runState](t, c.get("/api/runs/"+runID), http.StatusOK)
}

func answer(t *testing.T, c *client, runID string, position int, option *int) outcome {
	t.Helper()
	return decodeQuiz[outcome](t, c.post("/api/runs/"+runID+"/answers", answerBody{position, option}), http.StatusOK)
}

// answerCorrectly ages the served question past quiz.MinAnswer, under which a correct answer counts as wrong.
func answerCorrectly(t *testing.T, c *client, runID string, position int) outcome {
	t.Helper()
	ageServed(t, runID, position)
	return answer(t, c, runID, position, new(correctOption(t, runID, position)))
}

// ageServed moves the serving of runID's question at position one second back, past quiz.MinAnswer.
func ageServed(t *testing.T, runID string, position int) {
	t.Helper()
	tag, err := postgres.TestPool(t).Exec(context.Background(),
		`UPDATE run_answers SET served_at = served_at - interval '1 second' WHERE run_id = $1 AND position = $2`,
		runID, position)
	if err != nil || tag.RowsAffected() != 1 {
		t.Fatalf("age question %d of %s: %v, %d rows", position, runID, err, tag.RowsAffected())
	}
}

func TestRun(t *testing.T) {
	c := newClient(t, newServer(t))
	s := startFactRun(t, func() started {
		return decodeGolden[started](t, "start", c.post("/api/runs", map[string]any{"name": "  Ada   Lovelace "}),
			http.StatusCreated, nil)
	})

	st := readState(t, c, s.RunID)
	if st.ID != s.RunID || st.Name != "Ada Lovelace" || st.Status != "playing" ||
		st.Score != 0 || st.Result != nil || st.Question == nil || st.Question.Position != 0 {
		t.Fatalf("first state = %+v", st)
	}
	if want := st.ServerNow.Add(quiz.Limit); st.Question.Deadline.After(want) || st.Question.Deadline.Before(st.ServerNow) {
		t.Fatalf("deadline %v not within 15 s of serving at %v", st.Question.Deadline, st.ServerNow)
	}
	if again := readState(t, c, s.RunID); again.Question == nil || *again.Question != *st.Question {
		t.Fatalf("second read = %+v, want the served question %+v", again.Question, st.Question)
	}
	pinQuestion(t, s.RunID, 0, "flag_name", "", "DE")
	decodeGolden[runState](t, "run-playing", c.get("/api/runs/"+s.RunID), http.StatusOK, nil)

	for position := range 2 {
		var got outcome
		if position == 0 {
			ageServed(t, s.RunID, 0)
			got = decodeGolden[outcome](t, "outcome-correct", c.post("/api/runs/"+s.RunID+"/answers",
				answerBody{0, new(correctOption(t, s.RunID, 0))}), http.StatusOK, nil)
		} else {
			got = answerCorrectly(t, c, s.RunID, position)
		}
		if !got.Correct || got.Finished || got.Score != position+1 || got.Position != position {
			t.Fatalf("correct answer at %d = %+v", position, got)
		}
		if next := readState(t, c, s.RunID); next.Question == nil || next.Question.Position != position+1 {
			t.Fatalf("after answer %d: question = %+v", position, next.Question)
		}
	}

	pinQuestion(t, s.RunID, 2, "regional_language_name", "hsb", "DE")
	right, wrong := 0, 1
	want := outcome{Position: 2, ChosenOption: &wrong, CorrectOption: right, Finished: true, Score: 2}
	got := decodeGolden[outcome](t, "outcome-wrong",
		c.post("/api/runs/"+s.RunID+"/answers", answerBody{2, &wrong}), http.StatusOK, nil)
	if !sameOutcome(got, want) {
		t.Fatalf("wrong answer = %+v, want %+v", got, want)
	}
	if got := answer(t, c, s.RunID, 2, &right); !sameOutcome(got, want) {
		t.Fatalf("repeat answer = %+v, want the stored %+v", got, want)
	}

	end := decodeGolden[runState](t, "run-finished", c.get("/api/runs/"+s.RunID), http.StatusOK, pinFactCard(t))
	if end.Status != "finished" || end.Question != nil || end.Result == nil ||
		end.Result.Score != 2 || end.Result.EndReason != "wrong" || end.Result.Last == nil ||
		end.Result.GlobalRank < 1 || end.Result.ShareID == "" {
		t.Fatalf("final state = %+v", end)
	}
	if last := end.Result.Last; last.Position != 2 || last.CorrectOption != right ||
		last.ChosenOption == nil || *last.ChosenOption != wrong {
		t.Fatalf("last = %+v, want position 2, correct %d, chosen %d", last, right, wrong)
	}
	// The golden pins both flag keys, so only this check tells the pick's flag from the target's.
	var fact struct {
		Flag       string  `json:"flag"`
		ChosenFlag *string `json:"chosenFlag"`
	}
	if err := json.Unmarshal(end.Result.Fact, &fact); err != nil {
		t.Fatalf("fact: %v", err)
	}
	if fact.ChosenFlag == nil || *fact.ChosenFlag == "" || *fact.ChosenFlag == fact.Flag {
		t.Fatalf("fact flag %q, chosenFlag %v: want the pick's own flag", fact.Flag, fact.ChosenFlag)
	}
}

func sameOutcome(a, b outcome) bool {
	return a.Position == b.Position && a.Correct == b.Correct && a.TimedOut == b.TimedOut &&
		(a.ChosenOption == nil) == (b.ChosenOption == nil) &&
		(a.ChosenOption == nil || *a.ChosenOption == *b.ChosenOption) &&
		a.CorrectOption == b.CorrectOption && a.Finished == b.Finished && a.Score == b.Score
}

func TestTimeout(t *testing.T) {
	c := newClient(t, newServer(t))

	t.Run("null answer", func(t *testing.T) {
		s := startFactRun(t, func() started { return startRun(t, c, map[string]any{"name": "silent"}) })
		readState(t, c, s.RunID)
		pinQuestion(t, s.RunID, 0, "flag_name", "", "DE")
		got := decodeGolden[outcome](t, "outcome-timeout",
			c.post("/api/runs/"+s.RunID+"/answers", answerBody{0, nil}), http.StatusOK, nil)
		if want := (outcome{TimedOut: true, Finished: true}); !sameOutcome(got, want) {
			t.Fatalf("null answer = %+v, want %+v", got, want)
		}
		end := decodeGolden[runState](t, "run-timeout", c.get("/api/runs/"+s.RunID), http.StatusOK, pinFactCard(t))
		if end.Result == nil || end.Result.EndReason != "timeout" || end.Result.Last == nil ||
			end.Result.Last.ChosenOption != nil {
			t.Fatalf("state after a null answer = %+v, want a timeout with no chosen option", end)
		}
		expectStoredTimeout(t, s.RunID)
	})

	t.Run("late answer", func(t *testing.T) {
		s := startRun(t, c, map[string]any{"name": "late"})
		readState(t, c, s.RunID)
		if _, err := postgres.TestPool(t).Exec(context.Background(),
			`UPDATE run_answers SET served_at = served_at - interval '18 seconds' WHERE run_id = $1`, s.RunID); err != nil {
			t.Fatalf("age answer: %v", err)
		}
		if st := readState(t, c, s.RunID); st.Result == nil || st.Result.EndReason != "timeout" {
			t.Fatalf("state past the deadline = %+v, want a timeout", st)
		}
		expectStoredTimeout(t, s.RunID)
	})
}

// expectStoredTimeout checks that the database holds runID as ended by a timeout at position 0.
func expectStoredTimeout(t *testing.T, runID string) {
	t.Helper()
	var reason *string
	var finished bool
	var correct *bool
	var option *int16
	err := postgres.TestPool(t).QueryRow(context.Background(), `
		SELECT r.end_reason, r.finished_at IS NOT NULL, a.correct, a.option_index
		FROM runs r JOIN run_answers a ON a.run_id = r.id AND a.position = 0
		WHERE r.id = $1`, runID).Scan(&reason, &finished, &correct, &option)
	if err != nil {
		t.Fatalf("read stored run %s: %v", runID, err)
	}
	if reason == nil || *reason != "timeout" || !finished || correct == nil || *correct || option != nil {
		t.Fatalf("stored run: end %v, finished %t, correct %v, option %v; want a timeout with no option",
			reason, finished, correct, option)
	}
}

// TestDidYouKnowPhrases pins a miss on HU, whose one phrase set is phrases.hu, in a run that
// PickDidYouKnow gives phrases, so the golden holds the phrase card.
func TestDidYouKnowPhrases(t *testing.T) {
	hu := poolCountry(t, "HU")
	c := newClient(t, newServer(t))
	var s started
	for i := 0; ; i++ {
		if i == 32 {
			t.Fatal("32 runs drew no phrase card for HU")
		}
		s = startRun(t, c, map[string]any{"name": "phrases"})
		if card := quiz.PickDidYouKnow(hu, quiz.RunID(uuid.MustParse(s.RunID))); card != nil && card.Phrases != nil {
			break
		}
	}
	readState(t, c, s.RunID)
	pinQuestion(t, s.RunID, 0, "flag_name", "", "HU")
	answer(t, c, s.RunID, 0, new(1))
	end := decodeGolden[runState](t, "run-phrases", c.get("/api/runs/"+s.RunID), http.StatusOK, nil)
	var card struct {
		Kind  string            `json:"kind"`
		Lang  string            `json:"lang"`
		Words []json.RawMessage `json:"words"`
	}
	if end.Result == nil {
		t.Fatalf("state after a miss = %+v, want a result", end)
	}
	if err := json.Unmarshal(end.Result.DidYouKnow, &card); err != nil || card.Kind != "phrases" ||
		card.Lang != "hu" || len(card.Words) != 5 {
		t.Fatalf("didYouKnow = %s, want phrases in hu with five words", end.Result.DidYouKnow)
	}
}

func TestRunErrors(t *testing.T) {
	c := newClient(t, newServer(t))
	s := startRun(t, c, map[string]any{"name": "errors"})
	readState(t, c, s.RunID)
	const unknown = "00000000-0000-4000-8000-000000000000"

	tests := []struct {
		name   string
		resp   func() *http.Response
		status int
		code   string
		field  string
	}{
		{"blank name", func() *http.Response { return c.post("/api/runs", map[string]any{"name": "   "}) },
			http.StatusBadRequest, "invalid_name", "name"},
		{"unknown run", func() *http.Response { return c.get("/api/runs/" + unknown) },
			http.StatusNotFound, "run_not_found", ""},
		{"unparsable run", func() *http.Response { return c.get("/api/runs/nope") },
			http.StatusNotFound, "run_not_found", ""},
		{"unknown run answer", func() *http.Response { return c.post("/api/runs/"+unknown+"/answers", answerBody{0, new(0)}) },
			http.StatusNotFound, "run_not_found", ""},
		{"never-served position", func() *http.Response { return c.post("/api/runs/"+s.RunID+"/answers", answerBody{1, new(0)}) },
			http.StatusConflict, "not_current_question", ""},
		{"option 4", func() *http.Response { return c.post("/api/runs/"+s.RunID+"/answers", answerBody{0, new(4)}) },
			http.StatusBadRequest, "invalid_option", "option"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := expectError(t, tt.resp(), tt.status, tt.code); got.Field != tt.field {
				t.Fatalf("field = %q, want %q", got.Field, tt.field)
			}
		})
	}
}

// answerWrong ends a run with a wrong answer at position.
func answerWrong(t *testing.T, c *client, runID string, position int) outcome {
	t.Helper()
	return answer(t, c, runID, position, new((correctOption(t, runID, position)+1)%4))
}

func TestStartFromShare(t *testing.T) {
	c := newClient(t, newServer(t))
	for _, tt := range []struct {
		body map[string]any
		want bool
	}{
		{map[string]any{"name": "shared", "fromShare": true}, true},
		{map[string]any{"name": "plain"}, false},
	} {
		s := startRun(t, c, tt.body)
		var fromShare bool
		if err := postgres.TestPool(t).QueryRow(context.Background(),
			`SELECT from_share FROM runs WHERE id = $1`, s.RunID).Scan(&fromShare); err != nil {
			t.Fatalf("from_share of %s: %v", s.RunID, err)
		}
		if fromShare != tt.want {
			t.Fatalf("start %v stored from_share %t, want %t", tt.body, fromShare, tt.want)
		}
	}
}

// runPlayer reads the player a run belongs to from the database.
func runPlayer(t *testing.T, runID string) string {
	t.Helper()
	var player string
	if err := postgres.TestPool(t).QueryRow(context.Background(),
		`SELECT player_id FROM runs WHERE id = $1`, runID).Scan(&player); err != nil {
		t.Fatalf("player of run %s: %v", runID, err)
	}
	return player
}

// playerCookie returns the player cookie resp sets, failing the test without exactly one.
func playerCookie(t *testing.T, resp *http.Response) *http.Cookie {
	t.Helper()
	var found []*http.Cookie
	for _, c := range resp.Cookies() {
		if c.Name == "wtf_player" {
			found = append(found, c)
		}
	}
	if len(found) != 1 {
		t.Fatalf("response sets %d player cookies, want 1: %v", len(found), resp.Header.Values("Set-Cookie"))
	}
	return found[0]
}

func TestPlayerKey(t *testing.T) {
	srv := newServer(t)
	c := newClient(t, srv)

	resp := c.post("/api/runs", map[string]any{"name": "keyed"})
	key := playerCookie(t, resp)
	if !key.HttpOnly || !key.Secure || key.SameSite != http.SameSiteLaxMode || key.Path != "/api" ||
		key.MaxAge != 34560000 || len(key.Value) != 43 {
		t.Fatalf("player cookie = %+v, want HttpOnly, Secure, SameSite=Lax, Path=/api, 400 days, 43 characters", key)
	}
	first := decodeQuiz[started](t, resp, http.StatusCreated)

	resp = c.post("/api/runs", map[string]any{"name": "keyed"})
	if again := playerCookie(t, resp); again.Value != key.Value {
		t.Fatalf("second start set key %q, want the first %q again", again.Value, key.Value)
	}
	second := decodeQuiz[started](t, resp, http.StatusCreated)
	if runPlayer(t, second.RunID) != runPlayer(t, first.RunID) {
		t.Fatal("a second start with the cookie made a new player")
	}

	api, err := url.Parse(srv.URL + "/api")
	if err != nil {
		t.Fatalf("parse url: %v", err)
	}
	for _, bad := range []string{"nope", strings.Repeat("A", 43)} {
		c.http.Jar.SetCookies(api, []*http.Cookie{{Name: "wtf_player", Value: bad, Path: "/api",
			HttpOnly: true, Secure: true, SameSite: http.SameSiteLaxMode}})
		resp = c.post("/api/runs", map[string]any{"name": "keyed"})
		if fresh := playerCookie(t, resp); fresh.Value == bad || fresh.Value == key.Value {
			t.Fatalf("start with key %q set %q, want a fresh key", bad, fresh.Value)
		}
		s := decodeQuiz[started](t, resp, http.StatusCreated)
		if runPlayer(t, s.RunID) == runPlayer(t, first.RunID) {
			t.Fatalf("start with key %q reused the first player", bad)
		}
	}

	resp = newClient(t, srv).post("/api/runs", map[string]any{"name": "   "})
	if cookies := resp.Header.Values("Set-Cookie"); len(cookies) != 0 {
		t.Fatalf("rejected start set cookies %v", cookies)
	}
	expectError(t, resp, http.StatusBadRequest, "invalid_name")
}

func TestOwnRowByPlayer(t *testing.T) {
	srv := newServer(t)
	me, other := newClient(t, srv), newClient(t, srv)
	play := func(c *client, name string) {
		t.Helper()
		s := startRun(t, c, map[string]any{"name": name})
		readState(t, c, s.RunID)
		answerWrong(t, c, s.RunID, 0)
	}
	play(me, "me")
	play(other, "other")
	play(me, "me")

	// The global list holds every run the database holds, so the own row may sit below its top 100.
	resp := me.get("/api/leaderboard")
	playerCookie(t, resp)
	var own []entry
	global := decodeQuiz[leaderboard](t, resp, http.StatusOK)
	for _, e := range global.Top {
		if e.Own {
			own = append(own, e)
		}
	}
	if len(own) > 1 || (len(global.Top) < 100 && (len(own) != 1 || own[0].Name != "me")) {
		t.Fatalf("own rows of the global list = %+v, want my one row", own)
	}

	resp = newClient(t, srv).get("/api/leaderboard")
	if cookies := resp.Header.Values("Set-Cookie"); len(cookies) != 0 {
		t.Fatalf("a read without a key set cookies %v", cookies)
	}
	// The global list holds every run the database holds, so its golden keeps the first row with fixed values.
	fresh := decodeGolden[leaderboard](t, "leaderboard", resp, http.StatusOK, func(m map[string]any) {
		top := m["top"].([]any)[:1]
		first := top[0].(map[string]any)
		first["name"], first["rank"], first["score"] = "me", 1, 0
		m["top"] = top
	})
	for _, e := range fresh.Top {
		if e.Own {
			t.Fatalf("a request without a key got an own row: %+v", e)
		}
	}
}

// playScore plays a run started with body to score correct answers and a wrong one, and returns it.
func playScore(t *testing.T, c *client, body map[string]any, score int) started {
	t.Helper()
	s := startRun(t, c, body)
	for position := range score {
		readState(t, c, s.RunID)
		answerCorrectly(t, c, s.RunID, position)
	}
	readState(t, c, s.RunID)
	answerWrong(t, c, s.RunID, score)
	return s
}

func TestMe(t *testing.T) {
	srv := newServer(t)
	c := newClient(t, srv)
	resp := c.get("/api/me")
	if cookies := resp.Header.Values("Set-Cookie"); len(cookies) != 0 {
		t.Fatalf("/api/me without a key set cookies %v", cookies)
	}
	if got := decode[me](t, resp, http.StatusOK); got != (me{}) {
		t.Fatalf("/api/me without a key = %+v, want every field null", got)
	}

	playScore(t, c, map[string]any{"name": "me"}, 1)
	got := decodeGolden[me](t, "me", c.get("/api/me"), http.StatusOK, nil)
	if got.LastName == nil || *got.LastName != "me" || got.Best == nil || *got.Best != 1 ||
		got.WorldRank == nil || *got.WorldRank < 1 || got.WorldBest == nil || *got.WorldBest != 1 {
		t.Fatalf("/api/me after a run = %+v", got)
	}

	playScore(t, c, map[string]any{"name": "again"}, 2)
	got = decode[me](t, c.get("/api/me"), http.StatusOK)
	if got.LastName == nil || *got.LastName != "again" || got.Best == nil || *got.Best != 2 ||
		got.WorldRank == nil || got.WorldBest == nil || *got.WorldBest != 2 {
		t.Fatalf("/api/me after a better run = %+v, want its name, best 2 and world best 2", got)
	}
}

func TestShare(t *testing.T) {
	srv := newServer(t)
	c := newClient(t, srv)
	shareID := finishedShare(t, c, "sharer", 1)
	path := "/api/shares/" + shareID

	resp := c.get(path)
	if cookies := resp.Header.Values("Set-Cookie"); len(cookies) != 0 {
		t.Fatalf("a share read with the sharer's key set cookies %v", cookies)
	}
	if got := decodeGolden[shared](t, "share", resp, http.StatusOK, nil); got != (shared{"sharer", 1}) {
		t.Fatalf("share = %+v, want sharer with 1", got)
	}

	for _, id := range []string{"nope", "00000000-0000-4000-8000-000000000000", playingShare(t, srv)} {
		expectError(t, c.get("/api/shares/"+id), http.StatusNotFound, "share_not_found")
	}

	hideSharer(t, shareID)
	expectError(t, c.get(path), http.StatusNotFound, "share_not_found")
}

// finishedShare plays a run of name to score with c and returns its share id.
func finishedShare(t *testing.T, c *client, name string, score int) string {
	t.Helper()
	s := playScore(t, c, map[string]any{"name": name}, score)
	res := readState(t, c, s.RunID).Result
	if res == nil {
		t.Fatal("an ended run has no result")
	}
	return res.ShareID
}

// playingShare starts a run with a new client and returns the share id of the run, still playing.
func playingShare(t *testing.T, srv *httptest.Server) string {
	t.Helper()
	playing := startRun(t, newClient(t, srv), map[string]any{"name": "playing"})
	var id string
	if err := postgres.TestPool(t).QueryRow(context.Background(),
		`SELECT share_id FROM runs WHERE id = $1`, playing.RunID).Scan(&id); err != nil {
		t.Fatalf("share id of %s: %v", playing.RunID, err)
	}
	return id
}

// hideSharer runs make hide's statement, given the share id.
func hideSharer(t *testing.T, shareID string) {
	t.Helper()
	if _, err := postgres.TestPool(t).Exec(context.Background(),
		`UPDATE runs SET hidden = true WHERE player_id IN (SELECT player_id FROM runs WHERE $1 IN (id, share_id))`,
		shareID); err != nil {
		t.Fatalf("hide sharer: %v", err)
	}
}

// setScore stores score as the score of the run behind shareID.
func setScore(t *testing.T, shareID string, score int) {
	t.Helper()
	if _, err := postgres.TestPool(t).Exec(context.Background(),
		`UPDATE runs SET score = $2 WHERE share_id = $1`, shareID, score); err != nil {
		t.Fatalf("set score of %s: %v", shareID, err)
	}
}

func TestSharePreviewImage(t *testing.T) {
	srv := newServer(t)
	t.Run("renders", func(t *testing.T) {
		for _, tt := range []struct {
			file, name, query string
			score             int
		}{
			{"latin-de.png", "Zoë", "", 7},
			{"long-en.png", "Maximiliane Schröder", "?l=en&v=1", 123},
			{"cyrillic-de.png", "Анастасия", "?l=de&v=1", 42},
		} {
			c := newClient(t, srv)
			shareID := finishedShare(t, c, tt.name, 1)
			// Playing to 123 takes minutes, so the stored score is set directly; the hide keeps it off the top list.
			t.Cleanup(func() { hideSharer(t, shareID) })
			setScore(t, shareID, tt.score)
			path := "/api/shares/" + shareID + "/preview.png"
			resp := c.get(path + tt.query)
			png := expectPreview(t, resp)
			if cookies := resp.Header.Values("Set-Cookie"); len(cookies) != 0 {
				t.Fatalf("%s: the preview image set cookies %v", tt.file, cookies)
			}
			other := "?l=en"
			if strings.Contains(tt.query, "l=en") {
				other = ""
			}
			if bytes.Equal(png, expectPreview(t, c.get(path+other))) {
				t.Fatalf("%s: %q answers the same image as %q", tt.file, other, tt.query)
			}
			if dir := os.Getenv("PREVIEW_DIR"); dir != "" {
				if err := os.MkdirAll(dir, 0o750); err != nil { //nolint:gosec // G703: PREVIEW_DIR is the developer's output directory.
					t.Fatalf("create %s: %v", dir, err)
				}
				if err := os.WriteFile(filepath.Join(dir, tt.file), png, 0o600); err != nil { //nolint:gosec // G703: as MkdirAll.
					t.Fatalf("write %s: %v", tt.file, err)
				}
			}
		}
	})
	t.Run("not_found", func(t *testing.T) {
		c := newClient(t, srv)
		hidden := finishedShare(t, c, "hidden", 1)
		hideSharer(t, hidden)
		for _, id := range []string{"nope", "00000000-0000-4000-8000-000000000000", playingShare(t, srv), hidden} {
			expectError(t, c.get("/api/shares/"+id+"/preview.png"), http.StatusNotFound, "share_not_found")
		}
	})
	t.Run("hidden_after_cache", func(t *testing.T) {
		c := newClient(t, srv)
		shareID := finishedShare(t, c, "cached", 1)
		path := "/api/shares/" + shareID + "/preview.png"
		expectPreview(t, c.get(path))
		hideSharer(t, shareID)
		expectError(t, c.get(path), http.StatusNotFound, "share_not_found")
	})
}

func TestSharePreviewPage(t *testing.T) {
	srv := newServer(t)
	for _, tt := range []struct {
		name, lang, host, origin, html, title, description, alt, locale, l string
	}{
		{"de", "de-DE,de;q=0.9", "", "https://" + strings.TrimPrefix(srv.URL, "http://"), "de",
			"Zoë fordert dich heraus: 4 in Folge", "Eigenes Spiel, gleiche Regeln. Schaffst du 5?",
			"Zoë mit 4 in Folge bei What The Flag", "de_DE", "de"},
		{"en", "en-GB", "WhAt-ThE-fLaG.de.", "https://what-the-flag.de", "en", "Zoë challenges you: 4 in a row",
			"Your own game, same rules. Can you get 5?", "Zoë with 4 in a row on What The Flag", "en_US", "en"},
	} {
		t.Run(tt.name, func(t *testing.T) {
			c := newClient(t, srv)
			shareID := finishedShare(t, c, "Zoë", 0)
			t.Cleanup(func() { hideSharer(t, shareID) })
			setScore(t, shareID, 4)
			resp := c.getPage("/api/shares/"+shareID+"/preview", tt.lang, tt.host)
			if cookies := resp.Header.Values("Set-Cookie"); len(cookies) != 0 {
				t.Fatalf("the preview page set cookies %v", cookies)
			}
			lang, metas := expectPage(t, resp, http.StatusOK)
			shareURL := tt.origin + "/s/" + shareID
			image := tt.origin + "/api/shares/" + shareID + "/preview.png?l=" + tt.l + "&v=1"
			want := map[string]string{
				"og:type": "website", "og:site_name": "What The Flag", "og:title": tt.title, "og:url": shareURL,
				"og:locale": tt.locale, "og:image": image, "og:image:type": "image/png", "og:image:width": "1200",
				"og:image:height": "630", "twitter:card": "summary_large_image", "twitter:title": tt.title,
				"twitter:image": image, "canonical": shareURL, "og:description": tt.description,
				"twitter:description": tt.description, "description": tt.description, "og:image:alt": tt.alt,
			}
			if lang != tt.html {
				t.Fatalf("lang = %q, want %q", lang, tt.html)
			}
			for k, v := range want {
				if metas[k] != v {
					t.Fatalf("%s = %q, want %q", k, metas[k], v)
				}
			}
			expectPreview(t, c.get(strings.TrimPrefix(image, tt.origin)))
		})
	}
	t.Run("not_found", func(t *testing.T) {
		c := newClient(t, srv)
		hidden := finishedShare(t, c, "hidden", 1)
		hideSharer(t, hidden)
		for _, id := range []string{"nope", "00000000-0000-4000-8000-000000000000", playingShare(t, srv), hidden} {
			_, metas := expectPage(t, c.get("/api/shares/"+id+"/preview"), http.StatusNotFound)
			if metas["og:image"] != "https://what-the-flag.de/og.png" || metas["og:title"] != "What The Flag" {
				t.Fatalf("%s: og:image %q, og:title %q, want the generic page", id, metas["og:image"], metas["og:title"])
			}
		}
	})
}

// expectPage checks a preview page answer's status, headers and noindex. It returns the page's lang and
// its metas by property or name, with the canonical link's href as "canonical".
func expectPage(t *testing.T, resp *http.Response, status int) (string, map[string]string) {
	t.Helper()
	defer func() { _ = resp.Body.Close() }()
	if resp.StatusCode != status {
		t.Fatalf("status = %d, want %d", resp.StatusCode, status)
	}
	if got := resp.Header.Get("Content-Type"); got != "text/html; charset=utf-8" {
		t.Fatalf("Content-Type = %q, want text/html; charset=utf-8", got)
	}
	if got := resp.Header.Get("Cache-Control"); got != "no-cache" {
		t.Fatalf("Cache-Control = %q, want no-cache", got)
	}
	doc, err := html.Parse(resp.Body)
	if err != nil {
		t.Fatalf("parse page: %v", err)
	}
	lang, metas := "", map[string]string{}
	for n := range doc.Descendants() {
		if n.Type != html.ElementNode {
			continue
		}
		attr := map[string]string{}
		for _, a := range n.Attr {
			attr[a.Key] = a.Val
		}
		switch {
		case n.DataAtom == atom.Html:
			lang = attr["lang"]
		case n.DataAtom == atom.Meta && attr["property"] != "":
			metas[attr["property"]] = attr["content"]
		case n.DataAtom == atom.Meta && attr["name"] != "":
			metas[attr["name"]] = attr["content"]
		case n.DataAtom == atom.Link && attr["rel"] == "canonical":
			metas["canonical"] = attr["href"]
		}
	}
	if metas["robots"] != "noindex" {
		t.Fatalf("robots = %q, want noindex", metas["robots"])
	}
	return lang, metas
}

// expectPreview checks a preview image answer: 200, a 1200×630 PNG under 300 000 bytes, cacheable for an hour.
// It returns the PNG.
func expectPreview(t *testing.T, resp *http.Response) []byte {
	t.Helper()
	defer func() { _ = resp.Body.Close() }()
	body, err := io.ReadAll(resp.Body)
	if err != nil {
		t.Fatalf("read body: %v", err)
	}
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("status = %d, want 200; body %s", resp.StatusCode, body)
	}
	if got := resp.Header.Get("Content-Type"); got != "image/png" {
		t.Fatalf("Content-Type = %q, want image/png", got)
	}
	if got := resp.Header.Get("Cache-Control"); got != "public, max-age=3600" {
		t.Fatalf("Cache-Control = %q, want public, max-age=3600", got)
	}
	if len(body) >= 300000 {
		t.Fatalf("preview has %d bytes, want under 300000", len(body))
	}
	cfg, format, err := image.DecodeConfig(bytes.NewReader(body))
	if err != nil || format != "png" || cfg.Width != 1200 || cfg.Height != 630 {
		t.Fatalf("preview = %s %d×%d (%v), want a 1200×630 png", format, cfg.Width, cfg.Height, err)
	}
	return body
}

func TestBestPrevious(t *testing.T) {
	c := newClient(t, newServer(t))
	first := playScore(t, c, map[string]any{"name": "best"}, 1)
	if res := readState(t, c, first.RunID).Result; res == nil || res.Best != (best{Score: 1, IsNew: true}) {
		t.Fatalf("first result = %+v, want best 1, new, no previous", res)
	}
	second := playScore(t, c, map[string]any{"name": "best"}, 0)
	res := readState(t, c, second.RunID).Result
	if res == nil || res.Best.Score != 1 || res.Best.IsNew || res.Best.Previous == nil || *res.Best.Previous != 1 {
		t.Fatalf("lower second result = %+v, want best 1, not new, previous 1", res)
	}
}

func TestRateLimit(t *testing.T) {
	srv := newServer(t)
	c := newClient(t, srv)
	for i := range 60 {
		if resp := c.post("/api/runs", map[string]any{"name": "limit"}); resp.StatusCode != http.StatusCreated {
			t.Fatalf("start %d: status %d, want 201", i+1, resp.StatusCode)
		} else {
			_ = resp.Body.Close()
		}
	}
	resp := c.post("/api/runs", map[string]any{"name": "limit"})
	if retry, err := strconv.Atoi(resp.Header.Get("Retry-After")); err != nil || retry < 1 {
		t.Fatalf("Retry-After = %q, want whole seconds", resp.Header.Get("Retry-After"))
	}
	expectError(t, resp, http.StatusTooManyRequests, "rate_limited")
	startRun(t, newClient(t, srv), map[string]any{"name": "other"})
}

func TestReadRateLimit(t *testing.T) {
	srv := newServer(t)
	c := newClient(t, srv)
	s := playScore(t, c, map[string]any{"name": "reader"}, 0)
	res := readState(t, c, s.RunID).Result
	if res == nil {
		t.Fatal("an ended run has no result")
	}
	// The leaderboard, me and share reads share one bucket: a burst of 120, then one more read every 500 ms.
	paths := []string{"/api/leaderboard", "/api/me", "/api/shares/" + res.ShareID}
	for i := 0; ; i++ {
		resp := c.get(paths[i%len(paths)])
		if resp.StatusCode == http.StatusOK {
			_ = resp.Body.Close()
			if i >= 160 {
				t.Fatalf("%d reads allowed, want a refusal after the burst of 120", i+1)
			}
			continue
		}
		if i < 120 {
			t.Fatalf("read %d: status %d, want 200 within the burst", i+1, resp.StatusCode)
		}
		if retry, err := strconv.Atoi(resp.Header.Get("Retry-After")); err != nil || retry < 1 {
			t.Fatalf("Retry-After = %q, want whole seconds", resp.Header.Get("Retry-After"))
		}
		expectError(t, resp, http.StatusTooManyRequests, "rate_limited")
		break
	}
	decodeQuiz[leaderboard](t, newClient(t, srv).get(paths[0]), http.StatusOK)
}

func TestPreviewRateLimit(t *testing.T) {
	srv := newServer(t)
	c := newClient(t, srv)
	shareID := finishedShare(t, c, "crawled", 0)
	// The image and the page share the preview bucket: a burst of 240, then one more request every 250 ms.
	paths := []string{"/api/shares/" + shareID + "/preview.png", "/api/shares/" + shareID + "/preview"}
	for i := 0; ; i++ {
		resp := c.get(paths[i%len(paths)])
		if resp.StatusCode == http.StatusOK {
			_ = resp.Body.Close()
			if i >= 480 {
				t.Fatalf("%d previews allowed, want a refusal after the burst of 240", i+1)
			}
			continue
		}
		if i < 240 {
			t.Fatalf("preview %d: status %d, want 200 within the burst", i+1, resp.StatusCode)
		}
		if retry, err := strconv.Atoi(resp.Header.Get("Retry-After")); err != nil || retry < 1 {
			t.Fatalf("Retry-After = %q, want whole seconds", resp.Header.Get("Retry-After"))
		}
		expectError(t, resp, http.StatusTooManyRequests, "rate_limited")
		break
	}
	if got := decode[shared](t, c.get("/api/shares/"+shareID), http.StatusOK); got != (shared{"crawled", 0}) {
		t.Fatalf("share after the preview bucket ran dry = %+v, want crawled with 0", got)
	}
}
