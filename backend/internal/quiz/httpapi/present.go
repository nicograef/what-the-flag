package httpapi

import (
	"fmt"
	"slices"
	"time"

	"github.com/google/uuid"

	"github.com/nicograef/what-the-flag/internal/country"
	"github.com/nicograef/what-the-flag/internal/quiz"
)

// presenter turns core values into wire values. No wire value holds an alpha-2 code:
// a country travels as its flag key or its name or capital label, an attribute code as its label.
type presenter struct {
	cat       quiz.Catalogue
	pool      []country.Country
	countries map[string]*country.Country
}

func newPresenter(cat quiz.Catalogue) *presenter {
	pool := cat.Pool()
	countries := make(map[string]*country.Country, len(pool))
	for i := range pool {
		countries[pool[i].Code] = &pool[i]
	}
	return &presenter{cat: cat, pool: pool, countries: countries}
}

// item is a prompt or an option: {"kind":"flag","flagKey"} or {"kind":"text","text":{"de","en"}}.
type item struct {
	Kind    string         `json:"kind"`
	FlagKey string         `json:"flagKey,omitempty"`
	Text    *country.Names `json:"text,omitempty"`
}

type runState struct {
	ID        uuid.UUID `json:"id"`
	Name      string    `json:"name"`
	Status    string    `json:"status"`
	Score     int       `json:"score"`
	ServerNow time.Time `json:"serverNow"`
	Question  *question `json:"question"`
	Result    *result   `json:"result"`
}

// shown is a question as a player sees it: the target and the correct index stay out.
type shown struct {
	Position int     `json:"position"`
	Type     string  `json:"type"`
	Prompt   item    `json:"prompt"`
	Options  [4]item `json:"options"`
}

type question struct {
	shown
	Deadline time.Time `json:"deadline"`
	LimitMs  int64     `json:"limitMs"`
	GraceMs  int64     `json:"graceMs"`
}

type result struct {
	Score     int    `json:"score"`
	EndReason string `json:"endReason"`
	Last      missed `json:"last"`
	Fact      fact   `json:"fact"`
	// DidYouKnow is present when the target has shipped content.
	DidYouKnow *didYouKnow `json:"didYouKnow,omitempty"`
	GlobalRank int         `json:"globalRank"`
	Best       best        `json:"best"`
	ShareID    uuid.UUID   `json:"shareId"`
}

// didYouKnow is the did-you-know card. Kind "fact" sets Text; kind "phrases" sets Language, Lang, Dir and Words.
// The item id stays off the wire.
type didYouKnow struct {
	Kind     string         `json:"kind"`
	Text     country.Names  `json:"text,omitzero"`
	Language country.Names  `json:"language,omitzero"`
	Lang     string         `json:"lang,omitempty"`
	Dir      string         `json:"dir,omitempty"`
	Words    []country.Word `json:"words,omitempty"`
	Source   country.Source `json:"source"`
}

// fact is what the learning card shows about a missed question's target. Languages are the official ones and
// currencies their units.
type fact struct {
	Name       country.Names   `json:"name"`
	Flag       string          `json:"flag"`
	Capital    country.Names   `json:"capital"`
	Region     country.Names   `json:"region"`
	Languages  []country.Names `json:"languages"`
	Currencies []country.Names `json:"currencies"`
	// CallingCode is null for a country excluded from calling-code questions.
	CallingCode *string `json:"callingCode"`
	// Neighbours lists the land neighbours in borders order, blocked borders left out.
	Neighbours []country.Names `json:"neighbours"`
	// ChosenCountry is the picked option's country and ChosenFlag its flag key, both null where quiz.ChosenCountry finds none.
	ChosenCountry *country.Names `json:"chosenCountry"`
	ChosenFlag    *string        `json:"chosenFlag"`
	// CorrectFlag is the correct option's flag key where that option is a country other than the target, else null.
	CorrectFlag *string `json:"correctFlag"`
	// Holders, only for a regional-language prompt, lists the countries where its language is official or regional.
	Holders []country.Names `json:"holders,omitempty"`
}

