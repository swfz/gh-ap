package main

import (
	"bytes"
	"log"
	"os"
	"reflect"
	"slices"
	"strings"
	"testing"

	"github.com/AlecAivazis/survey/v2"
	"github.com/AlecAivazis/survey/v2/core"
)

func TestProjectOptionNames(t *testing.T) {
	tests := []struct {
		name        string
		projects    []Project
		wantNames   []string
		wantMissing int
	}{
		{
			name:        "空のリスト",
			projects:    []Project{},
			wantNames:   []string{},
			wantMissing: 0,
		},
		{
			name: "タイトルを順に並べる",
			projects: []Project{
				{Title: "Alpha", Id: "p1", Type: "UserProject"},
				{Title: "Beta", Id: "p2", Type: "OrganizationProject"},
			},
			wantNames:   []string{"Alpha", "Beta"},
			wantMissing: 0,
		},
		{
			name: "Id が空のプロジェクトを数える",
			projects: []Project{
				{Title: "Alpha", Id: ""},
				{Title: "Beta", Id: "p2"},
				{Title: "Gamma", Id: ""},
			},
			wantNames:   []string{"Alpha", "Beta", "Gamma"},
			wantMissing: 2,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			names, missing := projectOptionNames(tt.projects)
			if !reflect.DeepEqual(names, tt.wantNames) {
				t.Errorf("names: got %v, want %v", names, tt.wantNames)
			}
			if missing != tt.wantMissing {
				t.Errorf("missing: got %d, want %d", missing, tt.wantMissing)
			}
		})
	}
}

func TestProjectDescription(t *testing.T) {
	projects := []Project{
		{Title: "Alpha", Id: "p1", Type: "UserProject"},
		{Title: "Beta", Id: "p2", Type: "OrganizationProject"},
	}
	description := projectDescription(projects)

	if got := description("Alpha", 0); got != "UserProject" {
		t.Errorf("index 0: got %q", got)
	}
	if got := description("Beta", 1); got != "OrganizationProject" {
		t.Errorf("index 1: got %q", got)
	}
}

func TestContentNumberOptions(t *testing.T) {
	tests := []struct {
		name     string
		contents []Content
		want     []string
	}{
		{name: "空のリスト", contents: []Content{}, want: []string{}},
		{
			name:     "番号を文字列にする",
			contents: []Content{{Number: 12, Title: "a"}, {Number: 3, Title: "b"}},
			want:     []string{"12", "3"},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := contentNumberOptions(tt.contents); !reflect.DeepEqual(got, tt.want) {
				t.Errorf("got %v, want %v", got, tt.want)
			}
		})
	}
}

func TestContentDescription(t *testing.T) {
	contents := []Content{{Number: 1, Title: "Fix bug"}, {Number: 2, Title: "Add feature"}}
	description := contentDescription(contents)

	if got := description("1", 0); got != "Fix bug" {
		t.Errorf("index 0: got %q", got)
	}
	if got := description("2", 1); got != "Add feature" {
		t.Errorf("index 1: got %q", got)
	}
}

func TestContentFilter(t *testing.T) {
	contents := []Content{{Number: 1, Title: "Fix login bug"}, {Number: 2, Title: "Add feature"}}
	filter := contentFilter(contents)

	tests := []struct {
		name        string
		filterValue string
		optValue    string
		optIndex    int
		want        bool
	}{
		{name: "タイトルに部分一致", filterValue: "login", optValue: "1", optIndex: 0, want: true},
		{name: "タイトルに一致しない", filterValue: "login", optValue: "2", optIndex: 1, want: false},
		{name: "番号ではなくタイトルで判定する", filterValue: "2", optValue: "2", optIndex: 1, want: false},
		{name: "大文字小文字を区別する", filterValue: "fix", optValue: "1", optIndex: 0, want: false},
		{name: "空文字は全て一致", filterValue: "", optValue: "2", optIndex: 1, want: true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := filter(tt.filterValue, tt.optValue, tt.optIndex); got != tt.want {
				t.Errorf("got %v, want %v", got, tt.want)
			}
		})
	}
}

func TestSelectOptionNames(t *testing.T) {
	tests := []struct {
		name    string
		options []Option
		want    []string
	}{
		{name: "空のリスト", options: []Option{}, want: []string{}},
		{
			name:    "名前を順に並べる",
			options: []Option{{Id: "Skip", Name: "Skip This Question."}, {Id: "opt-1", Name: "Done"}},
			want:    []string{"Skip This Question.", "Done"},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := selectOptionNames(tt.options); !reflect.DeepEqual(got, tt.want) {
				t.Errorf("got %v, want %v", got, tt.want)
			}
		})
	}
}

