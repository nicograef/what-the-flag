//go:build integration

package contract

import (
	"bytes"
	"encoding/json"
	"io"
	"net/http"
	"reflect"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/google/uuid"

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
	GraceMs  int64     `json:"graceMs"`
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

// catalogue is the embedded catalogue, parsed once.
var catalogue = sync.OnceValues(country.Load)

// poolCodes is the set of pool country codes.
func poolCodes() (map[string]bool, error) {
	cat, err := catalogue()
	if err != nil {
		return nil, err
	}
	codes := map[string]bool{}
	for _, c := range cat.Pool() {
		codes[c.Code] = true
	}
	return codes, nil
}

// correctOption reads the correct option of a run's question at position from the database.
func correctOption(t *testing.T, runID string, position int) int {
	t.Helper()
	var correct int
	err := postgres.TestPool(t).QueryRow(t.Context(), `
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
	tag, err := postgres.TestPool(t).Exec(t.Context(), `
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
	t.Helper()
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
	cat, err := catalogue()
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

// startCardRun calls start until quiz.PickDidYouKnow gives code a phrase card for the run, or a fact card when
// phrases is false, so a golden of a run missed on code holds that kind of card.
func startCardRun(t *testing.T, code string, phrases bool, start func() started) started {
	t.Helper()
	target := poolCountry(t, code)
	for range 32 {
		s := start()
		card := quiz.PickDidYouKnow(target, quiz.RunID(uuid.MustParse(s.RunID)))
		if card != nil && (phrases && card.Phrases != nil || !phrases && card.Fact != nil) {
			return s
		}
	}
	t.Fatalf("32 runs drew no card of the asked kind for %s", code)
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
	tag, err := postgres.TestPool(t).Exec(t.Context(),
		`UPDATE run_answers SET served_at = served_at - interval '1 second' WHERE run_id = $1 AND position = $2`,
		runID, position)
	if err != nil || tag.RowsAffected() != 1 {
		t.Fatalf("age question %d of %s: %v, %d rows", position, runID, err, tag.RowsAffected())
	}
}

func TestRun(t *testing.T) {
	c := newClient(t, newServer(t))
	s := startCardRun(t, "DE", false, func() started {
		return decodeGolden[started](t, "start", c.post("/api/runs", map[string]any{"name": "  Ada   Lovelace "}),
			http.StatusCreated, nil)
	})

	checkFirstState(t, c, s.RunID)
	pinQuestion(t, s.RunID, 0, "flag_name", "", "DE")
	decodeGolden[runState](t, "run-playing", c.get("/api/runs/"+s.RunID), http.StatusOK, nil)
	answerFirstTwo(t, c, s.RunID)

	pinQuestion(t, s.RunID, 2, "regional_language_name", "hsb", "DE")
	right, wrong := 0, 1
	want := outcome{Position: 2, ChosenOption: &wrong, CorrectOption: right, Finished: true, Score: 2}
	got := decodeGolden[outcome](t, "outcome-wrong",
		c.post("/api/runs/"+s.RunID+"/answers", answerBody{2, &wrong}), http.StatusOK, nil)
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("wrong answer = %+v, want %+v", got, want)
	}
	if got := answer(t, c, s.RunID, 2, &right); !reflect.DeepEqual(got, want) {
		t.Fatalf("repeat answer = %+v, want the stored %+v", got, want)
	}

	end := decodeGolden[runState](t, "run-finished", c.get("/api/runs/"+s.RunID), http.StatusOK, pinFactCard(t))
	checkFinishedRun(t, end, right, wrong)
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

// checkFirstState checks the first two reads of a fresh run of Ada Lovelace: both serve the question at 0.
func checkFirstState(t *testing.T, c *client, runID string) {
	t.Helper()
	st := readState(t, c, runID)
	if st.ID != runID || st.Name != "Ada Lovelace" || st.Status != "playing" ||
		st.Score != 0 || st.Result != nil || st.Question == nil || st.Question.Position != 0 {
		t.Fatalf("first state = %+v", st)
	}
	if want := st.ServerNow.Add(quiz.Limit); st.Question.Deadline.After(want) || st.Question.Deadline.Before(st.ServerNow) {
		t.Fatalf("deadline %v not within 15 s of serving at %v", st.Question.Deadline, st.ServerNow)
	}
	if again := readState(t, c, runID); again.Question == nil || *again.Question != *st.Question {
		t.Fatalf("second read = %+v, want the served question %+v", again.Question, st.Question)
	}
}

// answerFirstTwo answers positions 0 and 1 correctly, the first against its golden, and checks each serves the next.
func answerFirstTwo(t *testing.T, c *client, runID string) {
	t.Helper()
	for position := range 2 {
		var got outcome
		if position == 0 {
			ageServed(t, runID, 0)
			got = decodeGolden[outcome](t, "outcome-correct", c.post("/api/runs/"+runID+"/answers",
				answerBody{0, new(correctOption(t, runID, 0))}), http.StatusOK, nil)
		} else {
			got = answerCorrectly(t, c, runID, position)
		}
		if !got.Correct || got.Finished || got.Score != position+1 || got.Position != position {
			t.Fatalf("correct answer at %d = %+v", position, got)
		}
		if next := readState(t, c, runID); next.Question == nil || next.Question.Position != position+1 {
			t.Fatalf("after answer %d: question = %+v", position, next.Question)
		}
	}
}

// checkFinishedRun checks a run that ended with score 2 on option wrong of the question at 2, whose answer is right.
func checkFinishedRun(t *testing.T, end runState, right, wrong int) {
	t.Helper()
	if end.Status != "finished" || end.Question != nil || end.Result == nil ||
		end.Result.Score != 2 || end.Result.EndReason != "wrong" || end.Result.Last == nil ||
		end.Result.GlobalRank < 1 || end.Result.ShareID == "" {
		t.Fatalf("final state = %+v", end)
	}
	if last := end.Result.Last; last.Position != 2 || last.CorrectOption != right ||
		last.ChosenOption == nil || *last.ChosenOption != wrong {
		t.Fatalf("last = %+v, want position 2, correct %d, chosen %d", last, right, wrong)
	}
}

func TestTimeout(t *testing.T) {
	c := newClient(t, newServer(t))

	t.Run("null answer", func(t *testing.T) {
		s := startCardRun(t, "DE", false, func() started { return startRun(t, c, map[string]any{"name": "silent"}) })
		readState(t, c, s.RunID)
		pinQuestion(t, s.RunID, 0, "flag_name", "", "DE")
		got := decodeGolden[outcome](t, "outcome-timeout",
			c.post("/api/runs/"+s.RunID+"/answers", answerBody{0, nil}), http.StatusOK, nil)
		if want := (outcome{TimedOut: true, Finished: true}); !reflect.DeepEqual(got, want) {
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
		if _, err := postgres.TestPool(t).Exec(t.Context(),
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
	err := postgres.TestPool(t).QueryRow(t.Context(), `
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
	c := newClient(t, newServer(t))
	s := startCardRun(t, "HU", true, func() started { return startRun(t, c, map[string]any{"name": "phrases"}) })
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
func answerWrong(t *testing.T, c *client, runID string, position int) {
	t.Helper()
	answer(t, c, runID, position, new((correctOption(t, runID, position)+1)%4))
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
		if err := postgres.TestPool(t).QueryRow(t.Context(),
			`SELECT from_share FROM runs WHERE id = $1`, s.RunID).Scan(&fromShare); err != nil {
			t.Fatalf("from_share of %s: %v", s.RunID, err)
		}
		if fromShare != tt.want {
			t.Fatalf("start %v stored from_share %t, want %t", tt.body, fromShare, tt.want)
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