type best struct {
	Score    int  `json:"score"`
	IsNew    bool `json:"isNew"`
	Previous *int `json:"previous"`
}

// entry is a leaderboard row; own is present only on the requester's row.
type entry struct {
	Rank  int    `json:"rank"`
	Name  string `json:"name"`
	Score int    `json:"score"`
	Own   bool   `json:"own,omitempty"`
}

type missed struct {
	shown
	CorrectOption int  `json:"correctOption"`
	ChosenOption  *int `json:"chosenOption"`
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

func (p *presenter) state(st quiz.RunState) (runState, error) {
	out := runState{
		ID:        uuid.UUID(st.ID),
		Name:      st.Name,
		Status:    "playing",
		Score:     st.Score,
		ServerNow: st.Now,
	}
	if st.Question != nil {
		q, err := p.shown(st.Question.Position, st.Question.Question)
		if err != nil {
			return runState{}, err
		}
		out.Question = &question{shown: q, Deadline: st.Question.Deadline, LimitMs: quiz.Limit.Milliseconds(),
			GraceMs: quiz.Grace.Milliseconds()}
	}
	if st.Result != nil {
		out.Status = "finished"
		res, err := p.result(st.ID, st.Result)
		if err != nil {
			return runState{}, err
		}
		out.Result = res
	}
	return out, nil
}

// result presents a finished run's result; the run id picks its did-you-know card.
func (p *presenter) result(id quiz.RunID, r *quiz.Result) (*result, error) {
	last := &r.Last
	q, err := p.shown(last.Position, last.Question)
	if err != nil {
		return nil, err
	}
	out := &result{
		Score:      r.Score,
		EndReason:  string(r.EndReason),
		Last:       missed{shown: q, CorrectOption: last.Question.Correct, ChosenOption: last.Chosen},
		GlobalRank: r.GlobalRank,
		Best:       best{Score: r.Best.Score, IsNew: r.Best.IsNew, Previous: r.Best.Previous},
		ShareID:    uuid.UUID(r.ShareID),
	}
	f, err := p.fact(last)
	if err != nil {
		return nil, err
	}
	out.Fact = *f
	if card := quiz.PickDidYouKnow(p.countries[last.Question.Target], id); card != nil {
		if out.DidYouKnow, err = p.didYouKnow(card); err != nil {
			return nil, err
		}
	}
	return out, nil
}

// didYouKnow presents a did-you-know card; a phrase set's language comes from the catalogue.
func (p *presenter) didYouKnow(card *quiz.DidYouKnow) (*didYouKnow, error) {
	if f := card.Fact; f != nil {
		return &didYouKnow{Kind: "fact", Text: f.Text, Source: f.Source}, nil
	}
	set := card.Phrases
	language, ok := p.cat.Label(country.LabelLanguage, set.Language)
	if !ok {
		return nil, fmt.Errorf("no %s label for %q", country.LabelLanguage, set.Language)
	}
	return &didYouKnow{Kind: "phrases", Language: language, Lang: set.Lang, Dir: set.Dir, Words: set.Words, Source: set.Source}, nil
}

// fact presents the learning-card facts of a missed question, all from the catalogue.
func (p *presenter) fact(last *quiz.Missed) (*fact, error) {
	q := last.Question
	target, ok := p.countries[q.Target]
	if !ok {
		return nil, fmt.Errorf("unknown target %q", q.Target)
	}
	f := &fact{Name: target.Name, Flag: target.FlagKey, Capital: target.Capital}
	region, err := p.labels(country.LabelRegion, []string{target.Region})
	if err != nil {
		return nil, err
	}
	f.Region = region[0]
	if f.Languages, err = p.labels(country.LabelLanguage, target.Languages); err != nil {
		return nil, err
	}
	if f.Currencies, err = p.labels(country.LabelCurrency, target.Currencies); err != nil {
		return nil, err
	}
	if target.CallingCode != "" {
		f.CallingCode = &target.CallingCode
	}
	f.Neighbours = make([]country.Names, len(target.Borders))
	for i, code := range target.Borders {
		n, ok := p.countries[code]
		if !ok {
			return nil, fmt.Errorf("unknown neighbour %q", code)
		}
		f.Neighbours[i] = n.Name
	}
	if c := quiz.ChosenCountry(p.pool, q, last.Chosen); c != nil {
		f.ChosenCountry = &c.Name
		f.ChosenFlag = &c.FlagKey
	}
	if c := quiz.CorrectCountry(p.pool, q); c != nil {
		f.CorrectFlag = &c.FlagKey
	}
	if q.Type.Prompt == quiz.AttrRegionalLanguage {
		f.Holders = holders(p.pool, q.Prompt)
	}
	return f, nil
}

// labels presents attribute codes of kind by their labels.
func (p *presenter) labels(kind country.LabelKind, codes []string) ([]country.Names, error) {
	out := make([]country.Names, len(codes))
	for i, code := range codes {
		n, ok := p.cat.Label(kind, code)
		if !ok {
			return nil, fmt.Errorf("no %s label for %q", kind, code)
		}
		out[i] = n
	}
	return out, nil
}

// holders returns the names of the pool countries where language is official or regional.
func holders(pool []country.Country, language string) []country.Names {
	var out []country.Names
	for i := range pool {
		if c := &pool[i]; slices.Contains(c.Languages, language) || slices.Contains(c.RegionalLanguages, language) {
			out = append(out, c.Name)
		}
	}
	return out
}

// shown presents question q at position.
func (p *presenter) shown(position int, q quiz.Question) (shown, error) {
	target, ok := p.countries[q.Target]
	if !ok {
		return shown{}, fmt.Errorf("unknown target %q", q.Target)
	}
	out := shown{Position: position, Type: q.Type.ID()}
	var err error
	if q.Prompt != "" {
		out.Prompt, err = p.label(q.Type.Prompt.LabelKind(), q.Prompt)
	} else {
		out.Prompt, err = countryItem(target, q.Type.Prompt)
	}
	if err != nil {
		return shown{}, err
	}
	for i, code := range q.Options {
		if out.Options[i], err = p.option(q.Type.Answer, code); err != nil {
			return shown{}, err
		}
	}
	return out, nil
}

// option presents an option: an attribute code by its label, a country by the answer attribute.
func (p *presenter) option(a quiz.Attr, code string) (item, error) {
	if kind := a.LabelKind(); kind != "" {
		return p.label(kind, code)
	}
	c, ok := p.countries[code]
	if !ok {
		return item{}, fmt.Errorf("unknown option country %q", code)
	}
	return countryItem(c, a)
}

// label presents an attribute code by its label.
func (p *presenter) label(kind country.LabelKind, code string) (item, error) {
	names, ok := p.cat.Label(kind, code)
	if !ok {
		return item{}, fmt.Errorf("no %s label for %q", kind, code)
	}
	return textItem(names), nil
}

// countryItem presents a country by a country-valued attribute.
func countryItem(c *country.Country, a quiz.Attr) (item, error) {
	switch a {
	case quiz.AttrFlag:
		return item{Kind: "flag", FlagKey: c.FlagKey}, nil
	case quiz.AttrName, quiz.AttrNeighbour:
		return textItem(c.Name), nil
	case quiz.AttrCapital:
		return textItem(c.Capital), nil
	case quiz.AttrRegion, quiz.AttrLanguage, quiz.AttrCurrency, quiz.AttrRegionalLanguage, quiz.AttrCallingCode:
	}
	return item{}, fmt.Errorf("attribute %q does not identify a country", a)
}

func textItem(n country.Names) item {
	return item{Kind: "text", Text: &n}
}

func presentOutcome(o quiz.Outcome) outcome {
	return outcome{
		Position:      o.Position,
		Correct:       o.Correct,
		TimedOut:      o.TimedOut,
		ChosenOption:  o.ChosenOption,
		CorrectOption: o.CorrectOption,
		Finished:      o.Finished,
		Score:         o.Score,
	}
}

func presentEntries(es []quiz.Entry) []entry {
	out := make([]entry, len(es))
	for i, e := range es {
		out[i] = entry{Rank: e.Rank, Name: e.Name, Score: e.Score, Own: e.Own}
	}
	return out
}