func TestValidateDate(t *testing.T) {
	tests := []struct {
		name    string
		value   string
		wantErr bool
	}{
		{name: "YYYY-MM-DD", value: "2026-10-21", wantErr: false},
		{name: "空文字は未入力として許可", value: "", wantErr: false},
		{name: "スラッシュ区切り", value: "2026/10/21", wantErr: true},
		{name: "存在しない日付", value: "2026-02-30", wantErr: true},
		{name: "日付でない文字列", value: "tomorrow", wantErr: true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := validateDate(tt.value)
			if (err != nil) != tt.wantErr {
				t.Fatalf("err: got %v, wantErr %v", err, tt.wantErr)
			}
			if err != nil && err.Error() != "Please format it like this '2006-01-02'." {
				t.Errorf("error message: got %q", err.Error())
			}
		})
	}
}

func TestValidateNumber(t *testing.T) {
	tests := []struct {
		name    string
		value   string
		wantErr bool
	}{
		{name: "整数", value: "3", wantErr: false},
		{name: "小数", value: "1.5", wantErr: false},
		{name: "負数", value: "-2", wantErr: false},
		{name: "空文字", value: "", wantErr: true},
		{name: "数値でない文字列", value: "abc", wantErr: true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := validateNumber(tt.value)
			if (err != nil) != tt.wantErr {
				t.Fatalf("err: got %v, wantErr %v", err, tt.wantErr)
			}
			if err != nil && err.Error() != "Value is Int or Float." {
				t.Errorf("error message: got %q", err.Error())
			}
		})
	}
}

// promptAnswer は survey の代わりに、入力値の列からプロンプトの種類に応じた回答を作る。
// 検証に通らない入力は survey と同じく捨てて、次の入力を使う
func promptAnswer(t *testing.T, prompt survey.Prompt, validate survey.Validator, inputs []string) interface{} {
	t.Helper()
	for _, input := range inputs {
		if validate != nil && validate(input) != nil {
			continue
		}
		sel, ok := prompt.(*survey.Select)
		if !ok {
			return input
		}
		index := slices.Index(sel.Options, input)
		if index < 0 {
			t.Fatalf("%q is not in options %v", input, sel.Options)
		}
		return survey.OptionAnswer{Value: input, Index: index}
	}
	t.Fatalf("no valid input in %v", inputs)
	return nil
}

// stubSurvey は survey の呼び出しを inputs での回答に差し替え、表示されたプロンプトを記録する
func stubSurvey(t *testing.T, inputs ...string) *[]survey.Prompt {
	t.Helper()
	prompts := &[]survey.Prompt{}
	originalAsk, originalAskOne := surveyAsk, surveyAskOne
	t.Cleanup(func() { surveyAsk, surveyAskOne = originalAsk, originalAskOne })

	surveyAsk = func(qs []*survey.Question, response interface{}, _ ...survey.AskOpt) error {
		for _, q := range qs {
			*prompts = append(*prompts, q.Prompt)
			if err := core.WriteAnswer(response, q.Name, promptAnswer(t, q.Prompt, q.Validate, inputs)); err != nil {
				return err
			}
		}
		return nil
	}
	surveyAskOne = func(p survey.Prompt, response interface{}, _ ...survey.AskOpt) error {
		*prompts = append(*prompts, p)
		return core.WriteAnswer(response, "", promptAnswer(t, p, nil, inputs))
	}
	return prompts
}

func onlySelect(t *testing.T, prompts []survey.Prompt) *survey.Select {
	t.Helper()
	if len(prompts) != 1 {
		t.Fatalf("prompts: got %d, want 1", len(prompts))
	}
	sel, ok := prompts[0].(*survey.Select)
	if !ok {
		t.Fatalf("prompt: got %T, want *survey.Select", prompts[0])
	}
	return sel
}

