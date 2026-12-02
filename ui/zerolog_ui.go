package ui

import (
	"os"

	"github.com/josegonzalez/cli-skeleton/command"
	"github.com/mitchellh/cli"
	"github.com/rs/zerolog"
)

type ZerologUi struct {
	StderrLogger   zerolog.Logger
	StdoutLogger   zerolog.Logger
	OriginalFields map[string]interface{}
	Ui             cli.Ui

	stdoutColor bool
	stderrColor bool
}

func (u *ZerologUi) Ask(query string) (string, error) {
	return u.Ui.Ask(query)
}

func (u *ZerologUi) AskSecret(query string) (string, error) {
	return u.Ui.AskSecret(query)
}

// ColorEnabled reports whether stdout and stderr output is colored
func (u *ZerologUi) ColorEnabled() (bool, bool) {
	return u.stdoutColor, u.stderrColor
}

func (u *ZerologUi) Error(message string) {
	u.StderrLogger.Error().Msg(message)
}

func (u *ZerologUi) Info(message string) {
	u.StdoutLogger.Info().Msg(message)
}

func (u *ZerologUi) Output(message string) {
	u.StdoutLogger.Info().Msg(message)
}

func (u *ZerologUi) Warn(message string) {
	u.StderrLogger.Warn().Msg(message)
}

func (u *ZerologUi) LogHeader1(message string) {
	u.StdoutLogger.Info().Int("header", 1).Msg(message)
}

func (u *ZerologUi) LogHeader2(message string) {
	u.StdoutLogger.Info().Int("header", 2).Msg(message)
}

func (u *ZerologUi) Field(field string, value interface{}) *ZerologUi {
	fields := make(map[string]interface{}, len(u.OriginalFields)+1)
	for k, v := range u.OriginalFields {
		fields[k] = v
	}

	fields[field] = value
	return ZerologUiWithFields(u.Ui, fields)
}

func (u *ZerologUi) Fields(newFields map[string]interface{}) *ZerologUi {
	fields := make(map[string]interface{}, len(u.OriginalFields)+len(newFields))
	for k, v := range u.OriginalFields {
		fields[k] = v
	}
	for k, v := range newFields {
		fields[k] = v
	}

	return ZerologUiWithFields(u.Ui, fields)
}

// ZerologUiWithFields returns a ZerologUi that wraps ui. Output is colored
// following ui when it reports its color settings, which covers --no-color,
// NO_COLOR, LAMBDA_BUILDER_NO_COLOR, TERM=dumb and non-terminal output.
func ZerologUiWithFields(ui cli.Ui, fields map[string]interface{}) *ZerologUi {
	stdoutColor, stderrColor := colorEnabled(ui)
	return &ZerologUi{
		StderrLogger:   zerolog.New(HumanWriter{Out: os.Stderr, NoColor: !stderrColor}).With().Fields(fields).Timestamp().Logger(),
		StdoutLogger:   zerolog.New(HumanWriter{Out: os.Stdout, NoColor: !stdoutColor}).With().Fields(fields).Timestamp().Logger(),
		OriginalFields: fields,
		Ui:             ui,
		stdoutColor:    stdoutColor,
		stderrColor:    stderrColor,
	}
}

// colorEnabled returns the color settings of ui, detecting them from stdout
// and stderr when ui does not report them
func colorEnabled(ui cli.Ui) (bool, bool) {
	if r, ok := ui.(command.ColorReporter); ok {
		return r.ColorEnabled()
	}

	return command.ColorEnabled(os.Stdout, "", false), command.ColorEnabled(os.Stderr, "", false)
}

var _ command.ColorReporter = (*ZerologUi)(nil)