func TestAskOneProjectId(t *testing.T) {
	tests := []struct {
		name         string
		projects     []Project
		input        string
		want         string
		wantWarnings int
	}{
		{
			name:     "選択したプロジェクトの Id を返す",
			projects: []Project{{Id: "PVT_1", Title: "first", Type: "User"}, {Id: "PVT_2", Title: "second", Type: "Organization"}},
			input:    "second",
			want:     "PVT_2",
		},
		{
			name:         "Id が無いプロジェクトの数だけ権限の警告を出す",
			projects:     []Project{{Title: "no id 1"}, {Id: "PVT_1", Title: "first"}, {Title: "no id 2"}},
			input:        "first",
			want:         "PVT_1",
			wantWarnings: 2,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			prompts := stubSurvey(t, tt.input)
			var logs bytes.Buffer
			log.SetOutput(&logs)
			t.Cleanup(func() { log.SetOutput(os.Stderr) })

			if got := askOneProjectId(tt.projects); got != tt.want {
				t.Errorf("got %q, want %q", got, tt.want)
			}
			if got := strings.Count(logs.String(), "[Warning]"); got != tt.wantWarnings {
				t.Errorf("warnings: got %d, want %d", got, tt.wantWarnings)
			}
			sel := onlySelect(t, *prompts)
			if sel.Message != "Choose a Project" {
				t.Errorf("message: got %q", sel.Message)
			}
			if got := sel.Description("", 0); got != tt.projects[0].Type {
				t.Errorf("description: got %q, want %q", got, tt.projects[0].Type)
			}
		})
	}
}

func TestAskOneContentType(t *testing.T) {
	prompts := stubSurvey(t, "Issue")

	if got := askOneContentType([]string{"Current PullRequest", "PullRequest", "Issue"}); got != "Issue" {
		t.Errorf("got %q, want %q", got, "Issue")
	}
	sel := onlySelect(t, *prompts)
	if sel.Message != "Choose a Item Type" {
		t.Errorf("message: got %q", sel.Message)
	}
	if sel.Default != "Current PullRequest" {
		t.Errorf("default: got %v, want first item", sel.Default)
	}
}

func TestAskContentNumber(t *testing.T) {
	contents := []Content{{Number: 12, Title: "fix bug"}, {Number: 34, Title: "add feature"}}
	prompts := stubSurvey(t, "34")

	if got := askContentNumber("Issue", contents); got != "34" {
		t.Errorf("got %q, want %q", got, "34")
	}
	sel := onlySelect(t, *prompts)
	if sel.Message != "Issue Number" {
		t.Errorf("message: got %q", sel.Message)
	}
	if got := sel.Description("34", 1); got != "add feature" {
		t.Errorf("description: got %q", got)
	}
	// 番号ではなくタイトルで絞り込める
	if !sel.Filter("feature", "34", 1) || sel.Filter("feature", "12", 0) {
		t.Error("filter should match by title")
	}
}

func TestAskTextFieldValue(t *testing.T) {
	for _, input := range []string{"some text", ""} {
		t.Run(input, func(t *testing.T) {
			prompts := stubSurvey(t, input)
			if got := askTextFieldValue("Note"); got != input {
				t.Errorf("got %q, want %q", got, input)
			}
			want := []survey.Prompt{&survey.Input{Message: "Note"}}
			if !reflect.DeepEqual(*prompts, want) {
				t.Errorf("prompts: got %+v, want %+v", *prompts, want)
			}
		})
	}
}

func TestAskDateFieldValue(t *testing.T) {
	tests := []struct {
		name   string
		inputs []string
		want   string
	}{
		{name: "日付", inputs: []string{"2026-10-21"}, want: "2026-10-21"},
		{name: "未入力", inputs: []string{""}, want: ""},
		{name: "形式が違う入力は受け付けず再入力の値を返す", inputs: []string{"2026/10/21", "2026-10-22"}, want: "2026-10-22"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			stubSurvey(t, tt.inputs...)
			if got := askDateFieldValue("Due"); got != tt.want {
				t.Errorf("got %q, want %q", got, tt.want)
			}
		})
	}
}

func TestAskNumberFieldValue(t *testing.T) {
	tests := []struct {
		name   string
		inputs []string
		want   float64
	}{
		{name: "整数", inputs: []string{"3"}, want: 3},
		{name: "負の小数", inputs: []string{"-1.5"}, want: -1.5},
		{name: "数値でない入力は受け付けず再入力の値を返す", inputs: []string{"abc", "", "2"}, want: 2},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			stubSurvey(t, tt.inputs...)
			if got := askNumberFieldValue("Point"); got != tt.want {
				t.Errorf("got %v, want %v", got, tt.want)
			}
		})
	}
}

func TestAskOneSelectFieldValue(t *testing.T) {
	options := []Option{{Id: "opt_todo", Name: "Todo"}, {Id: "opt_done", Name: "Done"}}
	prompts := stubSurvey(t, "Done")

	if got := askOneSelectFieldValue("Status", options); got != "opt_done" {
		t.Errorf("got %q, want %q", got, "opt_done")
	}
	if sel := onlySelect(t, *prompts); sel.Message != "Status" {
		t.Errorf("message: got %q", sel.Message)
	}
}
